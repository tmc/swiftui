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

// StyledCategoryBar is an integer bar styled by its category.
type StyledCategoryBar struct {
	Category   string
	Value      int
	Annotation swiftui.View
}

// StyledCategoryBarChart draws category-styled integer bars in input order.
// Each nonzero annotation appears above its bar. The input is copied.
func StyledCategoryBarChart(xLabel, yLabel string, bars []StyledCategoryBar, cornerRadius float64) ChartView {
	bars = slices.Clone(bars)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		p := chartssector.Default()
		if err := errors.Join(c.Err(), p.Err()); err != nil {
			return nil, err
		}
		dim, stack := c.MarkDimension().Automatic(), c.MarkStackingMethod().Standard()
		defer dim.Close()
		defer stack.Close()
		if dim == nil || stack == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		marks := make([]chartsbind.ChartContent, 0, len(bars))
		for _, bar := range bars {
			x, err := chartCoordinate(s, c, xLabel, bar.Category)
			if err != nil {
				return nil, err
			}
			y, err := chartCoordinate(s, c, yLabel, bar.Value)
			if err != nil {
				return nil, err
			}
			base, err := c.BarMark().NewXY(x, y, dim, dim, stack)
			if err != nil {
				return nil, err
			}
			s.Track(base)
			color, err := c.ForegroundStyleBy(base, x)
			if err != nil {
				return nil, err
			}
			s.Track(color)
			var mark chartsbind.ChartContent = color
			if cornerRadius != 0 {
				mark, err = roundCategoryBar(s, p, mark, cornerRadius)
				if err != nil {
					return nil, err
				}
			}
			if !bar.Annotation.IsEmpty() {
				mark, err = annotateChartMarkAligned(s, c, mark, AnnotationTop, swiftui.AlignCenter, bar.Annotation, false)
				if err != nil {
					return nil, err
				}
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	})}
}
