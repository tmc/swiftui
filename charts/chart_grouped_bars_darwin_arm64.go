//go:build darwin && arm64

package charts

import (
	"errors"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CategoryGroupBar describes an unstacked vertical bar in a named series.
type CategoryGroupBar[Y int | float64] struct {
	Category, Series string
	Value            Y
	Annotation       swiftui.View
}

// GroupedCategoryBarChart draws unstacked bars in native series positions.
// The bar sequence is copied and annotations align top trailing.
func GroupedCategoryBarChart[Y int | float64](xLabel, yLabel, seriesLabel string, rows []CategoryGroupBar[Y], radius float64) ChartView {
	rows = slices.Clone(rows)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c, shapes := chartsbind.Default(), chartssector.Default()
		if err := errors.Join(c.Err(), shapes.Err()); err != nil {
			return nil, err
		}
		span, stack := c.MarkDimension().Automatic(), c.MarkStackingMethod().Unstacked()
		defer span.Close()
		defer stack.Close()
		if span == nil || stack == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		marks := make([]chartsbind.ChartContent, 0, len(rows))
		for _, row := range rows {
			x, err := chartCoordinate(s, c, xLabel, row.Category)
			if err != nil {
				return nil, err
			}
			y, err := chartCoordinate(s, c, yLabel, row.Value)
			if err != nil {
				return nil, err
			}
			group, err := chartCoordinate(s, c, seriesLabel, row.Series)
			if err != nil {
				return nil, err
			}
			bar, err := c.BarMark().NewXY(x, y, span, span, stack)
			if err != nil {
				return nil, err
			}
			s.Track(bar)
			colored, err := c.ForegroundStyleBy(bar, group)
			if err != nil {
				return nil, err
			}
			s.Track(colored)
			positioned, err := c.Position(colored, group, nil, span)
			if err != nil {
				return nil, err
			}
			s.Track(positioned)
			var mark chartsbind.ChartContent = positioned
			if radius != 0 {
				mark, err = roundCategoryBar(s, shapes, mark, radius)
				if err != nil {
					return nil, err
				}
			}
			if !row.Annotation.IsEmpty() {
				mark, err = annotateChartMarkAligned(s, c, mark, AnnotationTopTrailing, swiftui.AlignTrailing, row.Annotation, false)
				if err != nil {
					return nil, err
				}
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	})}
}
