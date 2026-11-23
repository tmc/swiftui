//go:build darwin && arm64

package pure

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/chartsaxis"
	"github.com/tmc/swiftui/pure/internal/chartstimeformat"
	"github.com/tmc/swiftui/pure/internal/chartstrainingaxis"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// ChartXHourMinuteAxis uses native calendar minute ticks and Foundation
// hour-minute labels. Stride is expressed in calendar minutes.
func (v View) ChartXHourMinuteAxis(stride int) View {
	return v.chartTrainingAxis(true, stride)
}

// ChartYDashedGridAxis uses native automatic positions with dashed grid lines.
func (v View) ChartYDashedGridAxis(desiredCount int) View {
	return v.chartTrainingAxis(false, desiredCount)
}

func (v View) chartTrainingAxis(x bool, count int) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		if count <= 0 {
			return nil, fmt.Errorf("ui: chart axis count must be positive")
		}
		c := chartsaxis.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		values, err := trainingAxisValues(c, x, count)
		if err != nil {
			return nil, err
		}
		defer values.Close()
		preset := c.AxisMarkPreset().Automatic()
		position := c.AxisMarkPosition().Automatic()
		defer preset.Close()
		defer position.Close()
		if preset == nil || position == nil {
			return nil, fmt.Errorf("ui: chart axis defaults: %w", chartAxisError(c))
		}
		pack, err := trainingAxisMark(c, x)
		if err != nil {
			return nil, err
		}
		defer pack.Close()
		marks, err := c.AxisMarks().NewPresetPositionValuesContent(preset, position, values,
			chartsaxis.BorrowedValueBuilder[*chartsaxis.AxisValue, swiftValue]{Fallback: swiftValue{pack.SwiftValue()}})
		if err != nil {
			return nil, fmt.Errorf("ui: build chart axis: %w", err)
		}
		defer marks.Close()
		root, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		builder := chartsaxis.ValueBuilder[*chartsaxis.AxisMarks[swiftValue]]{Fallback: marks}
		apply := c.ChartYAxis[swiftValue, *chartsaxis.AxisMarks[swiftValue]]
		if x {
			apply = c.ChartXAxis[swiftValue, *chartsaxis.AxisMarks[swiftValue]]
		}
		out, err := apply(swiftValue{root}, builder)
		if err != nil {
			return nil, fmt.Errorf("ui: set styled chart axis: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}

func trainingAxisValues(c *chartsaxis.Library, x bool, count int) (*chartsaxis.AxisMarkValues, error) {
	round := false
	if !x {
		return c.AxisMarkValues().AutomaticDesiredCount(&count, &round, &round)
	}
	lib := c.SwiftLibrary()
	minute, err := Chart3DTimeUnitMinute.materialize(lib)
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

func trainingAxisMark(c *chartsaxis.Library, x bool) (*chartsaxis.SwiftOpaqueValue, error) {
	native := chartstrainingaxis.Default()
	if err := native.Err(); err != nil {
		return nil, err
	}
	tick, err := trainingAxisTick(native, x)
	if err != nil {
		return nil, err
	}
	defer tick.Close()
	rawTick, err := copyChartValue(c.SwiftLibrary(), tick.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer rawTick.Close()
	label, err := trainingAxisLabel(native, x)
	if err != nil {
		return nil, err
	}
	defer label.Close()
	rawLabel, err := copyChartValue(c.SwiftLibrary(), label)
	if err != nil {
		return nil, err
	}
	defer rawLabel.Close()
	if x {
		return c.BuildAxisMarkPair(swiftValue{rawTick}, swiftValue{rawLabel})
	}
	stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, []float64{3, 5}, 0)
	defer stroke.Close()
	center := false
	grid := c.AxisGridLine().NewCenteredStroke(&center, stroke)
	defer grid.Close()
	if stroke == nil || grid == nil {
		return nil, fmt.Errorf("ui: chart axis grid: %w", chartAxisError(c))
	}
	pair, err := c.BuildAxisMarkPair(grid, swiftValue{rawTick})
	if err != nil {
		return nil, err
	}
	defer pair.Close()
	return c.BuildAxisMarkPair(pair, swiftValue{rawLabel})
}

func trainingAxisTick(c *chartstrainingaxis.Library, x bool) (*chartstrainingaxis.AxisTick, error) {
	makeLength := c.AxisTickLength().LongestLabelExtendPastBy
	if x {
		makeLength = c.AxisTickLength().LabelExtendPastBy
	}
	length, err := makeLength(2)
	if err != nil {
		return nil, err
	}
	defer length.Close()
	stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, nil, 0)
	defer stroke.Close()
	if stroke == nil {
		return nil, fmt.Errorf("ui: chart axis tick stroke: %w", chartTrainingAxisError(c))
	}
	center := false
	tick := c.AxisTick().NewCenteredLengthStroke(&center, length, stroke)
	if tick == nil {
		return nil, fmt.Errorf("ui: chart axis tick: %w", chartTrainingAxisError(c))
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
		return nil, fmt.Errorf("ui: chart axis label defaults: %w", chartTrainingAxisError(c))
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
		label, err = native.NewFormat(swiftValue{format}, &center, nil, nil, collision, nil, orientation, nil, nil)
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
		return nil, fmt.Errorf("ui: chart axis label: %w", chartTrainingAxisError(c))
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
		return nil, fmt.Errorf("ui: chart axis format defaults: %w", chartTimeFormatError(c))
	}
	hour, err := c.DateFormatStyleSymbolHour().TwoDigits(ampm)
	if err != nil {
		return nil, err
	}
	defer hour.Close()
	withHour := base.Hour(hour)
	defer withHour.Close()
	if withHour == nil {
		return nil, fmt.Errorf("ui: chart axis hour: %w", chartTimeFormatError(c))
	}
	withMinute := withHour.Minute(minute)
	defer withMinute.Close()
	if withMinute == nil {
		return nil, fmt.Errorf("ui: chart axis minute: %w", chartTimeFormatError(c))
	}
	return copyChartValue(axis.SwiftLibrary(), withMinute.SwiftValue())
}

func chartTimeFormatError(c *chartstimeformat.Library) error {
	if err := c.Err(); err != nil {
		return err
	}
	return swiftgo.ErrClosed
}
