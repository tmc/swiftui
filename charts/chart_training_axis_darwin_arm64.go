//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsaxis"
	"github.com/tmc/swiftui/internal/chartstimeformat"
	"github.com/tmc/swiftui/internal/chartstrainingaxis"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type chartAxisStyle uint8

const (
	chartDateTicks chartAxisStyle = iota
	chartCategoryTicks
	chartAutomaticGrid
	chartRoundedGrid
	chartExplicitX
	chartExplicitY
	chartExplicitNumericX
	chartExplicitNumericY
	chartExplicitXLabels
	chartAutomaticGridLabels
	chartRoundedGridLabels
	chartUnroundedGridLabels
	chartAutomaticXLabels
	chartAutomaticYLabels
	chartExplicitNumericGridY
	chartExplicitNumericGridLabelsY
)

func (style chartAxisStyle) xAxis() bool {
	return style == chartDateTicks || style == chartCategoryTicks || style == chartExplicitX || style == chartExplicitNumericX || style == chartExplicitXLabels || style == chartAutomaticXLabels
}

// ChartXHourMinuteAxis uses native calendar minute ticks and Foundation
// hour-minute labels. Stride is expressed in calendar minutes.
func XHourMinuteAxis(stride int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartDateTicks, stride)
	}
}

// ChartYDashedGridAxis uses native automatic positions with dashed grid lines.
func YDashedGridAxis(desiredCount int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartAutomaticGrid, desiredCount)
	}
}

// ChartXCategoryTicks uses native automatic categorical X ticks and labels.
func XCategoryTicks() swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartCategoryTicks, 1)
	}
}

// ChartYDashedGridStride uses dashed grid lines at rounded Y strides.
func YDashedGridStride(step int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartRoundedGrid, step)
	}
}

type chartAxisBuilder = chartsaxis.BorrowedValueBuilder[*chartsaxis.AxisValue, viewcore.SwiftValue]
type chartAxisMarks = chartsaxis.AxisMarks[viewcore.SwiftValue]

func chartTrainingAxis(v swiftui.View, style chartAxisStyle, count int) swiftui.View {
	return chartStyledAxis(v, style, func(_ *viewcore.Scope, c *chartsaxis.Library, preset *chartsaxis.AxisMarkPreset, position *chartsaxis.AxisMarkPosition, builder chartAxisBuilder) (*chartAxisMarks, error) {
		if count <= 0 {
			return nil, fmt.Errorf("swiftui: chart axis count must be positive")
		}
		values, err := trainingAxisValues(c, style, count)
		if err != nil {
			return nil, err
		}
		defer values.Close()
		return c.AxisMarks().NewPresetPositionValuesContent(preset, position, values, builder)
	})
}

func chartStyledAxis(v swiftui.View, style chartAxisStyle, makeMarks func(*viewcore.Scope, *chartsaxis.Library, *chartsaxis.AxisMarkPreset, *chartsaxis.AxisMarkPosition, chartAxisBuilder) (*chartAxisMarks, error)) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsaxis.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		preset := c.AxisMarkPreset().Automatic()
		position := c.AxisMarkPosition().Automatic()
		defer preset.Close()
		defer position.Close()
		if preset == nil || position == nil {
			return nil, fmt.Errorf("swiftui: chart axis defaults: %w", chartAxisError(c))
		}
		pack, err := trainingAxisMark(c, style)
		if err != nil {
			return nil, err
		}
		defer pack.Value.Close()
		marks, err := makeMarks(s, c, preset, position, chartAxisBuilder{Fallback: pack})
		if err != nil {
			return nil, fmt.Errorf("swiftui: build chart axis: %w", err)
		}
		defer marks.Close()
		root, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		builder := chartsaxis.ValueBuilder[*chartsaxis.AxisMarks[viewcore.SwiftValue]]{Fallback: marks}
		apply := c.ChartYAxis[viewcore.SwiftValue, *chartsaxis.AxisMarks[viewcore.SwiftValue]]
		if style.xAxis() {
			apply = c.ChartXAxis[viewcore.SwiftValue, *chartsaxis.AxisMarks[viewcore.SwiftValue]]
		}
		out, err := apply(viewcore.SwiftValue{Value: root}, builder)
		if err != nil {
			return nil, fmt.Errorf("swiftui: set styled chart axis: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	})
}

func trainingAxisValues(c *chartsaxis.Library, style chartAxisStyle, count int) (*chartsaxis.AxisMarkValues, error) {
	if style == chartCategoryTicks || style == chartAutomaticXLabels || style == chartAutomaticYLabels {
		values := c.AxisMarkValues().Automatic()
		if values == nil {
			return nil, chartAxisError(c)
		}
		return values, nil
	}
	if style == chartRoundedGrid || style == chartRoundedGridLabels || style == chartUnroundedGridLabels {
		return trainingAxisStride(c, count, style != chartUnroundedGridLabels)
	}
	round := false
	if style == chartAutomaticGrid || style == chartAutomaticGridLabels {
		return c.AxisMarkValues().AutomaticDesiredCount(&count, &round, &round)
	}
	lib := c.SwiftLibrary()
	minute, err := TimeUnitMinute.materialize(lib)
	if err != nil {
		return nil, err
	}
	defer minute.Destroy()
	typ, err := c.CalendarComponent().SwiftType()
	if err != nil {
		return nil, err
	}
	owned, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.Copy(dst, minute.Pointer())
	})
	if err != nil {
		return nil, err
	}
	defer owned.Close()
	component, err := c.CalendarComponent().AdoptSwiftValue(owned)
	if err != nil {
		return nil, err
	}
	return c.AxisMarkValues().StrideByCount(component, count, &round, &round, nil)
}

