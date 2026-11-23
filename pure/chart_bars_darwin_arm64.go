//go:build darwin && arm64

package pure

import (
	"fmt"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// CategoryBar is a named category and its integer value in a bar chart.
type CategoryBar struct {
	Category string
	Value    int
}

// CategoryRule is a full-height reference line at one labeled category.
type CategoryRule struct {
	Label    string
	Category string
}

// CategoryBarChart returns native Swift Charts bars with automatic dimensions,
// standard stacking, and optional reference rules. It copies both inputs.
func CategoryBarChart(xLabel, yLabel string, bars []CategoryBar, rules ...CategoryRule) View {
	bars = append([]CategoryBar(nil), bars...)
	rules = append([]CategoryRule(nil), rules...)
	return View{build: func(s *Scope) (swiftui.View, error) {
		if len(bars)+len(rules) == 0 {
			return Empty().Materialize(s)
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("ui: open Charts: %w", err)
		}
		marks := make([]chartsbind.ChartContent, 0, len(bars)+len(rules))
		if len(bars) != 0 {
			dimension := c.MarkDimension().Automatic()
			stacking := c.MarkStackingMethod().Standard()
			if dimension == nil || stacking == nil {
				_ = dimension.Close()
				_ = stacking.Close()
				if err := c.Err(); err != nil {
					return nil, fmt.Errorf("ui: bar chart defaults: %w", err)
				}
				return nil, fmt.Errorf("ui: bar chart defaults: %w", swiftgo.ErrClosed)
			}
			s.Track(dimension)
			s.Track(stacking)
			for _, bar := range bars {
				x, err := chartCoordinate(s, c, xLabel, bar.Category)
				if err != nil {
					return nil, fmt.Errorf("ui: bar chart category: %w", err)
				}
				y, err := chartCoordinate(s, c, yLabel, bar.Value)
				if err != nil {
					return nil, fmt.Errorf("ui: bar chart value: %w", err)
				}
				mark, err := c.BarMark().NewXY(x, y, dimension, dimension, stacking)
				if err != nil {
					return nil, fmt.Errorf("ui: create bar mark: %w", err)
				}
				s.Track(mark)
				marks = append(marks, mark)
			}
		}
		for _, rule := range rules {
			x, err := chartCoordinate(s, c, rule.Label, rule.Category)
			if err != nil {
				return nil, fmt.Errorf("ui: rule category: %w", err)
			}
			mark, err := c.RuleMark().NewXYStartYEnd(x, nil, nil)
			if err != nil {
				return nil, fmt.Errorf("ui: create category rule: %w", err)
			}
			s.Track(mark)
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	}}
}
