//go:build darwin && arm64

package pure

import (
	"fmt"

	"github.com/tmc/swiftui/pure/internal/chartsbind"
)

// ChartVerticalReference describes a native full-height reference rule.
type ChartVerticalReference struct {
	Label               string
	X                   float64
	Color               Color
	LineWidth           float64
	Dash                []float64
	AccessibilityHidden bool
}

// ChartIntervalOptions configures marks without altering the series scales.
// Nil opacities preserve the native defaults. Whisker options apply to the
// interval and caps. PointArea is measured in square points and defaults to
// Charts' native size when nil.
type ChartIntervalOptions struct {
	Annotations                                []ChartIntervalAnnotation
	Reference                                  *ChartVerticalReference
	RangeOpacity, WhiskerOpacity, PointOpacity *float64
	PointArea                                  *float64
	HideWhiskersFromAccessibility              bool
}

func styleIntervalMarks(s *Scope, c *chartsbind.Library, marks []chartsbind.ChartContent, ranges int, opts ChartIntervalOptions) error {
	for i, mark := range marks {
		opacity := opts.WhiskerOpacity
		whiskerPart := i >= ranges && (i-ranges)%4 != 3
		if i < ranges {
			opacity = opts.RangeOpacity
		} else if !whiskerPart {
			opacity = opts.PointOpacity
			if opts.PointArea != nil {
				out, err := c.SymbolSize(mark, *opts.PointArea)
				if err != nil {
					return fmt.Errorf("ui: whisker point area: %w", err)
				}
				s.Track(out)
				mark = out
			}
		}
		if opacity != nil {
			out, err := c.Opacity(mark, *opacity)
			if err != nil {
				return fmt.Errorf("ui: interval opacity: %w", err)
			}
			s.Track(out)
			mark = out
		}
		if whiskerPart && opts.HideWhiskersFromAccessibility {
			out, err := c.AccessibilityHidden(mark, true)
			if err != nil {
				return fmt.Errorf("ui: whisker accessibility: %w", err)
			}
			s.Track(out)
			mark = out
		}
		marks[i] = mark
	}
	return nil
}

func verticalChartRule(s *Scope, c *chartsbind.Library, ref ChartVerticalReference) (chartsbind.ChartContent, error) {
	if !finiteChartCoordinate(ref.X) || !finiteChartCoordinate(ref.LineWidth) || ref.LineWidth < 0 {
		return nil, fmt.Errorf("reference coordinate and width must be finite and width nonnegative")
	}
	hasDash := false
	for _, n := range ref.Dash {
		if !finiteChartCoordinate(n) || n < 0 {
			return nil, fmt.Errorf("dash lengths must be finite and nonnegative")
		}
		hasDash = hasDash || n > 0
	}
	if len(ref.Dash) != 0 && !hasDash {
		return nil, fmt.Errorf("dash pattern must contain a positive length")
	}
	x, err := chartCoordinate(s, c, ref.Label, ref.X)
	if err != nil {
		return nil, err
	}
	rule, err := c.RuleMark().NewXYStartYEnd(x, nil, nil)
	if err != nil {
		return nil, err
	}
	s.Track(rule)
	color, err := ref.Color.materialize(s)
	if err != nil {
		return nil, err
	}
	colorValue, err := copyChartValue(c.SwiftLibrary(), color.SwiftValue())
	if err != nil {
		return nil, err
	}
	chartColor, err := c.Color().AdoptSwiftValue(colorValue)
	if err != nil {
		_ = colorValue.Close()
		return nil, err
	}
	s.Track(chartColor)
	colored, err := c.ForegroundStyle(rule, chartColor)
	if err != nil {
		return nil, err
	}
	s.Track(colored)
	style := s.lib.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(ref.LineWidth, 0, 0, 10, ref.Dash, 0)
	if style == nil {
		return nil, s.valueError()
	}
	s.Track(style)
	styleValue, err := copyChartValue(c.SwiftLibrary(), style.SwiftValue())
	if err != nil {
		return nil, err
	}
	chartStyle, err := c.StrokeStyle().AdoptSwiftValue(styleValue)
	if err != nil {
		_ = styleValue.Close()
		return nil, err
	}
	s.Track(chartStyle)
	dashed, err := c.LineStyle(colored, chartStyle)
	if err != nil {
		return nil, err
	}
	s.Track(dashed)
	if !ref.AccessibilityHidden {
		return dashed, nil
	}
	hidden, err := c.AccessibilityHidden(dashed, true)
	if err != nil {
		return nil, err
	}
	s.Track(hidden)
	return hidden, nil
}