func trainingAxisMark(c *chartsaxis.Library, style chartAxisStyle) (viewcore.SwiftValue, error) {
	native := chartstrainingaxis.Default()
	if err := native.Err(); err != nil {
		return viewcore.SwiftValue{}, err
	}
	label, err := trainingAxisLabel(native, style == chartDateTicks)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer label.Close()
	rawLabel, err := viewcore.CopySwiftValue(c.SwiftLibrary(), label)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	if style == chartExplicitXLabels || style == chartAutomaticXLabels || style == chartAutomaticYLabels {
		return viewcore.SwiftValue{Value: rawLabel}, nil
	}
	defer rawLabel.Close()

	yGrid := !style.xAxis() && style != chartExplicitNumericY
	if yGrid {
		stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, []float64{3, 5}, 0)
		defer stroke.Close()
		if stroke == nil {
			return viewcore.SwiftValue{}, fmt.Errorf("swiftui: chart axis grid stroke: %w", chartAxisError(c))
		}
		center := false
		grid := c.AxisGridLine().NewCenteredStroke(&center, stroke)
		defer grid.Close()
		if grid == nil {
			return viewcore.SwiftValue{}, fmt.Errorf("swiftui: chart axis grid: %w", chartAxisError(c))
		}
		if style == chartAutomaticGridLabels || style == chartRoundedGridLabels || style == chartUnroundedGridLabels || style == chartExplicitNumericGridLabelsY {
			return packChartAxis(c, grid, viewcore.SwiftValue{Value: rawLabel})
		}
		tick, err := copiedTrainingAxisTick(c, native, style)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		defer tick.Close()
		pair, err := c.BuildAxisMarkPair(grid, viewcore.SwiftValue{Value: tick})
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		defer pair.Close()
		return packChartAxis(c, pair, viewcore.SwiftValue{Value: rawLabel})
	}

	tick, err := copiedTrainingAxisTick(c, native, style)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer tick.Close()
	return packChartAxis(c, viewcore.SwiftValue{Value: tick}, viewcore.SwiftValue{Value: rawLabel})
}

func packChartAxis(c *chartsaxis.Library, first, second chartsaxis.AxisMark) (viewcore.SwiftValue, error) {
	pack, err := c.BuildAxisMarkPair(first, second)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	return viewcore.SwiftValue{Value: pack.SwiftValue()}, nil
}

func copiedTrainingAxisTick(c *chartsaxis.Library, native *chartstrainingaxis.Library, style chartAxisStyle) (*swiftgo.Value, error) {
	tick, err := trainingAxisTick(native, style)
	if err != nil {
		return nil, err
	}
	defer tick.Close()
	return viewcore.CopySwiftValue(c.SwiftLibrary(), tick.SwiftValue())
}

