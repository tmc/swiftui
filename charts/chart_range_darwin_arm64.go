//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CategoryRange is a horizontal interval at one category.
type CategoryRange struct {
	Category   string
	Start, End float64
}

// CategoryRangeChart returns native rectangle marks with numeric X endpoints
// and named Y categories. The intervals are 12 points high. The chart copies
// ranges and passes finite endpoints to Charts in their original order.
func CategoryRangeChart(xLabel, yLabel string, ranges []CategoryRange) ChartView {
	return ChartView{CategoryIntervalChart(xLabel, yLabel, ranges, nil).View()}
}

// CategoryWhisker is a horizontal interval with a point at the same category.
type CategoryWhisker struct {
	Category          string
	Start, End, Point float64
}

// CategoryIntervalChart returns horizontal range bars followed by capped
// whiskers and their points. It copies both inputs and preserves endpoint
// order.
func CategoryIntervalChart(xLabel, yLabel string, ranges []CategoryRange, whiskers []CategoryWhisker) ChartView {
	return ChartView{categoryIntervalChart(xLabel, yLabel, "", []CategoryIntervalSeries{{Ranges: ranges, Whiskers: whiskers}}, false, false, false, ChartIntervalOptions{})}
}

// CategoryIntervalSeries holds one group of horizontal ranges and whiskers.
type CategoryIntervalSeries struct {
	Name     string
	Ranges   []CategoryRange
	Whiskers []CategoryWhisker
}

// GroupedCategoryIntervalChart positions the marks by series name using
// the vertical axis and Charts' automatic span. It copies the series and their marks.
func GroupedCategoryIntervalChart(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries) ChartView {
	return ChartView{categoryIntervalChart(xLabel, yLabel, seriesLabel, series, true, false, false, ChartIntervalOptions{})}
}

func categoryIntervalChart(xLabel, yLabel, seriesLabel string, input []CategoryIntervalSeries, grouped, colored, symbolized bool, opts ChartIntervalOptions) swiftui.View {
	annotationPlan, annotationErr := planIntervalAnnotations(input, opts.Annotations)
	accessibility, accessibilityErr := planIntervalAccessibility(input, opts.Accessibility)
	fixedWhiskerColors := make(map[string]swiftui.Color, len(opts.WhiskerColors))
	for _, scale := range opts.WhiskerColors {
		fixedWhiskerColors[scale.Name] = scale.Color
	}
	if opts.Reference != nil {
		ref := *opts.Reference
		ref.Dash = slices.Clone(ref.Dash)
		opts.Reference = &ref
	}
	for _, option := range []**float64{&opts.RangeOpacity, &opts.WhiskerOpacity, &opts.PointOpacity, &opts.PointArea} {
		if *option != nil {
			value := **option
			*option = &value
		}
	}
	var symbol swiftui.View
	if opts.PointSymbol != nil {
		symbol = *opts.PointSymbol
	}
	series := make([]CategoryIntervalSeries, len(input))
	hasMarks := false
	for i, row := range input {
		series[i] = CategoryIntervalSeries{
			Name:     row.Name,
			Ranges:   append([]CategoryRange(nil), row.Ranges...),
			Whiskers: append([]CategoryWhisker(nil), row.Whiskers...),
		}
		hasMarks = hasMarks || len(row.Ranges)+len(row.Whiskers) != 0
	}
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if annotationErr != nil {
			return nil, annotationErr
		}
		if accessibilityErr != nil {
			return nil, accessibilityErr
		}
		if !hasMarks && opts.Reference == nil {
			return viewcore.MaterializeView(s, swiftui.Empty())
		}
		for _, row := range series {
			if err := validateCategoryIntervals(row); err != nil {
				return nil, err
			}
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts: %w", err)
		}
		var axis *chartsbind.Axis
		if grouped && !opts.AutomaticPositionAxis {
			var err error
			axis, err = categorySeriesAxis(s, c)
			if err != nil {
				return nil, fmt.Errorf("swiftui: category interval grouping axis: %w", err)
			}
		}
		var symbolBody *swiftgo.Value
		if !symbol.IsEmpty() {
			body, err := viewcore.MaterializeView(s, symbol)
			if err != nil {
				return nil, err
			}
			symbolBody, err = viewcore.CopySwiftValue(c.SwiftLibrary(), body.SwiftValue())
			if err != nil {
				return nil, err
			}
			defer symbolBody.Close()
		}
		var marks []chartsbind.ChartContent
		for i, row := range series {
			if len(row.Ranges)+len(row.Whiskers) == 0 {
				continue
			}
			parts, err := categorySeriesMarks(s, c, xLabel, yLabel, row.Ranges, row.Whiskers)
			if err != nil {
				return nil, err
			}
			if grouped {
				fixed, hasFixed := fixedWhiskerColors[row.Name]
				if err := positionCategorySeries(s, c, seriesLabel, row.Name, axis, parts, len(row.Ranges), colored, symbolized, fixed, hasFixed); err != nil {
					return nil, err
				}
			}
			if err := styleIntervalMarks(s, c, parts, len(row.Ranges), opts); err != nil {
				return nil, err
			}
			for index, part := range parts {
				if spec, ok := accessibility[[2]int{i, index}]; ok {
					result, err := applyIntervalAccessibility(s, c, part, spec)
					if err != nil {
						return nil, fmt.Errorf("swiftui: series %d mark %d accessibility: %w", i, index, err)
					}
					parts[index] = result
				}
			}
			for _, a := range annotationPlan[i] {
				result, err := annotateIntervalMark(s, c, parts[a.mark], a.annotation)
				if err != nil {
					return nil, fmt.Errorf("swiftui: series %d mark %d: %w", i, a.mark, err)
				}
				parts[a.mark] = result
			}
			if symbolBody != nil {
				for index := len(row.Ranges) + 3; index < len(parts); index += 4 {
					result, err := c.SymbolSymbol(parts[index], chartsbind.ValueBuilder[viewcore.SwiftValue]{Fallback: viewcore.SwiftValue{Value: symbolBody}})
					if err != nil {
						return nil, fmt.Errorf("swiftui: series %d point symbol: %w", i, err)
					}
					s.Track(result)
					parts[index] = result
				}
			}
			marks = append(marks, parts...)
		}
		if opts.Reference != nil {
			rule, err := verticalChartRule(s, c, *opts.Reference)
			if err != nil {
				return nil, fmt.Errorf("swiftui: vertical chart reference: %w", err)
			}
			marks = append(marks, rule)
		}
		return renderChartMarks(s, c, marks)
	})
}

