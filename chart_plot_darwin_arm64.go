//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartPlotStyle styles only the plot area of a chart. Build receives the plot
// view at render time. Its argument may only be used to build the result.
func (v View) ChartPlotStyle(build func(plot View) View) View {
	if build == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		c := chartssector.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		root, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		fallback, err := erasedChartView(s, lib, Empty())
		if err != nil {
			return nil, err
		}
		defer fallback.Close()
		out, err := c.ChartPlotStyle(swiftValue{root}, chartssector.BorrowedValueBuilder[*chartssector.ChartPlotContent, swiftValue]{
			Fallback: swiftValue{fallback},
			BuildOwned: func(native *chartssector.ChartPlotContent) (swiftValue, error) {
				if !onAppMainThread() {
					return swiftValue{}, ErrMainThread
				}
				scope := newScope(swiftuibind.Default())
				defer scope.Close()
				plot := View{build: func(s *Scope) (swiftuibind.View, error) {
					copy, err := copyChartValue(s.lib.SwiftLibrary(), native.SwiftValue())
					if err != nil {
						return nil, err
					}
					s.Track(copy)
					return swiftValue{copy}, nil
				}}
				result, err := erasedChartView(scope, lib, build(plot))
				return swiftValue{result}, err
			},
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart plot style: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}

// ChartTrailingLegend places the legend at the trailing edge, aligned to the top.
func (v View) ChartTrailingLegend(spacing float64) View {
	return v.chartLegend(spacing, chartssector.AnnotationPositionType.Trailing, chartssector.AlignmentType.Top)
}

// ChartTopLegend places the legend above the plot, aligned to the leading edge.
func (v View) ChartTopLegend(spacing float64) View {
	return v.chartLegend(spacing, chartssector.AnnotationPositionType.Top, chartssector.AlignmentType.Leading)
}

func (v View) chartLegend(spacing float64, position func(chartssector.AnnotationPositionType) *chartssector.AnnotationPosition, alignment func(chartssector.AlignmentType) *chartssector.Alignment) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		c := chartssector.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		pos := position(c.AnnotationPosition())
		align := alignment(c.Alignment())
		if pos == nil || align == nil {
			_ = pos.Close()
			_ = align.Close()
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		defer pos.Close()
		defer align.Close()
		root, err := erasedChartView(s, c.SwiftLibrary(), v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		out, err := c.ChartLegend(swiftValue{root}, pos, align, &spacing)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart legend: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}

func copySectorView(s *Scope, value *swiftgo.Value) (swiftuibind.View, error) {
	out, err := copyChartValue(s.lib.SwiftLibrary(), value)
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return swiftValue{out}, nil
}
