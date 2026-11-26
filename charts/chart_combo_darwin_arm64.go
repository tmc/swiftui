//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CategoryBarLineRow pairs a bar and a line value at one category.
type CategoryBarLineRow struct {
	Category       string
	Bar, LineValue float64
}

// CategoryBarLineStyle styles bars, a cardinal line, and its circular points.
type CategoryBarLineStyle struct {
	BarColor, LineColor                  swiftui.Color
	BarRadius, LineTension, LineWidth    float64
	PointSize, PointYOffset, PointZIndex float64
	PointShadow                          ChartMarkShadow
}

// ChartGate describes a horizontal reference line and its optional annotation.
type ChartGate struct {
	Label                string
	Value, Width, ZIndex float64
	Color                swiftui.Color
	Dash                 []float64
	Annotation           swiftui.View
}

// CategoryBarLineChart overlays rounded bars and a cardinal line with circular
// points, plus an optional horizontal reference line. It copies rows and dash.
func CategoryBarLineChart(xLabel, yLabel string, rows []CategoryBarLineRow, style CategoryBarLineStyle, gate *ChartGate) ChartView {
	rows = slices.Clone(rows)
	if gate != nil {
		copy := *gate
		copy.Dash = slices.Clone(gate.Dash)
		gate = &copy
	}
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		a := chartstraining.Default()
		p := chartssector.Default()
		for _, err := range []error{c.Err(), a.Err(), p.Err()} {
			if err != nil {
				return nil, err
			}
		}
		dim, stack := c.MarkDimension().Automatic(), c.MarkStackingMethod().Standard()
		defer dim.Close()
		defer stack.Close()
		if dim == nil || stack == nil {
			return nil, s.ValueError()
		}
		marks := make([]chartsbind.ChartContent, 0, len(rows)*3+1)
		for _, row := range rows {
			if !finiteChartCoordinate(row.Bar) || !finiteChartCoordinate(row.LineValue) {
				return nil, fmt.Errorf("swiftui: nonfinite bar or line value")
			}
			x, err := chartCoordinate(s, c, xLabel, row.Category)
			if err != nil {
				return nil, err
			}
			yBar, err := chartCoordinate(s, c, yLabel, row.Bar)
			if err != nil {
				return nil, err
			}
			yLine, err := chartCoordinate(s, c, yLabel, row.LineValue)
			if err != nil {
				return nil, err
			}
			bar, err := c.BarMark().NewXY(x, yBar, dim, dim, stack)
			if err != nil {
				return nil, err
			}
			s.Track(bar)
			barStyle, err := styleDateChartMark(s, c, a, bar, "", DateChartMark{Color: &style.BarColor})
			if err != nil {
				return nil, err
			}
			if style.BarRadius != 0 {
				rounded, err := roundCategoryBar(s, p, barStyle, style.BarRadius)
				if err != nil {
					return nil, err
				}
				barStyle = rounded
			}
			line, err := c.LineMark().NewXY(x, yLine)
			if err != nil {
				return nil, err
			}
			s.Track(line)
			lineStyle, err := styleDateChartMark(s, c, a, line, "", DateChartMark{
				Color: &style.LineColor, Interpolation: DateInterpolationCardinal, InterpolationValue: style.LineTension, StrokeWidth: style.LineWidth,
			})
			if err != nil {
				return nil, err
			}
			point, err := c.PointMark().NewXY(x, yLine)
			if err != nil {
				return nil, err
			}
			s.Track(point)
			pointStyle, err := styleCategoryPoint(s, c, a, point, style)
			if err != nil {
				return nil, err
			}
			marks = append(marks, barStyle, lineStyle, pointStyle)
		}
		if gate != nil {
			rule, err := makeChartGate(s, c, a, *gate)
			if err != nil {
				return nil, err
			}
			marks = append(marks, rule)
		}
		return renderChartMarks(s, c, marks)
	})}
}

func roundCategoryBar(s *viewcore.Scope, c *chartssector.Library, mark chartsbind.ChartContent, radius float64) (chartsbind.ChartContent, error) {
	raw, err := viewcore.CopySwiftValue(c.SwiftLibrary(), mark.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer raw.Close()
	out, err := c.CornerRadius(viewcore.SwiftValue{Value: raw}, radius, chartssector.RoundedCornerStyleContinuous)
	if err != nil {
		return nil, err
	}
	defer out.Close()
	box, err := viewcore.CopySwiftValue(chartsbind.Default().SwiftLibrary(), out.SwiftValue())
	if err != nil {
		return nil, err
	}
	s.Track(box)
	return viewcore.SwiftValue{Value: box}, nil
}

func styleCategoryPoint(s *viewcore.Scope, c *chartsbind.Library, a *chartstraining.Library, point *chartsbind.PointMark, style CategoryBarLineStyle) (chartsbind.ChartContent, error) {
	mark, err := styleDateChartMark(s, c, a, point, "", DateChartMark{Color: &style.LineColor})
	if err != nil {
		return nil, err
	}
	shapeLib := chartsdomain.Default()
	circle := shapeLib.BasicChartSymbolShape().Circle()
	if circle == nil {
		return nil, s.ValueError()
	}
	defer circle.Close()
	shape, err := viewcore.CopySwiftValue(c.SwiftLibrary(), circle.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer shape.Close()
	symbol, err := c.Symbol(mark, viewcore.SwiftValue{Value: shape})
	if err != nil {
		return nil, err
	}
	s.Track(symbol)
	size, err := c.SymbolSize(symbol, style.PointSize)
	if err != nil {
		return nil, err
	}
	s.Track(size)
	offset, err := c.OffsetXY(size, 0, style.PointYOffset)
	if err != nil {
		return nil, err
	}
	s.Track(offset)
	shadow, err := chartSectorShadow(s, c, offset, style.PointShadow)
	if err != nil {
		return nil, err
	}
	s.Track(shadow)
	out, err := c.ZIndex(shadow, style.PointZIndex)
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}

func makeChartGate(s *viewcore.Scope, c *chartsbind.Library, a *chartstraining.Library, spec ChartGate) (chartsbind.ChartContent, error) {
	if !finiteChartCoordinate(spec.Value) {
		return nil, fmt.Errorf("swiftui: nonfinite gate value")
	}
	y, err := chartCoordinate(s, c, spec.Label, spec.Value)
	if err != nil {
		return nil, err
	}
	rule, err := c.RuleMark().NewXStartXEndY(nil, nil, y)
	if err != nil {
		return nil, err
	}
	s.Track(rule)
	styled, err := styleDateChartMark(s, c, a, rule, "", DateChartMark{Color: &spec.Color, StrokeWidth: spec.Width, Dash: spec.Dash})
	if err != nil {
		return nil, err
	}
	if !spec.Annotation.IsEmpty() {
		styled, err = annotateChartMarkAligned(s, c, styled, AnnotationTopLeading, swiftui.AlignLeading, spec.Annotation, false)
		if err != nil {
			return nil, err
		}
	}
	out, err := c.ZIndex(styled, spec.ZIndex)
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}
