//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// PointChart builds a native Charts 3D chart with one point. It requires
// macOS 26 or later, and all coordinates must be finite.
func PointChart(xLabel string, x float64, yLabel string, y float64, zLabel string, z float64) Chart3DView {
	point := PointMark(Value{Label: xLabel, Value: x}, Value{Label: yLabel, Value: y}, Value{Label: zLabel, Value: z})
	return Chart3DView{chart3D(point.materialize)}
}

// SurfaceChart builds a native Charts 3D surface plot. It requires macOS 26
// or later. Swift Charts may call f concurrently from its drawing threads.
func SurfaceChart(xLabel, yLabel, zLabel string, f func(x, z float64) float64) Chart3DView {
	return Chart3DView{chart3D(func(s *viewcore.Scope, charts *chartsbind.Library) (viewcore.SwiftValue, error) {
		return materializeSurface3D(s, charts, xLabel, yLabel, zLabel, f)
	})}
}

func materializeSurface3D(s *viewcore.Scope, charts *chartsbind.Library, xLabel, yLabel, zLabel string, f func(x, z float64) float64) (viewcore.SwiftValue, error) {
	if f == nil {
		return viewcore.SwiftValue{}, fmt.Errorf("surface requires a function")
	}
	lib := charts.SwiftLibrary()
	typ, err := charts.SurfacePlot().SwiftType()
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	bp, err := lib.Bind(surface3DPlan)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	var args [4]swiftcall.Arg
	var copies [3]*swiftgo.Value
	for i, label := range []string{xLabel, yLabel, zLabel} {
		text := s.Lib().Text().NewVerbatim(label)
		if text == nil {
			return viewcore.SwiftValue{}, s.ValueError()
		}
		s.Track(text)
		cp, err := text.SwiftValue().Clone()
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		defer cp.Close()
		copies[i] = cp
		if cp.Type().Layout().Size != 32 {
			return viewcore.SwiftValue{}, fmt.Errorf("charts3d: text does not fit four Chart3D argument words")
		}
		args[i], err = cp.As(func(p unsafe.Pointer) (swiftcall.Arg, error) {
			w := *(*[4]uintptr)(p)
			return swiftcall.Arg{Lo: w[0], Hi: w[1], W3: w[2], W4: w[3]}, nil
		})
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
	}
	closure, err := swiftclosure.LendEscapingFrameFunc(func(frame *swiftclosure.Frame) error {
		frame.F[0] = math.Float64bits(f(math.Float64frombits(frame.F[0]), math.Float64frombits(frame.F[1])))
		return nil
	}, func(frame *swiftclosure.Frame) { frame.F[0] = 0 })
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer closure.Close()
	rt, err := lib.Runtime()
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	surface, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		context := closure.RetainContext()
		args[3] = swiftcall.Arg{Lo: closure.Function(), Hi: context}
		_, err := bp.Execute(0, uintptr(dst), args[:])
		if err != nil {
			rt.Release(context)
			return err
		}
		for _, cp := range copies {
			cp.Discard()
		}
		closure.Detach()
		return nil
	})
	return viewcore.SwiftValue{Value: surface}, err
}

func requireChart3D(op string) error {
	if !swiftui.Available(swiftui.FeatureChart3D) {
		return fmt.Errorf("charts3d: %s: %w", op, swiftui.ErrUnavailable)
	}
	return nil
}

func chart3D(content func(*viewcore.Scope, *chartsbind.Library) (viewcore.SwiftValue, error)) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := requireChart3D("Chart3D"); err != nil {
			return nil, err
		}
		charts := chartsbind.Default()
		if err := charts.Err(); err != nil {
			return nil, fmt.Errorf("charts3d: open Charts: %w", err)
		}
		mark, err := content(s, charts)
		if err != nil {
			return nil, fmt.Errorf("charts3d: Chart3D content: %w", err)
		}
		s.Track(mark.Value)
		chart, err := charts.Chart3D().NewContent(chartsbind.ValueBuilder[viewcore.SwiftValue]{Fallback: mark})
		if err != nil {
			return nil, fmt.Errorf("charts3d: Chart3D: %w", err)
		}
		s.Track(chart)
		value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), chart.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("charts3d: Chart3D view: %w", err)
		}
		s.Track(value)
		return viewcore.SwiftValue{Value: value}, nil
	})
}

func chartCoordinate[N int | float64 | string](s *viewcore.Scope, charts *chartsbind.Library, label string, coordinate N) (*chartsbind.PlottableValue[viewcore.SwiftValue], error) {
	labelValue, err := viewcore.BoxSwiftString(s, label)
	if err != nil {
		return nil, err
	}
	coordinateValue, err := viewcore.MaterializeComparable(s, coordinate)
	if err != nil {
		return nil, err
	}
	lib := charts.SwiftLibrary()
	str, err := viewcore.CopySwiftValue(lib, labelValue.Value)
	if err != nil {
		return nil, err
	}
	defer str.Close()
	num, err := viewcore.CopySwiftValue(lib, coordinateValue.Value)
	if err != nil {
		return nil, err
	}
	defer num.Close()
	value, err := charts.PlottableValue().Value(viewcore.SwiftValue{Value: str}, viewcore.SwiftValue{Value: num})
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return value, nil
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
