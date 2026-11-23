//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// PointChart3D builds a native Charts chart with one point. It requires
// macOS 26 or later, and all coordinates must be finite.
func PointChart3D(xLabel string, x float64, yLabel string, y float64, zLabel string, z float64) View {
	return chart3D(func(s *Scope, charts *chartsbind.Library) (swiftValue, error) {
		var coords [3]*swiftgo.Value
		for i, p := range []struct {
			label string
			value float64
		}{{xLabel, x}, {yLabel, y}, {zLabel, z}} {
			if math.IsNaN(p.value) || math.IsInf(p.value, 0) {
				return swiftValue{}, fmt.Errorf("coordinate %d must be finite", i+1)
			}
			coord, err := chartCoordinate(s, charts, p.label, p.value)
			if err != nil {
				return swiftValue{}, err
			}
			coords[i] = coord.SwiftValue()
		}
		lib := charts.SwiftLibrary()
		double, err := lib.TypeByMangledName("Sd")
		if err != nil {
			return swiftValue{}, err
		}
		protocol, err := charts.Protocol("$s6Charts9PlottableMp")
		if err != nil {
			return swiftValue{}, err
		}
		witness, err := double.WitnessTable(protocol)
		if err != nil {
			return swiftValue{}, err
		}
		typ, err := charts.PointMark().SwiftType()
		if err != nil {
			return swiftValue{}, err
		}
		bp, err := lib.Bind(point3DPlan)
		if err != nil {
			return swiftValue{}, err
		}
		var args [3]swiftcall.Arg
		var copies [3]*swiftgo.Value
		for i, coord := range coords {
			copy, err := coord.Clone()
			if err != nil {
				return swiftValue{}, err
			}
			defer copy.Close()
			copies[i] = copy
			p, err := copy.Pointer()
			if err != nil {
				return swiftValue{}, err
			}
			args[i] = swiftcall.Int(uintptr(p))
		}
		point, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
			m := double.Pointer()
			_, err := bp.Execute(0, uintptr(dst), args[:], m, m, m, witness, witness, witness)
			if err == nil {
				for _, copy := range copies {
					copy.Discard()
				}
			}
			return err
		})
		return swiftValue{point}, err
	})
}

// SurfaceChart3D builds a native Charts surface plot. It requires macOS 26
// or later. Swift Charts may call f concurrently from its drawing threads.
func SurfaceChart3D(xLabel, yLabel, zLabel string, f func(x, z float64) float64) View {
	return chart3D(func(s *Scope, charts *chartsbind.Library) (swiftValue, error) {
		if f == nil {
			return swiftValue{}, fmt.Errorf("surface requires a function")
		}
		lib := charts.SwiftLibrary()
		typ, err := charts.SurfacePlot().SwiftType()
		if err != nil {
			return swiftValue{}, err
		}
		bp, err := lib.Bind(surface3DPlan)
		if err != nil {
			return swiftValue{}, err
		}
		var args [4]swiftcall.Arg
		var copies [3]*swiftgo.Value
		for i, label := range []string{xLabel, yLabel, zLabel} {
			text := s.lib.Text().NewVerbatim(label)
			if text == nil {
				return swiftValue{}, s.valueError()
			}
			s.Track(text)
			copy, err := text.SwiftValue().Clone()
			if err != nil {
				return swiftValue{}, err
			}
			defer copy.Close()
			copies[i] = copy
			if copy.Type().Layout().Size != 32 {
				return swiftValue{}, fmt.Errorf("Text does not fit four Chart3D argument words")
			}
			args[i], err = copy.As(func(p unsafe.Pointer) (swiftcall.Arg, error) {
				w := *(*[4]uintptr)(p)
				return swiftcall.Arg{Lo: w[0], Hi: w[1], W3: w[2], W4: w[3]}, nil
			})
			if err != nil {
				return swiftValue{}, err
			}
		}
		closure, err := swiftclosure.LendEscapingFrameFunc(func(frame *swiftclosure.Frame) error {
			frame.F[0] = math.Float64bits(f(math.Float64frombits(frame.F[0]), math.Float64frombits(frame.F[1])))
			return nil
		}, func(frame *swiftclosure.Frame) { frame.F[0] = 0 })
		if err != nil {
			return swiftValue{}, err
		}
		defer closure.Close()
		rt, err := lib.Runtime()
		if err != nil {
			return swiftValue{}, err
		}
		surface, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
			context := closure.RetainContext()
			args[3] = swiftcall.Arg{Lo: closure.Function(), Hi: context}
			_, err := bp.Execute(0, uintptr(dst), args[:])
			if err != nil {
				rt.Release(context)
				return err
			}
			for _, copy := range copies {
				copy.Discard()
			}
			closure.Detach()
			return nil
		})
		return swiftValue{surface}, err
	})
}

func chart3D(content func(*Scope, *chartsbind.Library) (swiftValue, error)) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		charts := chartsbind.Default()
		if err := charts.Err(); err != nil {
			return nil, fmt.Errorf("ui: open Charts: %w", err)
		}
		mark, err := content(s, charts)
		if err != nil {
			return nil, fmt.Errorf("ui: Chart3D content: %w", err)
		}
		s.Track(mark.Value)
		chart, err := charts.Chart3D().NewContent(chartsbind.ValueBuilder[swiftValue]{Fallback: mark})
		if err != nil {
			return nil, fmt.Errorf("ui: Chart3D: %w", err)
		}
		s.Track(chart)
		value, err := copyChartValue(s.lib.SwiftLibrary(), chart.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("ui: Chart3D view: %w", err)
		}
		s.Track(value)
		return swiftValue{value}, nil
	}}
}

// The placements below are extracted from Swift client probes for the
// macOS 26 SDK. Each constructor consumes its arguments.
var point3DPlan = swiftcall.Plan{
	Symbol: "$s6Charts9PointMarkV1x1y1zAcA14PlottableValueVyxG_AHyq_GAHyq0_GtcAA0D0RzAaLR_AaLR0_r1_lufC",
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
		{Reg: 1, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
		{Reg: 2, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
	},
	Hidden: []swiftcall.ArgSpec{
		{Reg: 3, Stack: -1, Width: 8, Align: 8},
		{Reg: 4, Stack: -1, Width: 8, Align: 8},
		{Reg: 5, Stack: -1, Width: 8, Align: 8},
		{Reg: 6, Stack: -1, Width: 8, Align: 8},
		{Reg: 7, Stack: -1, Width: 8, Align: 8},
		{Reg: -1, Stack: 0, Width: 8, Align: 8},
	},
	IndirectResult: true,
}

var surface3DPlan = swiftcall.Plan{
	Symbol: "$s6Charts11SurfacePlotV1x1y1z8functionAC7SwiftUI4TextV_A2JS2d_SdtYbctcfC",
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Count: 4, Ownership: swiftcall.OwnershipTake},
		{Reg: 4, Stack: -1, Width: 8, Align: 8, Count: 4, Ownership: swiftcall.OwnershipTake},
		{Reg: -1, Stack: 0, Width: 8, Align: 8, Count: 4, Ownership: swiftcall.OwnershipTake},
		{Reg: -1, Stack: 4, Width: 8, Align: 8, Count: 2, Ownership: swiftcall.OwnershipTake},
	},
	IndirectResult: true,
}
