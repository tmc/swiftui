//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CategoryUncertainty describes an interval and mean for a named series.
type CategoryUncertainty struct {
	Category, Series   string
	Lower, Mean, Upper float64
	Annotation         swiftui.View
}

// CategoryUncertaintyChart draws native capped rules and grouped mean points.
// marker replaces the mark's symbol drawing while retaining the legend scale.
func CategoryUncertaintyChart(xLabel, yLabel, seriesLabel string, rows []CategoryUncertainty, capWidth, pointSize float64, marker swiftui.Viewable) ChartView {
	rows = slices.Clone(rows)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		width, err := c.MarkDimension().Ratio(capWidth)
		if err != nil {
			return nil, err
		}
		defer width.Close()
		height, err := c.MarkDimension().Fixed(2)
		if err != nil {
			return nil, err
		}
		defer height.Close()
		span := c.MarkDimension().Automatic()
		defer span.Close()
		if span == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		var body *swiftgo.Value
		if viewcore.BuildOf(marker) != nil {
			body, err = erasedChartView(s, c.SwiftLibrary(), marker)
			if err != nil {
				return nil, err
			}
			defer body.Close()
		}
		marks := make([]chartsbind.ChartContent, 0, len(rows)*2)
		for _, row := range rows {
			if !finiteChartCoordinate(row.Lower) || !finiteChartCoordinate(row.Mean) ||
				!finiteChartCoordinate(row.Upper) || row.Lower > row.Upper {
				return nil, fmt.Errorf("charts: invalid chart uncertainty interval")
			}
			x, err := chartCoordinate(s, c, xLabel, row.Category)
			if err != nil {
				return nil, err
			}
			low, err := chartCoordinate(s, c, yLabel, row.Lower)
			if err != nil {
				return nil, err
			}
			high, err := chartCoordinate(s, c, yLabel, row.Upper)
			if err != nil {
				return nil, err
			}
			mean, err := chartCoordinate(s, c, yLabel, row.Mean)
			if err != nil {
				return nil, err
			}
			group, err := chartCoordinate(s, c, seriesLabel, row.Series)
			if err != nil {
				return nil, err
			}

			rule, err := c.RuleMark().NewXYStartYEndPlottableValuePlottableValuePlottableValue(x, low, high)
			if err != nil {
				return nil, err
			}
			s.Track(rule)
			start, err := c.RectangleMark().NewXY(x, low, width, height)
			if err != nil {
				return nil, err
			}
			s.Track(start)
			end, err := c.RectangleMark().NewXY(x, high, width, height)
			if err != nil {
				return nil, err
			}
			s.Track(end)
			bundle, err := packChartContent(s, c, rule, start, end)
			if err != nil {
				return nil, err
			}
			caps, err := styleUncertaintyGroup(s, c, bundle, group, span)
			if err != nil {
				return nil, err
			}

			point, err := c.PointMark().NewXY(x, mean)
			if err != nil {
				return nil, err
			}
			s.Track(point)
			points, err := styleUncertaintyGroup(s, c, point, group, span)
			if err != nil {
				return nil, err
			}
			symbol, err := c.SymbolBy(points, group)
			if err != nil {
				return nil, err
			}
			s.Track(symbol)
			size, err := c.SymbolSize(symbol, pointSize)
			if err != nil {
				return nil, err
			}
			s.Track(size)
			var meanMark chartsbind.ChartContent = size
			if !row.Annotation.IsEmpty() {
				meanMark, err = annotateChartMarkAligned(s, c, meanMark, AnnotationTop, swiftui.AlignCenter, row.Annotation, false)
				if err != nil {
					return nil, err
				}
			}
			if body != nil {
				draw, err := c.SymbolSymbol(meanMark, chartsbind.ValueBuilder[viewcore.SwiftValue]{Fallback: viewcore.SwiftValue{Value: body}})
				if err != nil {
					return nil, err
				}
				s.Track(draw)
				meanMark = draw
			}
			marks = append(marks, caps, meanMark)
		}
		return renderChartMarks(s, c, marks)
	})}
}

func styleUncertaintyGroup(s *viewcore.Scope, c *chartsbind.Library, mark chartsbind.ChartContent, group *chartsbind.PlottableValue[viewcore.SwiftValue], span *chartsbind.MarkDimension) (*chartsbind.SwiftOpaqueValue, error) {
	color, err := c.ForegroundStyleBy(mark, group)
	if err != nil {
		return nil, err
	}
	s.Track(color)
	positioned, err := c.Position(color, group, nil, span)
	if err != nil {
		return nil, err
	}
	s.Track(positioned)
	return positioned, nil
}
