//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// Value is a labeled numeric coordinate or extent.
type Value struct {
	Label   string
	Value   float64
	upper   *float64
	integer *int
	date    *chart3DDate
}

// Range creates an extent from lower to upper. Chart3D requires
// both limits to be finite and lower to be less than upper.
func Range(label string, lower, upper float64) Value {
	return Value{Label: label, Value: lower, upper: &upper}
}

// IntegerValue makes a Swift Int coordinate. It is supported for the
// x coordinate of PointMark, with Double y and z coordinates.
func IntegerValue(label string, value int) Value {
	return Value{Label: label, integer: &value}
}

// Mark describes a native three-dimensional point, rectangle or rule.
type Mark struct {
	coordinates [3]Value
	kind        chart3DMarkKind
	color       *swiftui.Color
}

type chart3DMarkKind int

const (
	pointMark3D chart3DMarkKind = iota + 1
	rectangleMark3D
	ruleMark3D
)

// PointMark creates a numeric point at the supplied coordinates.
func PointMark(x, y, z Value) Mark {
	return Mark{kind: pointMark3D, coordinates: [3]Value{x, y, z}}
}

// RectangleMark creates a numeric rectangle with two extents and one fixed coordinate.
func RectangleMark(x, y, z Value) Mark {
	return Mark{kind: rectangleMark3D, coordinates: [3]Value{x, y, z}}
}

// RuleMark creates a numeric rule with one extent and two fixed coordinates.
func RuleMark(x, y, z Value) Mark {
	return Mark{kind: ruleMark3D, coordinates: [3]Value{x, y, z}}
}

// ForegroundStyle sets the mark's color. The first supplied color takes
// precedence if the modifier is applied more than once.
func (m Mark) ForegroundStyle(color swiftui.Color) Mark {
	if m.color == nil {
		m.color = &color
	}
	return m
}

// New creates a 3D chart containing mark. Its default mark color is the
// system accent color. This view requires macOS 26 or later.
func New(mark Mark) Chart3DView {
	return Chart3DView{chart3D(func(s *viewcore.Scope, c *chartsbind.Library) (viewcore.SwiftValue, error) {
		raw, err := mark.materialize(s, c)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		s.Track(raw.Value)
		return mark.style(s, c, raw)
	})}
}

func (m Mark) materialize(s *viewcore.Scope, c *chartsbind.Library) (viewcore.SwiftValue, error) {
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
		return viewcore.SwiftValue{}, fmt.Errorf("unknown Chart3D mark")
	}
	extents := 0
	for i, coordinate := range m.coordinates {
		if coordinate.date != nil && (m.kind != pointMark3D || i != 0) {
			return viewcore.SwiftValue{}, fmt.Errorf("charts3d: date coordinate requires the x axis of a Chart3D point")
		}
		if coordinate.integer != nil && (m.kind != pointMark3D || i != 0) {
			return viewcore.SwiftValue{}, fmt.Errorf("charts3d: int coordinate requires the x axis of a Chart3D point")
		}
		if !finiteChartCoordinate(coordinate.Value) {
			return viewcore.SwiftValue{}, fmt.Errorf("coordinate %d must be finite", i+1)
		}
		if coordinate.upper != nil {
			if !finiteChartCoordinate(*coordinate.upper) || coordinate.Value >= *coordinate.upper {
				return viewcore.SwiftValue{}, fmt.Errorf("coordinate %d requires an increasing finite range", i+1)
			}
			extents++
		}
	}
	if extents != wantExtents {
		return viewcore.SwiftValue{}, fmt.Errorf("Chart3D mark requires %d extents, got %d", wantExtents, extents)
	}
	lib := c.SwiftLibrary()
	typ, err := lib.TypeByAccessor(stem + "Ma")
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	// All three numeric XYZ initializers have the same compiler placement
	// and ownership. The result metadata selects the actual mark type.
	plan := point3DPlan
	plan.Symbol = stem + "1x1y1zAcA14PlottableValueVyxG_AHyq_GAHyq0_GtcAA0D0RzAaLR_AaLR0_r1_lufC"
	call, err := lib.Bind(plan)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	protocol, err := c.Protocol("$s6Charts9PlottableMp")
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	var hidden [6]uintptr
	var args [3]swiftcall.Arg
	var copies [3]*swiftgo.Value
	for i, p := range m.coordinates {
		coord, name, err := chart3DCoordinate(s, c, p)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		typ, err := lib.TypeByMangledName(name)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		hidden[i] = typ.Pointer()
		hidden[i+3], err = typ.WitnessTable(protocol)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		cp, err := coord.Clone()
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		defer cp.Close()
		copies[i] = cp
		ptr, err := cp.Pointer()
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		args[i] = swiftcall.Int(uintptr(ptr))
	}
	out, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), args[:], hidden[:]...)
		if err == nil {
			for _, cp := range copies {
				cp.Discard()
			}
		}
		return err
	})
	return viewcore.SwiftValue{Value: out}, err
}

