//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// LinePointStyle styles a cardinal line and the points along it.
type LinePointStyle struct {
	Color              swiftui.Color
	Tension, LineWidth float64
	Point              ChartPointSymbol
}

// StyledLinePointChart draws a cardinal line, native point symbols and an
// optional horizontal rule. It copies points and the rule's dash pattern.
func StyledLinePointChart(xLabel, yLabel string, points []ChartPoint, style LinePointStyle, gate *ChartGate) ChartView {
	points = slices.Clone(points)
	if gate != nil {
		copy := *gate
		copy.Dash = slices.Clone(gate.Dash)
		gate = &copy
	}
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		a := chartstraining.Default()
		for _, err := range []error{c.Err(), a.Err()} {
			if err != nil {
				return nil, err
			}
		}
		marks := make([]chartsbind.ChartContent, 0, 2*len(points)+1)
		for _, point := range points {
			if !finiteChartCoordinate(point.Y) {
				return nil, fmt.Errorf("swiftui: line chart coordinate must be finite")
			}
			x, err := chartCoordinate(s, c, xLabel, point.X)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart X: %w", err)
			}
			y, err := chartCoordinate(s, c, yLabel, point.Y)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart Y: %w", err)
			}
			line, err := c.LineMark().NewXY(x, y)
			if err != nil {
				return nil, err
			}
			s.Track(line)
			styledLine, err := styleDateChartMark(s, c, a, line, "", DateChartMark{
				Color: &style.Color, Interpolation: DateInterpolationCardinal,
				InterpolationValue: style.Tension, StrokeWidth: style.LineWidth,
			})
			if err != nil {
				return nil, err
			}
			dot, err := c.PointMark().NewXY(x, y)
			if err != nil {
				return nil, err
			}
			s.Track(dot)
			styledDot, err := styleDateChartMark(s, c, a, dot, "", DateChartMark{
				Color: &style.Color, PointSymbol: &style.Point,
			})
			if err != nil {
				return nil, err
			}
			marks = append(marks, styledLine, styledDot)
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
