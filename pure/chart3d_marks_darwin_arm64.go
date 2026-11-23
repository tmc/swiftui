//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
)

// Chart3DValue is a labeled numeric coordinate or extent.
type Chart3DValue struct {
	Label   string
	Value   float64
	upper   *float64
	integer *int
	date    *chart3DDate
}

// Chart3DRange creates an extent from lower to upper. Chart3D requires
// both limits to be finite and lower to be less than upper.
func Chart3DRange(label string, lower, upper float64) Chart3DValue {
	return Chart3DValue{Label: label, Value: lower, upper: &upper}
}

// Chart3DIntegerValue makes a Swift Int coordinate. It is supported for the
// x coordinate of PointMark3D, with Double y and z coordinates.
func Chart3DIntegerValue(label string, value int) Chart3DValue {
	return Chart3DValue{Label: label, integer: &value}
}

// Chart3DMark describes a native three-dimensional point, rectangle or rule.
type Chart3DMark struct {
	coordinates [3]Chart3DValue
	kind        chart3DMarkKind
	color       *Color
}

type chart3DMarkKind int

const (
	pointMark3D chart3DMarkKind = iota + 1
	rectangleMark3D
	ruleMark3D
)

// PointMark3D creates a numeric point at the supplied coordinates.
func PointMark3D(x, y, z Chart3DValue) Chart3DMark {
	return Chart3DMark{kind: pointMark3D, coordinates: [3]Chart3DValue{x, y, z}}
}

// RectangleMark3D creates a numeric rectangle with two extents and one fixed coordinate.
func RectangleMark3D(x, y, z Chart3DValue) Chart3DMark {
	return Chart3DMark{kind: rectangleMark3D, coordinates: [3]Chart3DValue{x, y, z}}
}

// RuleMark3D creates a numeric rule with one extent and two fixed coordinates.
func RuleMark3D(x, y, z Chart3DValue) Chart3DMark {
	return Chart3DMark{kind: ruleMark3D, coordinates: [3]Chart3DValue{x, y, z}}
}

// ForegroundStyle sets the mark's color. The first supplied color takes
// precedence if the modifier is applied more than once.
func (m Chart3DMark) ForegroundStyle(color Color) Chart3DMark {
	if m.color == nil {
		m.color = &color
	}
	return m
}

// Chart3D creates a chart containing mark. Its default mark color is the
// system accent color. This view requires macOS 26 or later.
func Chart3D(mark Chart3DMark) View {
	return chart3D(func(s *Scope, charts *chartsbind.Library) (swiftValue, error) {
		raw, err := mark.materialize(s, charts)
		if err != nil {
			return swiftValue{}, err
		}
		s.Track(raw.Value)
		return mark.style(s, charts, raw)
	})
}

