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
	return CategoryIntervalChart(xLabel, yLabel, ranges, nil)
}

// CategoryWhisker is a horizontal interval with a point at the same category.
type CategoryWhisker struct {
	Category          string
	Start, End, Point float64
}

// CategoryIntervalChart returns horizontal range bars followed by capped
// whiskers and their points. It copies both inputs and preserves endpoint
// order. The whisker caps use the benchmark chart dimensions.
func CategoryIntervalChart(xLabel, yLabel string, ranges []CategoryRange, whiskers []CategoryWhisker) View {
	ranges = append([]CategoryRange(nil), ranges...)
	whiskers = append([]CategoryWhisker(nil), whiskers...)
	return View{build: func(s *Scope) (swiftui.View, error) {
		if len(ranges)+len(whiskers) == 0 {
			return Empty().Materialize(s)
		}
		for i, r := range ranges {
			if !finiteChartCoordinate(r.Start) || !finiteChartCoordinate(r.End) {
				return nil, fmt.Errorf("ui: category range %d: endpoints must be finite", i)
			}
		}
		for i, w := range whiskers {
			if !finiteChartCoordinate(w.Start) || !finiteChartCoordinate(w.End) || !finiteChartCoordinate(w.Point) {
				return nil, fmt.Errorf("ui: category whisker %d: coordinates must be finite", i)
			}
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("ui: open Charts: %w", err)
		}
		marks := make([]chartsbind.ChartContent, 0, len(ranges)+4*len(whiskers))
		if len(ranges) != 0 {
			height, err := c.MarkDimension().Fixed(12)
			if err != nil {
				return nil, fmt.Errorf("ui: category range height: %w", err)
			}
			s.Track(height)
			for _, r := range ranges {
				start, end, category, err := categoryIntervalValues(s, c, xLabel, yLabel, r)
				if err != nil {
					return nil, err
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
		}
		if len(whiskers) != 0 {
			capWidth, err := c.MarkDimension().Ratio(0.28)
			if err != nil {
				return nil, fmt.Errorf("ui: category whisker cap width: %w", err)
			}
			s.Track(capWidth)
			capHeight, err := c.MarkDimension().Fixed(10)
			if err != nil {
				return nil, fmt.Errorf("ui: category whisker cap height: %w", err)
			}
			s.Track(capHeight)
			for _, w := range whiskers {
				parts, err := categoryWhiskerMarks(s, c, xLabel, yLabel, w, capWidth, capHeight)
				if err != nil {
					return nil, err
				}
				marks = append(marks, parts[:]...)
			}
		}
		return renderChartMarks(s, c, marks)
	}}
}

func categoryIntervalValues(s *Scope, c *chartsbind.Library, xLabel, yLabel string, r CategoryRange) (
	*chartsbind.PlottableValue[swiftValue], *chartsbind.PlottableValue[swiftValue], *chartsbind.PlottableValue[swiftValue], error,
) {
	start, err := chartCoordinate(s, c, xLabel, r.Start)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ui: category interval start: %w", err)
	}
	end, err := chartCoordinate(s, c, xLabel, r.End)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ui: category interval end: %w", err)
	}
	category, err := chartCoordinate(s, c, yLabel, r.Category)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ui: category interval label: %w", err)
	}
	return start, end, category, nil
}

func categoryWhiskerMarks(s *Scope, c *chartsbind.Library, xLabel, yLabel string, w CategoryWhisker, width, height *chartsbind.MarkDimension) ([4]chartsbind.ChartContent, error) {
	var parts [4]chartsbind.ChartContent
	start, end, category, err := categoryIntervalValues(s, c, xLabel, yLabel, CategoryRange{w.Category, w.Start, w.End})
	if err != nil {
		return parts, err
	}
	rule, err := c.RuleMark().NewXStartXEndYPlottableValuePlottableValuePlottableValue(start, end, category)
	if err != nil {
		return parts, fmt.Errorf("ui: create category whisker rule: %w", err)
	}
	s.Track(rule)
	parts[0] = rule
	for i, endpoint := range []*chartsbind.PlottableValue[swiftValue]{start, end} {
		cap, err := c.RectangleMark().NewXY(endpoint, category, width, height)
		if err != nil {
			return parts, fmt.Errorf("ui: create category whisker cap: %w", err)
		}
		s.Track(cap)
		parts[i+1] = cap
	}
	center, err := chartCoordinate(s, c, xLabel, w.Point)
	if err != nil {
		return parts, fmt.Errorf("ui: category whisker point: %w", err)
	}
	point, err := c.PointMark().NewXY(center, category)
	if err != nil {
		return parts, fmt.Errorf("ui: create category whisker point: %w", err)
	}
	s.Track(point)
	parts[3] = point
	return parts, nil
}
