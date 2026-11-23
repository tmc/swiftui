//go:build darwin && arm64

package pure

import (
	"errors"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	"github.com/tmc/swiftui/pure/internal/chartssector"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// CategoryGroupBar describes an unstacked vertical bar in a named series.
type CategoryGroupBar[Y int | float64] struct {
	Category, Series string
	Value            Y
	Annotation       View
}

// GroupedCategoryBarChart draws unstacked bars in native series positions.
// The bar sequence is copied and annotations align top trailing.
func GroupedCategoryBarChart[Y int | float64](xLabel, yLabel, seriesLabel string, rows []CategoryGroupBar[Y], radius float64) View {
	rows = slices.Clone(rows)
	return View{build: func(s *Scope) (swiftui.View, error) {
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
			if row.Annotation.build != nil {
				mark, err = annotateChartMarkAligned(s, c, mark, AnnotationTopTrailing, AlignTrailing, row.Annotation, false)
				if err != nil {
					return nil, err
				}
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	}}
}
