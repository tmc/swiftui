//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartssector"
)

// ChartVerticalReference describes a native full-height reference rule.
type ChartVerticalReference struct {
	Label               string
	X                   float64
	Color               swiftui.Color
	LineWidth           float64
	Dash                []float64
	AccessibilityHidden bool
}

// ChartIntervalAccessibility describes the label and value of one interval
// range or center point. Index addresses the selected array within Series.
type ChartIntervalAccessibility struct {
	Series, Index int
	Target        ChartAnnotationTarget
	Label, Value  string
}

// ChartIntervalOptions configures marks without altering the series scales.
// Nil opacities preserve the native defaults. Whisker options apply to the
// interval and caps. PointArea is measured in square points and defaults to
// Charts' native size when nil. WhiskerColors fixes whisker colors instead of
// registering their foreground style as a series. AutomaticPositionAxis
// leaves selection of the grouping axis to Charts.
type ChartIntervalOptions struct {
	Annotations                                []ChartIntervalAnnotation
	Accessibility                              []ChartIntervalAccessibility
	Reference                                  *ChartVerticalReference
	RangeOpacity, WhiskerOpacity, PointOpacity *float64
	PointArea                                  *float64
	PointSymbol                                *swiftui.View
	HideWhiskersFromAccessibility              bool
	RangeCornerRadius                          float64
	WhiskerColors                              []ChartSeriesColor
	AutomaticPositionAxis                      bool
}

func planIntervalAccessibility(series []CategoryIntervalSeries, specs []ChartIntervalAccessibility) (map[[2]int]ChartIntervalAccessibility, error) {
	if len(specs) == 0 {
		return nil, nil
	}
	plan := make(map[[2]int]ChartIntervalAccessibility, len(specs))
	for i, spec := range specs {
		if spec.Series < 0 || spec.Series >= len(series) {
			return nil, fmt.Errorf("swiftui: chart accessibility %d: series %d out of range", i, spec.Series)
		}
		row := series[spec.Series]
		index, count := spec.Index, len(row.Ranges)
		switch spec.Target {
		case ChartAnnotationTargetRange:
		case ChartAnnotationTargetWhiskerPoint:
			index, count = len(row.Ranges)+4*spec.Index+3, len(row.Whiskers)
		default:
			return nil, fmt.Errorf("swiftui: chart accessibility %d: unknown target %d", i, spec.Target)
		}
		if spec.Index < 0 || spec.Index >= count {
			return nil, fmt.Errorf("swiftui: chart accessibility %d: mark index %d out of range", i, spec.Index)
		}
		key := [2]int{spec.Series, index}
		if _, ok := plan[key]; ok {
			return nil, fmt.Errorf("swiftui: chart accessibility %d: duplicate mark", i)
		}
		plan[key] = spec
	}
	return plan, nil
}

func applyIntervalAccessibility(s *viewcore.Scope, c *chartsbind.Library, mark chartsbind.ChartContent, spec ChartIntervalAccessibility) (chartsbind.ChartContent, error) {
	for _, entry := range [...]struct {
		text  string
		apply func(chartsbind.ChartContent, *chartsbind.Text) (*chartsbind.SwiftOpaqueValue, error)
	}{
		{spec.Label, c.AccessibilityLabel[chartsbind.ChartContent]},
		{spec.Value, c.AccessibilityValue[chartsbind.ChartContent]},
	} {
		raw := s.Lib().Text().NewVerbatim(entry.text)
		if raw == nil {
			return nil, s.ValueError()
		}
		s.Track(raw)
		owned, err := viewcore.CopySwiftValue(c.SwiftLibrary(), raw.SwiftValue())
		if err != nil {
			return nil, err
		}
		s.Track(owned)
		text, err := c.Text().AdoptSwiftValue(owned)
		if err != nil {
			return nil, err
		}
		result, err := entry.apply(mark, text)
		if err != nil {
			return nil, err
		}
		s.Track(result)
		mark = result
	}
	return mark, nil
}

func styleIntervalMarks(s *viewcore.Scope, c *chartsbind.Library, marks []chartsbind.ChartContent, ranges int, opts ChartIntervalOptions) error {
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
					return fmt.Errorf("swiftui: whisker point area: %w", err)
				}
				s.Track(out)
				mark = out
			}
		}
		if opacity != nil {
			out, err := c.Opacity(mark, *opacity)
			if err != nil {
				return fmt.Errorf("swiftui: interval opacity: %w", err)
			}
			s.Track(out)
			mark = out
		}
		if i < ranges && opts.RangeCornerRadius != 0 {
			out, err := roundedSectorMark(chartssector.Default(), c, mark, opts.RangeCornerRadius)
			if err != nil {
				return fmt.Errorf("swiftui: interval corner radius: %w", err)
			}
			s.Track(out)
			mark = viewcore.SwiftValue{Value: out}
		}
		if whiskerPart && opts.HideWhiskersFromAccessibility {
			out, err := c.AccessibilityHidden(mark, true)
			if err != nil {
				return fmt.Errorf("swiftui: whisker accessibility: %w", err)
			}
			s.Track(out)
			mark = out
		}
		marks[i] = mark
	}
	return nil
}

func verticalChartRule(s *viewcore.Scope, c *chartsbind.Library, ref ChartVerticalReference) (chartsbind.ChartContent, error) {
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
	color, err := viewcore.MaterializeColor(s, ref.Color)
	if err != nil {
		return nil, err
	}
	colorValue, err := viewcore.CopySwiftValue(c.SwiftLibrary(), color.SwiftValue())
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
	style := s.Lib().StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(ref.LineWidth, 0, 0, 10, ref.Dash, 0)
	if style == nil {
		return nil, s.ValueError()
	}
	s.Track(style)
	styleValue, err := viewcore.CopySwiftValue(c.SwiftLibrary(), style.SwiftValue())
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
