//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/mainthread"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// PlotStyle returns a modifier that styles only the plot area of a chart.
// Build receives the plot view at render time. Its argument may only be used to
// build the result.
func PlotStyle(build func(plot swiftui.View) swiftui.View) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		if build == nil {
			return v
		}
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
			fallback, err := erasedChartView(s, lib, swiftui.Empty())
			if err != nil {
				return nil, err
			}
			defer fallback.Close()
			out, err := c.ChartPlotStyle(viewcore.SwiftValue{Value: root}, chartssector.BorrowedValueBuilder[*chartssector.ChartPlotContent, viewcore.SwiftValue]{
				Fallback: viewcore.SwiftValue{Value: fallback},
				BuildOwned: func(native *chartssector.ChartPlotContent) (viewcore.SwiftValue, error) {
					if !mainthread.OnMain() {
						return viewcore.SwiftValue{}, swiftui.ErrMainThread
					}
					scope := viewcore.NewScope(swiftuibind.Default())
					defer scope.Close()
					plot := viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
						copy, err := viewcore.CopySwiftValue(s.SwiftLibrary(), native.SwiftValue())
						if err != nil {
							return nil, err
						}
						s.Track(copy)
						return viewcore.SwiftValue{Value: copy}, nil
					})
					result, err := erasedChartView(scope, lib, build(plot))
					return viewcore.SwiftValue{Value: result}, err
				},
			})
			if err != nil {
				return nil, fmt.Errorf("charts: plot style: %w", err)
			}
			defer out.Close()
			return copySectorView(s, out.SwiftValue())
		})
	}
}

// ChartTrailingLegend places the legend at the trailing edge, aligned to the top.
func TrailingLegend(spacing float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartLegend(v, spacing, chartssector.AnnotationPositionType.Trailing, chartssector.AlignmentType.Top)
	}
}

// ChartTopLegend places the legend above the plot, aligned to the leading edge.
func TopLegend(spacing float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartLegend(v, spacing, chartssector.AnnotationPositionType.Top, chartssector.AlignmentType.Leading)
	}
}

func chartLegend(v swiftui.View, spacing float64, position func(chartssector.AnnotationPositionType) *chartssector.AnnotationPosition, alignment func(chartssector.AlignmentType) *chartssector.Alignment) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
		out, err := c.ChartLegend(viewcore.SwiftValue{Value: root}, pos, align, &spacing)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart legend: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	})
}

func copySectorView(s *viewcore.Scope, value *swiftgo.Value) (swiftuibind.View, error) {
	out, err := viewcore.CopySwiftValue(s.SwiftLibrary(), value)
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return viewcore.SwiftValue{Value: out}, nil
}
