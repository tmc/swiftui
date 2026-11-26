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
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CategoryScatterPoint places a circular point in a named category and series.
type CategoryScatterPoint struct {
	Category, Series string
	Value            float64
	Annotation       swiftui.View
}

// CategoryScatterChart draws native circular points and an optional horizontal
// rule in source order. It copies the points and rule dash pattern.
func CategoryScatterChart(xLabel, yLabel, seriesLabel string, points []CategoryScatterPoint, size, yOffset float64, rule *ChartGate) ChartView {
	points = slices.Clone(points)
	if rule != nil {
		cp := *rule
		cp.Dash = slices.Clone(cp.Dash)
		rule = &cp
	}
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c, a, shapes := chartsbind.Default(), chartstraining.Default(), chartsdomain.Default()
		if err := errors.Join(c.Err(), a.Err(), shapes.Err()); err != nil {
			return nil, err
		}
		circle := shapes.BasicChartSymbolShape().Circle()
		defer circle.Close()
		if circle == nil {
			return nil, errors.Join(shapes.Err(), swiftgo.ErrClosed)
		}
		shape, err := viewcore.CopySwiftValue(c.SwiftLibrary(), circle.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer shape.Close()
		marks := make([]chartsbind.ChartContent, 0, len(points)+1)
		for _, row := range points {
			if !finiteChartCoordinate(row.Value) {
				return nil, fmt.Errorf("swiftui: nonfinite category scatter point")
			}
			x, err := chartCoordinate(s, c, xLabel, row.Category)
			if err != nil {
				return nil, err
			}
			y, err := chartCoordinate(s, c, yLabel, row.Value)
			if err != nil {
				return nil, err
			}
			point, err := c.PointMark().NewXY(x, y)
			if err != nil {
				return nil, err
			}
			s.Track(point)
			styled, err := styleDateChartMark(s, c, a, point, seriesLabel, DateChartMark{Series: row.Series})
			if err != nil {
				return nil, err
			}
			symbol, err := c.Symbol(styled, viewcore.SwiftValue{Value: shape})
			if err != nil {
				return nil, err
			}
			s.Track(symbol)
			sized, err := c.SymbolSize(symbol, size)
			if err != nil {
				return nil, err
			}
			s.Track(sized)
			offset, err := c.OffsetXY(sized, 0, yOffset)
			if err != nil {
				return nil, err
			}
			s.Track(offset)
			var mark chartsbind.ChartContent = offset
			if !row.Annotation.IsEmpty() {
				mark, err = annotateChartMarkAligned(s, c, mark, AnnotationTop, swiftui.AlignCenter, row.Annotation, false)
				if err != nil {
					return nil, err
				}
			}
			marks = append(marks, mark)
		}
		if rule != nil {
			mark, err := makeChartGate(s, c, a, *rule)
			if err != nil {
				return nil, err
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	})}
}