func validateCategoryIntervals(row CategoryIntervalSeries) error {
	for i, r := range row.Ranges {
		if !finiteChartCoordinate(r.Start) || !finiteChartCoordinate(r.End) {
			return fmt.Errorf("swiftui: category range %d: endpoints must be finite", i)
		}
	}
	for i, w := range row.Whiskers {
		if !finiteChartCoordinate(w.Start) || !finiteChartCoordinate(w.End) || !finiteChartCoordinate(w.Point) {
			return fmt.Errorf("swiftui: category whisker %d: coordinates must be finite", i)
		}
	}
	return nil
}

func categorySeriesAxis(s *viewcore.Scope, c *chartsbind.Library) (*chartsbind.Axis, error) {
	namespace := c.Axis()
	typ, err := namespace.SwiftType()
	if err != nil {
		return nil, err
	}
	if layout := typ.Layout(); layout.Size != 1 || !layout.Trivial {
		return nil, fmt.Errorf("expected a trivial one-byte axis, got size %d", layout.Size)
	}
	// swiftuibind exposes the same frozen enum as a Go byte. Charts
	// uses a value wrapper so its Optional<Axis> can copy the payload.
	value, err := c.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
		*(*uint8)(dst) = uint8(swiftuibind.AxisVertical)
		return nil
	})
	if err != nil {
		return nil, err
	}
	axis, err := namespace.AdoptSwiftValue(value)
	if err != nil {
		_ = value.Close()
		return nil, err
	}
	s.Track(axis)
	return axis, nil
}

