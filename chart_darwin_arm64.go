//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// PointChart returns a Swift Charts chart containing one point. The labels
// name its axes. Coordinates must be finite.
func PointChart(xLabel string, x float64, yLabel string, y float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			return nil, fmt.Errorf("swiftui: point chart: coordinates must be finite")
		}
		charts := chartsbind.Default()
		if err := charts.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts: %w", err)
		}
		a, err := chartCoordinate(s, charts, xLabel, x)
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart x: %w", err)
		}
		b, err := chartCoordinate(s, charts, yLabel, y)
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart y: %w", err)
		}
		mark, err := charts.PointMark().NewXY(a, b)
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart mark: %w", err)
		}
		s.Track(mark)
		chart, err := charts.Chart().NewContent(chartsbind.ValueBuilder[*chartsbind.PointMark]{Fallback: mark})
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart: %w", err)
		}
		s.Track(chart)
		out, err := copyChartValue(s.lib.SwiftLibrary(), chart.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart view: %w", err)
		}
		s.Track(out)
		return swiftValue{out}, nil
	}}
}

func chartCoordinate[N int | float64 | string](s *Scope, charts *chartsbind.Library, label string, coordinate N) (*chartsbind.PlottableValue[swiftValue], error) {
	labelValue, err := boxSwiftString(s, label)
	if err != nil {
		return nil, err
	}
	coordinateValue, err := materializeComparable(s, coordinate)
	if err != nil {
		return nil, err
	}
	lib := charts.SwiftLibrary()
	str, err := copyChartValue(lib, labelValue.Value)
	if err != nil {
		return nil, err
	}
	defer str.Close()
	num, err := copyChartValue(lib, coordinateValue.Value)
	if err != nil {
		return nil, err
	}
	defer num.Close()
	value, err := charts.PlottableValue().Value(swiftValue{str}, swiftValue{num})
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return value, nil
}

// Each generated library has its own runtime. The metadata pointer and layout
// are shared by the process, but a value belongs to the library that owns its
// storage. Copy with the value witness to keep both owners independent.
func copyChartValue(lib *swiftgo.Library, src *swiftgo.Value) (*swiftgo.Value, error) {
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeFromPointer(src.Type().Pointer())
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return src.Borrow(func(ptr unsafe.Pointer) error { return typ.Copy(dst, ptr) })
	})
}
