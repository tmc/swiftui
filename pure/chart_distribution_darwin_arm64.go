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

// CategoryRuleStyle describes a vertical rule and optional annotation.
type CategoryRuleStyle struct {
	CategoryRule
	Color      Color
	Width      float64
	Dash       []float64
	Annotation View
}

// CategoryDistributionChart draws uniformly styled integer bars and vertical
// category rules. It copies its input slices. A rule's nonzero annotation
// appears directly above the rule.
func CategoryDistributionChart(xLabel, yLabel string, bars []CategoryBar, color Color, radius float64, rules []CategoryRuleStyle) View {
	bars = slices.Clone(bars)
	rules = slices.Clone(rules)
	for i := range rules {
		rules[i].Dash = slices.Clone(rules[i].Dash)
	}
	return View{build: func(s *Scope) (swiftui.View, error) {
		if len(bars)+len(rules) == 0 {
			return Empty().Materialize(s)
		}
		c, sector := chartsbind.Default(), chartssector.Default()
		if err := errors.Join(c.Err(), sector.Err()); err != nil {
			return nil, err
		}
		dim, stack := c.MarkDimension().Automatic(), c.MarkStackingMethod().Standard()
		defer dim.Close()
		defer stack.Close()
		if dim == nil || stack == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		marks := make([]chartsbind.ChartContent, 0, len(bars)+len(rules))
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
			mark, err := styleDateChartMark(s, c, nil, base, "", DateChartMark{Color: &color})
			if err != nil {
				return nil, err
			}
			if radius != 0 {
				mark, err = roundCategoryBar(s, sector, mark, radius)
				if err != nil {
					return nil, err
				}
			}
			marks = append(marks, mark)
		}
		for _, rule := range rules {
			mark, err := distributionCategoryRule(s, c, rule)
			if err != nil {
				return nil, err
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	}}
}

func distributionCategoryRule(s *Scope, c *chartsbind.Library, rule CategoryRuleStyle) (chartsbind.ChartContent, error) {
	x, err := chartCoordinate(s, c, rule.Label, rule.Category)
	if err != nil {
		return nil, err
	}
	line, err := c.RuleMark().NewXYStartYEnd(x, nil, nil)
	if err != nil {
		return nil, err
	}
	s.Track(line)
	mark, err := styleDateChartMark(s, c, nil, line, "", DateChartMark{Color: &rule.Color, StrokeWidth: rule.Width, Dash: rule.Dash})
	if err != nil {
		return nil, err
	}
	if rule.Annotation.build == nil {
		return mark, nil
	}
	return annotateChartMark(s, c, mark, AnnotationTop, rule.Annotation, false)
}