func (m Chart3DMark) materialize(s *Scope, charts *chartsbind.Library) (swiftValue, error) {
	var stem string
	var wantExtents int
	switch m.kind {
	case pointMark3D:
		stem = "$s6Charts9PointMarkV"
	case rectangleMark3D:
		stem = "$s6Charts13RectangleMarkV"
		wantExtents = 2
	case ruleMark3D:
		stem = "$s6Charts8RuleMarkV"
		wantExtents = 1
	default:
		return swiftValue{}, fmt.Errorf("unknown Chart3D mark")
	}
	extents := 0
	for i, coordinate := range m.coordinates {
		if coordinate.date != nil && (m.kind != pointMark3D || i != 0) {
			return swiftValue{}, fmt.Errorf("Date coordinate requires the x axis of a Chart3D point")
		}
		if coordinate.integer != nil && (m.kind != pointMark3D || i != 0) {
			return swiftValue{}, fmt.Errorf("Int coordinate requires the x axis of a Chart3D point")
		}
		if !finiteChartCoordinate(coordinate.Value) {
			return swiftValue{}, fmt.Errorf("coordinate %d must be finite", i+1)
		}
		if coordinate.upper != nil {
			if !finiteChartCoordinate(*coordinate.upper) || coordinate.Value >= *coordinate.upper {
				return swiftValue{}, fmt.Errorf("coordinate %d requires an increasing finite range", i+1)
			}
			extents++
		}
	}
	if extents != wantExtents {
		return swiftValue{}, fmt.Errorf("Chart3D mark requires %d extents, got %d", wantExtents, extents)
	}
	lib := charts.SwiftLibrary()
	typ, err := lib.TypeByAccessor(stem + "Ma")
	if err != nil {
		return swiftValue{}, err
	}
	// All three numeric XYZ initializers have the same compiler placement
	// and ownership. The result metadata selects the actual mark type.
	plan := point3DPlan
	plan.Symbol = stem + "1x1y1zAcA14PlottableValueVyxG_AHyq_GAHyq0_GtcAA0D0RzAaLR_AaLR0_r1_lufC"
	call, err := lib.Bind(plan)
	if err != nil {
		return swiftValue{}, err
	}
	protocol, err := charts.Protocol("$s6Charts9PlottableMp")
	if err != nil {
		return swiftValue{}, err
	}
	var hidden [6]uintptr
	var args [3]swiftcall.Arg
	var copies [3]*swiftgo.Value
	for i, p := range m.coordinates {
		coord, name, err := chart3DCoordinate(s, charts, p)
		if err != nil {
			return swiftValue{}, err
		}
		typ, err := lib.TypeByMangledName(name)
		if err != nil {
			return swiftValue{}, err
		}
		hidden[i] = typ.Pointer()
		hidden[i+3], err = typ.WitnessTable(protocol)
		if err != nil {
			return swiftValue{}, err
		}
		copy, err := coord.Clone()
		if err != nil {
			return swiftValue{}, err
		}
		defer copy.Close()
		copies[i] = copy
		ptr, err := copy.Pointer()
		if err != nil {
			return swiftValue{}, err
		}
		args[i] = swiftcall.Int(uintptr(ptr))
	}
	out, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), args[:], hidden[:]...)
		if err == nil {
			for _, copy := range copies {
				copy.Discard()
			}
		}
		return err
	})
	return swiftValue{out}, err
}

func finiteChartCoordinate(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func chart3DCoordinate(s *Scope, charts *chartsbind.Library, coordinate Chart3DValue) (*swiftgo.Value, string, error) {
	if coordinate.date != nil {
		value, err := coordinate.date.materialize(s, charts, coordinate.Label)
		return value, "10Foundation4DateV", err
	}
	if coordinate.integer != nil {
		coord, err := chartCoordinate(s, charts, coordinate.Label, *coordinate.integer)
		if err != nil {
			return nil, "", err
		}
		return coord.SwiftValue(), "Si", nil
	}
	value, err := chart3DDoubleCoordinate(s, charts, coordinate)
	return value, "Sd", err
}

func chart3DDoubleCoordinate(s *Scope, charts *chartsbind.Library, coordinate Chart3DValue) (*swiftgo.Value, error) {
	if coordinate.upper == nil {
		coord, err := chartCoordinate(s, charts, coordinate.Label, coordinate.Value)
		if err != nil {
			return nil, err
		}
		return coord.SwiftValue(), nil
	}
	lib := charts.SwiftLibrary()
	label, err := boxSwiftString(s, coordinate.Label)
	if err != nil {
		return nil, err
	}
	name, err := copyChartValue(lib, label.Value)
	if err != nil {
		return nil, err
	}
	defer name.Close()
	double, err := lib.TypeByMangledName("Sd")
	if err != nil {
		return nil, err
	}
	rangeType, err := lib.TypeByMangledName("SnySdG")
	if err != nil {
		return nil, err
	}
	if layout := rangeType.Layout(); layout.Size != 16 || !layout.Trivial {
		return nil, fmt.Errorf("unexpected Range<Double> layout")
	}
	span, err := lib.NewValue(rangeType, func(p unsafe.Pointer) error {
		*(*[2]float64)(p) = [2]float64{coordinate.Value, *coordinate.upper}
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer span.Close()
	types := []swiftruntime.Type{double, name.Type(), double, double, name.Type()}
	hidden := []uintptr{types[0].Pointer(), types[1].Pointer(), 0, 0, 0}
	for i, symbol := range []string{"$s6Charts9PlottableMp", "$sSLMp", "$sSyMp"} {
		protocol, err := charts.Protocol(symbol)
		if err != nil {
			return nil, err
		}
		hidden[i+2], err = types[i+2].WitnessTable(protocol)
		if err != nil {
			return nil, err
		}
	}
	outType, err := charts.PlottableValue().SwiftType(double)
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(chart3DRangePlan)
	if err != nil {
		return nil, err
	}
	out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
		return name.Borrow(func(lp unsafe.Pointer) error {
			return span.Borrow(func(sp unsafe.Pointer) error {
				_, err := call.Execute(0, uintptr(dst), []swiftcall.Arg{swiftcall.Int(uintptr(lp)), swiftcall.Int(uintptr(sp))}, hidden...)
				return err
			})
		})
	})
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}

var chart3DRangePlan = swiftcall.Plan{
	Symbol: "$s6Charts14PlottableValueV5valueyACyxGqd___SnyxGtSLRzSyRd__lFZ",
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipBorrow},
		{Reg: 1, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Reg: 2, Stack: -1, Width: 8, Align: 8},
		{Reg: 3, Stack: -1, Width: 8, Align: 8},
		{Reg: 4, Stack: -1, Width: 8, Align: 8},
		{Reg: 5, Stack: -1, Width: 8, Align: 8},
		{Reg: 6, Stack: -1, Width: 8, Align: 8},
	},
	IndirectResult: true,
}

