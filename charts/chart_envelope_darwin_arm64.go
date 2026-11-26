//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"
	"unsafe"

	"github.com/tmc/swiftui/internal/chartsaxis"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartstrainingaxis"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartEnvelope describes a numeric whisker and interquartile box for a category.
type ChartEnvelope struct {
	Category                       string
	Minimum, Lower, Upper, Maximum float64
}

// CategoryEnvelopeChart draws native interquartile boxes and whiskers, with an
// optional full-height annotated reference rule. It copies its input.
func CategoryEnvelopeChart(rows []ChartEnvelope, reference ChartVerticalReference, annotation swiftui.View) ChartView {
	rows = slices.Clone(rows)
	reference.Dash = slices.Clone(reference.Dash)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		marks := make([]chartsbind.ChartContent, 0, len(rows)+1)
		for _, row := range rows {
			if !finiteChartCoordinate(row.Minimum) || !finiteChartCoordinate(row.Lower) ||
				!finiteChartCoordinate(row.Upper) || !finiteChartCoordinate(row.Maximum) ||
				row.Minimum > row.Lower || row.Lower > row.Upper || row.Upper > row.Maximum {
				return nil, fmt.Errorf("swiftui: invalid chart envelope for %q", row.Category)
			}
			mark, err := envelopeMark(s, c, row)
			if err != nil {
				return nil, err
			}
			marks = append(marks, mark)
		}
		if reference.Label != "" {
			rule, err := verticalChartRule(s, c, reference)
			if err != nil {
				return nil, err
			}
			rule, err = annotateChartMark(s, c, rule, AnnotationTopTrailing, annotation, false)
			if err != nil {
				return nil, err
			}
			marks = append(marks, rule)
		}
		return renderChartMarks(s, c, marks)
	})}
}

func envelopeMark(s *viewcore.Scope, c *chartsbind.Library, row ChartEnvelope) (chartsbind.ChartContent, error) {
	y, err := chartCoordinate(s, c, "Service", row.Category)
	if err != nil {
		return nil, err
	}
	endpoints := [4]*chartsbind.PlottableValue[viewcore.SwiftValue]{}
	for i, end := range []struct {
		label string
		value float64
	}{
		{"Min", row.Minimum}, {"Min", row.Maximum}, {"Q1", row.Lower}, {"Q1", row.Upper},
	} {
		endpoints[i], err = chartCoordinate(s, c, end.label, end.value)
		if err != nil {
			return nil, err
		}
	}
	whisker, err := c.RuleMark().NewXStartXEndYPlottableValuePlottableValuePlottableValue(endpoints[0], endpoints[1], y)
	if err != nil {
		return nil, err
	}
	s.Track(whisker)
	height, err := c.MarkDimension().Fixed(14)
	if err != nil {
		return nil, err
	}
	defer height.Close()
	box, err := c.RectangleMark().NewXStartXEndYHeightPlottableValuePlottableValuePlottableValueMarkDimension(endpoints[2], endpoints[3], y, height)
	if err != nil {
		return nil, err
	}
	s.Track(box)
	// Keep the legacy grouping: color and opacity apply to the combined
	// whisker and box. Its other three categorical rectangle cases are empty.
	pair, err := packChartContent(s, c, whisker, box)
	if err != nil {
		return nil, err
	}
	group := c.AnyChartContent().New(pair)
	if group == nil {
		return nil, c.Err()
	}
	s.Track(group)
	styled, err := c.ForegroundStyleBy(group, y)
	if err != nil {
		return nil, err
	}
	s.Track(styled)
	erased := c.AnyChartContent().New(styled)
	if erased == nil {
		return nil, c.Err()
	}
	s.Track(erased)
	faded, err := c.Opacity(erased, 0.92)
	if err != nil {
		return nil, err
	}
	s.Track(faded)
	return faded, nil
}

// ChartEnvelopeAxes sets the explicit categorical Y domain and label-only Y
// axis, with 50-second X ticks displayed in milliseconds.
func EnvelopeAxes(categories []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		categories = slices.Clone(categories)
		categoriesView := viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
			c := chartsdomain.Default()
			if err := c.Err(); err != nil {
				return nil, err
			}
			lib := c.SwiftLibrary()
			domain, err := chartCategoryDomain(lib, categories)
			if err != nil {
				return nil, err
			}
			defer domain.Close()
			root, err := erasedChartView(s, lib, v)
			if err != nil {
				return nil, err
			}
			defer root.Close()
			scale := c.ScaleType().Category()
			if scale == nil {
				return nil, c.Err()
			}
			defer scale.Close()
			out, err := c.ChartYScale(viewcore.SwiftValue{Value: root}, viewcore.SwiftValue{Value: domain}, scale)
			if err != nil {
				return nil, err
			}
			defer out.Close()
			return copySectorView(s, out.SwiftValue())
		})
		return envelopeAxis(envelopeAxis(categoriesView, true), false)
	}
}

