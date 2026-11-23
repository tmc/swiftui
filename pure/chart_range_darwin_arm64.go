//go:build darwin && arm64

package pure

import (
	"fmt"

	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// CategoryRange is a horizontal interval at one category.
type CategoryRange struct {
	Category   string
	Start, End float64
}

// CategoryRangeChart returns native rectangle marks with numeric X endpoints
// and named Y categories. The intervals are 12 points high. The chart copies
// ranges and passes finite endpoints to Charts in their original order.
func CategoryRangeChart(xLabel, yLabel string, ranges []CategoryRange) View {
	ranges = append([]CategoryRange(nil), ranges...)
	return View{build: func(s *Scope) (swiftui.View, error) {
		if len(ranges) == 0 {
			return Empty().Materialize(s)
		}
		for i, r := range ranges {
			if !finiteChartCoordinate(r.Start) || !finiteChartCoordinate(r.End) {
				return nil, fmt.Errorf("ui: category range %d: endpoints must be finite", i)
			}
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("ui: open Charts: %w", err)
		}
		height, err := c.MarkDimension().Fixed(12)
		if err != nil {
			return nil, fmt.Errorf("ui: category range height: %w", err)
		}
		s.Track(height)
		marks := make([]chartsbind.ChartContent, 0, len(ranges))
		for _, r := range ranges {
			start, err := chartCoordinate(s, c, xLabel, r.Start)
			if err != nil {
				return nil, fmt.Errorf("ui: category range start: %w", err)
			}
			end, err := chartCoordinate(s, c, xLabel, r.End)
			if err != nil {
				return nil, fmt.Errorf("ui: category range end: %w", err)
			}
			category, err := chartCoordinate(s, c, yLabel, r.Category)
			if err != nil {
				return nil, fmt.Errorf("ui: category range label: %w", err)
			}
			mark, err := c.RectangleMark().NewXStartXEndYHeightPlottableValuePlottableValuePlottableValueMarkDimension(
				start, end, category, height,
			)
			if err != nil {
				return nil, fmt.Errorf("ui: create category range mark: %w", err)
			}
			s.Track(mark)
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	}}
}