func (m Chart3DMark) style(s *Scope, charts *chartsbind.Library, raw swiftValue) (swiftValue, error) {
	var colorValue *swiftgo.Value
	if m.color != nil {
		color, err := m.color.materialize(s)
		if err != nil {
			return swiftValue{}, err
		}
		colorValue = color.SwiftValue()
	} else {
		color := s.lib.Color().AccentColor()
		if color == nil {
			return swiftValue{}, s.valueError()
		}
		s.Track(color)
		colorValue = color.SwiftValue()
	}
	lib := charts.SwiftLibrary()
	color, err := copyChartValue(lib, colorValue)
	if err != nil {
		return swiftValue{}, err
	}
	defer color.Close()
	contentProtocol, err := charts.Chart3DContentProtocol()
	if err != nil {
		return swiftValue{}, err
	}
	shapeProtocol, err := s.lib.Protocol("$s7SwiftUI10ShapeStyleMp")
	if err != nil {
		return swiftValue{}, err
	}
	mt, ct := raw.Type(), color.Type()
	mw, err := mt.WitnessTable(contentProtocol)
	if err != nil {
		return swiftValue{}, err
	}
	cw, err := ct.WitnessTable(shapeProtocol)
	if err != nil {
		return swiftValue{}, err
	}
	hidden := []uintptr{mt.Pointer(), ct.Pointer(), mw, cw}
	rt, err := lib.Runtime()
	if err != nil {
		return swiftValue{}, err
	}
	desc, err := lib.Resolve(mark3DColorPlan.Symbol + "QOMQ")
	if err != nil {
		return swiftValue{}, err
	}
	typ, err := rt.OpaqueType(desc, hidden, 0)
	if err != nil {
		return swiftValue{}, err
	}
	call, err := lib.Bind(mark3DColorPlan)
	if err != nil {
		return swiftValue{}, err
	}
	out, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return color.Borrow(func(p unsafe.Pointer) error {
			_, err := call.ExecuteOn(raw.Value, uintptr(dst), []swiftcall.Arg{swiftcall.Int(uintptr(p))}, hidden...)
			return err
		})
	})
	return swiftValue{out}, err
}

var mark3DColorPlan = swiftcall.Plan{
	Symbol: "$s6Charts14Chart3DContentPAAE15foregroundStyleyQrqd__7SwiftUI05ShapeE0Rd__lF",
	Self:   swiftcall.SelfPointer,
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Reg: 1, Stack: -1, Width: 8, Align: 8},
		{Reg: 2, Stack: -1, Width: 8, Align: 8},
		{Reg: 3, Stack: -1, Width: 8, Align: 8},
		{Reg: 4, Stack: -1, Width: 8, Align: 8},
	},
	IndirectResult: true,
}