func trainingAxisTick(c *chartstrainingaxis.Library, style chartAxisStyle) (*chartstrainingaxis.AxisTick, error) {
	if style == chartCategoryTicks || style == chartExplicitNumericX || style == chartExplicitNumericY {
		length := c.AxisTickLength().Automatic()
		defer length.Close()
		if length == nil {
			return nil, chartTrainingAxisError(c)
		}
		tick := c.AxisTick().NewCenteredLength(nil, length)
		if tick == nil {
			return nil, chartTrainingAxisError(c)
		}
		return tick, nil
	}
	makeLength := c.AxisTickLength().LongestLabelExtendPastBy
	if style.xAxis() {
		makeLength = c.AxisTickLength().LabelExtendPastBy
	}
	extend := 2.0
	if style == chartExplicitY {
		extend = 3
	}
	length, err := makeLength(extend)
	if err != nil {
		return nil, err
	}
	defer length.Close()
	stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, nil, 0)
	defer stroke.Close()
	if stroke == nil {
		return nil, fmt.Errorf("swiftui: chart axis tick stroke: %w", chartTrainingAxisError(c))
	}
	center := false
	tick := c.AxisTick().NewCenteredLengthStroke(&center, length, stroke)
	if tick == nil {
		return nil, fmt.Errorf("swiftui: chart axis tick: %w", chartTrainingAxisError(c))
	}
	return tick, nil
}

func chartTrainingAxisError(c *chartstrainingaxis.Library) error {
	if err := c.Err(); err != nil {
		return err
	}
	return swiftgo.ErrClosed
}
func trainingAxisLabel(c *chartstrainingaxis.Library, x bool) (*swiftgo.Value, error) {
	native := c.AxisValueLabelNever()
	collision := c.AxisValueLabelCollisionResolution().Automatic()
	orientation := c.AxisValueLabelOrientation().Automatic()
	defer collision.Close()
	defer orientation.Close()
	if collision == nil || orientation == nil {
		return nil, fmt.Errorf("swiftui: chart axis label defaults: %w", chartTrainingAxisError(c))
	}
	var label *chartstrainingaxis.AxisValueLabelNever
	var err error
	if x {
		format, err := trainingAxisHourMinute(c)
		if err != nil {
			return nil, err
		}
		defer format.Close()
		center := false
		label, err = native.NewFormat(viewcore.SwiftValue{Value: format}, &center, nil, nil, collision, nil, orientation, nil, nil)
		if err != nil {
			return nil, err
		}
	} else {
		label, err = native.NewCenteredAnchorMultiLabelAlignmentCollisionResolutionOffsetsMarksOrientationHorizontalSpacingVerticalSpacing(
			nil, nil, nil, collision, nil, orientation, nil, nil)
	}
	if err != nil {
		return nil, err
	}
	if label == nil {
		return nil, fmt.Errorf("swiftui: chart axis label: %w", chartTrainingAxisError(c))
	}
	return label.SwiftValue(), nil
}

func trainingAxisHourMinute(axis *chartstrainingaxis.Library) (*swiftgo.Value, error) {
	c := chartstimeformat.Default()
	if err := c.Err(); err != nil {
		return nil, err
	}
	base := c.DateFormatStyle().DateTime()
	ampm := c.DateFormatStyleSymbolHourAMPMStyle().Omitted()
	minute := c.DateFormatStyleSymbolMinute().TwoDigits()
	defer base.Close()
	defer ampm.Close()
	defer minute.Close()
	if base == nil || ampm == nil || minute == nil {
		return nil, fmt.Errorf("swiftui: chart axis format defaults: %w", chartTimeFormatError(c))
	}
	hour, err := c.DateFormatStyleSymbolHour().TwoDigits(ampm)
	if err != nil {
		return nil, err
	}
	defer hour.Close()
	withHour := base.Hour(hour)
	defer withHour.Close()
	if withHour == nil {
		return nil, fmt.Errorf("swiftui: chart axis hour: %w", chartTimeFormatError(c))
	}
	withMinute := withHour.Minute(minute)
	defer withMinute.Close()
	if withMinute == nil {
		return nil, fmt.Errorf("swiftui: chart axis minute: %w", chartTimeFormatError(c))
	}
	return viewcore.CopySwiftValue(axis.SwiftLibrary(), withMinute.SwiftValue())
}

func chartTimeFormatError(c *chartstimeformat.Library) error {
	if err := c.Err(); err != nil {
		return err
	}
	return swiftgo.ErrClosed
}

func trainingAxisStride(c *chartsaxis.Library, step int, round bool) (*chartsaxis.AxisMarkValues, error) {
	lib := c.SwiftLibrary()
	typ, err := lib.TypeByMangledName("Sd")
	if err != nil {
		return nil, err
	}
	box, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*float64)(dst) = float64(step)
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer box.Close()
	return c.AxisMarkValues().StrideByRoundLowerBound(viewcore.SwiftValue{Value: box}, &round, &round)
}