func envelopeAxis(v swiftui.View, x bool) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsaxis.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		preset := c.AxisMarkPreset().Automatic()
		position := c.AxisMarkPosition().Automatic()
		defer preset.Close()
		defer position.Close()
		if preset == nil || position == nil {
			return nil, chartAxisError(c)
		}
		var values *chartsaxis.AxisMarkValues
		var fallback viewcore.SwiftValue
		var build func(*chartsaxis.AxisValue) (viewcore.SwiftValue, error)
		var err error
		if x {
			values, err = envelopeStride(c)
			if err != nil {
				return nil, err
			}
			defer values.Close()
			double, err := c.SwiftLibrary().TypeByMangledName("Sd")
			if err != nil {
				return nil, err
			}
			integer, err := c.SwiftLibrary().TypeByMangledName("Si")
			if err != nil {
				return nil, err
			}
			fallback, err = envelopeNumericLabel(c, "0 ms")
			if err != nil {
				return nil, err
			}
			build = func(axis *chartsaxis.AxisValue) (viewcore.SwiftValue, error) {
				n, ok, err := chartNumericAxisValue(axis, double, integer)
				if err != nil {
					return viewcore.SwiftValue{}, err
				}
				if !ok {
					return viewcore.SwiftValue{}, fmt.Errorf("swiftui: expected a numeric latency axis tick")
				}
				return envelopeNumericLabel(c, fmt.Sprintf("%.0f ms", n*1000))
			}
		} else {
			values = c.AxisMarkValues().Automatic()
			defer values.Close()
			label, err := trainingAxisLabel(chartstrainingaxis.Default(), false)
			if err != nil {
				return nil, err
			}
			defer label.Close()
			copied, err := viewcore.CopySwiftValue(c.SwiftLibrary(), label)
			if err != nil {
				return nil, err
			}
			fallback = viewcore.SwiftValue{Value: copied}
		}
		defer fallback.Close()
		if values == nil {
			return nil, chartAxisError(c)
		}
		marks, err := c.AxisMarks().NewPresetPositionValuesContent(preset, position, values,
			chartAxisBuilder{Fallback: fallback, BuildOwned: build})
		if err != nil {
			return nil, err
		}
		defer marks.Close()
		root, err := erasedChartView(s, c.SwiftLibrary(), v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		apply := c.ChartYAxis[viewcore.SwiftValue, *chartAxisMarks]
		if x {
			apply = c.ChartXAxis[viewcore.SwiftValue, *chartAxisMarks]
		}
		out, err := apply(viewcore.SwiftValue{Value: root}, chartsaxis.ValueBuilder[*chartAxisMarks]{Fallback: marks})
		if err != nil {
			return nil, err
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	})
}

func envelopeStride(c *chartsaxis.Library) (*chartsaxis.AxisMarkValues, error) {
	lib := c.SwiftLibrary()
	typ, err := lib.TypeByMangledName("Sd")
	if err != nil {
		return nil, err
	}
	step, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*float64)(dst) = 50
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer step.Close()
	round := false
	return c.AxisMarkValues().StrideByRoundLowerBound(viewcore.SwiftValue{Value: step}, &round, &round)
}

func envelopeNumericLabel(c *chartsaxis.Library, text string) (viewcore.SwiftValue, error) {
	raw := c.Text().NewVerbatim(text)
	defer raw.Close()
	if raw == nil {
		return viewcore.SwiftValue{}, chartAxisError(c)
	}
	mono := raw.MonospacedDigit()
	orientation := c.AxisValueLabelOrientation().Automatic()
	collision := c.AxisValueLabelCollisionResolution().Automatic()
	stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, []float64{3, 5}, 0)
	defer mono.Close()
	defer orientation.Close()
	defer collision.Close()
	defer stroke.Close()
	if mono == nil || orientation == nil || collision == nil || stroke == nil {
		return viewcore.SwiftValue{}, chartAxisError(c)
	}
	center := false
	grid := c.AxisGridLine().NewCenteredStroke(&center, stroke)
	defer grid.Close()
	if grid == nil {
		return viewcore.SwiftValue{}, chartAxisError(c)
	}
	label, err := c.AxisValueLabel().NewCenteredAnchorMultiLabelAlignmentCollisionResolutionOffsetsMarksOrientationHorizontalSpacingVerticalSpacingContent(
		nil, nil, nil, collision, nil, orientation, nil, nil, chartsaxis.ValueBuilder[*chartsaxis.Text]{Fallback: mono})
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer label.Close()
	return packChartAxis(c, grid, label)
}
