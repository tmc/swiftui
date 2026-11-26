//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"math"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// PointChart returns a Swift Charts chart containing one point. The labels
// name its axes. Coordinates must be finite.
func PointChart(xLabel string, x float64, yLabel string, y float64) ChartView {
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
		out, err := viewcore.CopySwiftValue(s.SwiftLibrary(), chart.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: point chart view: %w", err)
		}
		s.Track(out)
		return viewcore.SwiftValue{Value: out}, nil
	})}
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