func finiteChartCoordinate(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func chart3DCoordinate(s *viewcore.Scope, c *chartsbind.Library, coordinate Value) (*swiftgo.Value, string, error) {
	if coordinate.date != nil {
		value, err := coordinate.date.materialize(s, c, coordinate.Label)
		return value, "10Foundation4DateV", err
	}
	if coordinate.integer != nil {
		coord, err := chartCoordinate(s, c, coordinate.Label, *coordinate.integer)
		if err != nil {
			return nil, "", err
		}
		return coord.SwiftValue(), "Si", nil
	}
	value, err := chart3DDoubleCoordinate(s, c, coordinate)
	return value, "Sd", err
}

func chart3DDoubleCoordinate(s *viewcore.Scope, c *chartsbind.Library, coordinate Value) (*swiftgo.Value, error) {
	if coordinate.upper == nil {
		coord, err := chartCoordinate(s, c, coordinate.Label, coordinate.Value)
		if err != nil {
			return nil, err
		}
		return coord.SwiftValue(), nil
	}
	lib := c.SwiftLibrary()
	label, err := viewcore.BoxSwiftString(s, coordinate.Label)
	if err != nil {
		return nil, err
	}
	name, err := viewcore.CopySwiftValue(lib, label.Value)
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
		protocol, err := c.Protocol(symbol)
		if err != nil {
			return nil, err
		}
		hidden[i+2], err = types[i+2].WitnessTable(protocol)
		if err != nil {
			return nil, err
		}
	}
	outType, err := c.PlottableValue().SwiftType(double)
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

func (m Mark) style(s *viewcore.Scope, c *chartsbind.Library, raw viewcore.SwiftValue) (viewcore.SwiftValue, error) {
	var colorValue *swiftgo.Value
	if m.color != nil {
		color, err := viewcore.MaterializeColor(s, *m.color)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		colorValue = color.SwiftValue()
	} else {
		color := s.Lib().Color().AccentColor()
		if color == nil {
			return viewcore.SwiftValue{}, s.ValueError()
		}
		s.Track(color)
		colorValue = color.SwiftValue()
	}
	lib := c.SwiftLibrary()
	color, err := viewcore.CopySwiftValue(lib, colorValue)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer color.Close()
	contentProtocol, err := c.Chart3DContentProtocol()
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	shapeProtocol, err := s.Lib().Protocol("$s7SwiftUI10ShapeStyleMp")
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	mt, ct := raw.Type(), color.Type()
	mw, err := mt.WitnessTable(contentProtocol)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	cw, err := ct.WitnessTable(shapeProtocol)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	hidden := []uintptr{mt.Pointer(), ct.Pointer(), mw, cw}
	rt, err := lib.Runtime()
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	desc, err := lib.Resolve(mark3DColorPlan.Symbol + "QOMQ")
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	typ, err := rt.OpaqueType(desc, hidden, 0)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	call, err := lib.Bind(mark3DColorPlan)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	out, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return color.Borrow(func(p unsafe.Pointer) error {
			_, err := call.ExecuteOn(raw.Value, uintptr(dst), []swiftcall.Arg{swiftcall.Int(uintptr(p))}, hidden...)
			return err
		})
	})
	return viewcore.SwiftValue{Value: out}, err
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