func positionCategorySeries(s *viewcore.Scope, c *chartsbind.Library, label, name string, axis *chartsbind.Axis, marks []chartsbind.ChartContent, ranges int, colored, symbolized bool, fixed swiftui.Color, hasFixed bool) error {
	group, err := chartCoordinate(s, c, label, name)
	if err != nil {
		return fmt.Errorf("swiftui: category interval series: %w", err)
	}
	span := c.MarkDimension().Automatic()
	if span == nil {
		return fmt.Errorf("swiftui: category interval group span: %w", errors.Join(c.Err(), swiftgo.ErrClosed))
	}
	s.Track(span)
	var fixedValue *swiftgo.Value
	if hasFixed {
		color, err := viewcore.MaterializeColor(s, fixed)
		if err != nil {
			return err
		}
		fixedValue, err = viewcore.CopySwiftValue(c.SwiftLibrary(), color.SwiftValue())
		if err != nil {
			return err
		}
		defer fixedValue.Close()
	}
	for i, mark := range marks {
		out, err := c.Position(mark, group, axis, span)
		if err != nil {
			return fmt.Errorf("swiftui: position category interval mark: %w", err)
		}
		s.Track(out)
		previous := out
		if fixedValue != nil && i >= ranges && (i-ranges)%4 != 3 {
			out, err = c.ForegroundStyle(out, viewcore.SwiftValue{Value: fixedValue})
		} else if colored {
			out, err = c.ForegroundStyleBy(out, group)
		}
		if err != nil {
			return fmt.Errorf("swiftui: color category interval mark: %w", err)
		}
		if out != previous {
			s.Track(out)
		}
		if _, point := mark.(*chartsbind.PointMark); symbolized && point {
			out, err = c.SymbolBy(out, group)
			if err != nil {
				return fmt.Errorf("swiftui: symbolize category interval point: %w", err)
			}
			s.Track(out)
		}
		marks[i] = out
	}

	return nil
}

func categorySeriesMarks(s *viewcore.Scope, c *chartsbind.Library, xLabel, yLabel string, ranges []CategoryRange, whiskers []CategoryWhisker) ([]chartsbind.ChartContent, error) {
	marks := make([]chartsbind.ChartContent, 0, len(ranges)+4*len(whiskers))
	if len(ranges) != 0 {
		height, err := c.MarkDimension().Fixed(12)
		if err != nil {
			return nil, fmt.Errorf("swiftui: category range height: %w", err)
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
				return nil, fmt.Errorf("swiftui: create category range mark: %w", err)
			}
			s.Track(mark)
			marks = append(marks, mark)
		}
	}
	if len(whiskers) != 0 {
		capWidth, err := c.MarkDimension().Ratio(0.28)
		if err != nil {
			return nil, fmt.Errorf("swiftui: category whisker cap width: %w", err)
		}
		s.Track(capWidth)
		capHeight, err := c.MarkDimension().Fixed(10)
		if err != nil {
			return nil, fmt.Errorf("swiftui: category whisker cap height: %w", err)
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
	return marks, nil
}

func categoryIntervalValues(s *viewcore.Scope, c *chartsbind.Library, xLabel, yLabel string, r CategoryRange) (
	*chartsbind.PlottableValue[viewcore.SwiftValue], *chartsbind.PlottableValue[viewcore.SwiftValue], *chartsbind.PlottableValue[viewcore.SwiftValue], error,
) {
	start, err := chartCoordinate(s, c, xLabel, r.Start)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("swiftui: category interval start: %w", err)
	}
	end, err := chartCoordinate(s, c, xLabel, r.End)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("swiftui: category interval end: %w", err)
	}
	category, err := chartCoordinate(s, c, yLabel, r.Category)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("swiftui: category interval label: %w", err)
	}
	return start, end, category, nil
}

func categoryWhiskerMarks(s *viewcore.Scope, c *chartsbind.Library, xLabel, yLabel string, w CategoryWhisker, width, height *chartsbind.MarkDimension) ([4]chartsbind.ChartContent, error) {
	var parts [4]chartsbind.ChartContent
	start, end, category, err := categoryIntervalValues(s, c, xLabel, yLabel, CategoryRange{w.Category, w.Start, w.End})
	if err != nil {
		return parts, err
	}
	rule, err := c.RuleMark().NewXStartXEndYPlottableValuePlottableValuePlottableValue(start, end, category)
	if err != nil {
		return parts, fmt.Errorf("swiftui: create category whisker rule: %w", err)
	}
	s.Track(rule)
	parts[0] = rule
	for i, endpoint := range []*chartsbind.PlottableValue[viewcore.SwiftValue]{start, end} {
		cap, err := c.RectangleMark().NewXY(endpoint, category, width, height)
		if err != nil {
			return parts, fmt.Errorf("swiftui: create category whisker cap: %w", err)
		}
		s.Track(cap)
		parts[i+1] = cap
	}
	center, err := chartCoordinate(s, c, xLabel, w.Point)
	if err != nil {
		return parts, fmt.Errorf("swiftui: category whisker point: %w", err)
	}
	point, err := c.PointMark().NewXY(center, category)
	if err != nil {
		return parts, fmt.Errorf("swiftui: create category whisker point: %w", err)
	}
	s.Track(point)
	parts[3] = point
	return parts, nil
}
