//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/chartsaxis"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// XNumericAxis returns a modifier that uses native automatic X positions and
// grid lines. It calls format for each numeric label and displays the result as
// Text with monospaced digits. Nonnumeric values display a blank label. The
// formatter runs during Swift Charts layout on the main thread.
func XNumericAxis(format func(float64) string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartNumericAxis(v, format, 0, false)
	}
}

// YFormattedGridStride returns a modifier that draws dashed grid lines and
// formatted labels at unrounded numeric strides. The formatter runs on the main
// thread.
func YFormattedGridStride(step int, format func(float64) string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartNumericAxis(v, format, step, true)
	}
}

func chartNumericAxis(v swiftui.View, format func(float64) string, step int, y bool) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if format == nil {
			return nil, fmt.Errorf("swiftui: numeric chart axis: nil formatter")
		}
		if y && step <= 0 {
			return nil, fmt.Errorf("swiftui: numeric chart axis stride must be positive")
		}
		c := chartsaxis.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts axis bindings: %w", err)
		}
		lib := c.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		double, err := rt.TypeByMangledName("Sd")
		if err != nil {
			return nil, err
		}
		integer, err := rt.TypeByMangledName("Si")
		if err != nil {
			return nil, err
		}
		root, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		preset := c.AxisMarkPreset().Automatic()
		position := c.AxisMarkPosition().Automatic()
		var values *chartsaxis.AxisMarkValues
		if y {
			values, err = trainingAxisStride(c, step, false)
			if err != nil {
				_ = preset.Close()
				_ = position.Close()
				return nil, err
			}
		} else {
			values = c.AxisMarkValues().Automatic()
		}
		defer preset.Close()
		defer position.Close()
		defer values.Close()
		if preset == nil || position == nil || values == nil {
			return nil, fmt.Errorf("swiftui: numeric chart axis defaults: %w", chartAxisError(c))
		}
		fallback, err := chartNumericAxisMark(c, "", y)
		if err != nil {
			return nil, err
		}
		defer fallback.Value.Close()
		marks, err := c.AxisMarks().NewPresetPositionValuesContent(preset, position, values,
			chartsaxis.BorrowedValueBuilder[*chartsaxis.AxisValue, viewcore.SwiftValue]{
				Fallback: fallback,
				BuildOwned: func(axis *chartsaxis.AxisValue) (viewcore.SwiftValue, error) {
					n, ok, err := chartNumericAxisValue(axis, double, integer)
					if err != nil {
						return viewcore.SwiftValue{}, err
					}
					if !ok {
						return chartNumericAxisMark(c, "", y)
					}
					return chartNumericAxisMark(c, format(n), y)
				},
			})
		if err != nil {
			return nil, fmt.Errorf("swiftui: build numeric chart axis: %w", err)
		}
		defer marks.Close()
		apply := c.ChartXAxis[viewcore.SwiftValue, *chartAxisMarks]
		if y {
			apply = c.ChartYAxis[viewcore.SwiftValue, *chartAxisMarks]
		}
		out, err := apply(viewcore.SwiftValue{Value: root}, chartsaxis.ValueBuilder[*chartAxisMarks]{Fallback: marks})
		if err != nil {
			return nil, fmt.Errorf("swiftui: set numeric chart axis: %w", err)
		}
		defer out.Close()
		value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
		if err != nil {
			return nil, err
		}
		s.Track(value)
		return viewcore.SwiftValue{Value: value}, nil
	})
}

func chartNumericAxisValue(axis *chartsaxis.AxisValue, double, integer swiftruntime.Type) (float64, bool, error) {
	v, err := axis.As(chartsaxis.SwiftMetatype[viewcore.SwiftValue]{Type: double})
	if err != nil {
		return 0, false, err
	}
	if v != nil {
		defer v.Close()
		var n float64
		err := v.Borrow(func(p unsafe.Pointer) error {
			n = *(*float64)(p)
			return nil
		})
		return n, err == nil, err
	}
	v, err = axis.As(chartsaxis.SwiftMetatype[viewcore.SwiftValue]{Type: integer})
	if err != nil || v == nil {
		return 0, false, err
	}
	defer v.Close()
	var n int64
	err = v.Borrow(func(p unsafe.Pointer) error {
		n = *(*int64)(p)
		return nil
	})
	return float64(n), err == nil, err
}

func chartNumericAxisMark(c *chartsaxis.Library, text string, dashed bool) (viewcore.SwiftValue, error) {
	raw := c.Text().NewVerbatim(text)
	if raw == nil {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: numeric chart axis text: %w", chartAxisError(c))
	}
	defer raw.Close()
	mono := raw.MonospacedDigit()
	if mono == nil {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: numeric chart axis monospaced text: %w", chartAxisError(c))
	}
	defer mono.Close()
	collision := c.AxisValueLabelCollisionResolution().Automatic()
	orientation := c.AxisValueLabelOrientation().Automatic()
	defer collision.Close()
	defer orientation.Close()
	var grid *chartsaxis.AxisGridLine
	if dashed {
		stroke := c.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(1, 0, 0, 10, []float64{3, 5}, 0)
		if stroke == nil {
			return viewcore.SwiftValue{}, chartAxisError(c)
		}
		defer stroke.Close()
		center := false
		grid = c.AxisGridLine().NewCenteredStroke(&center, stroke)
	} else {
		grid = c.AxisGridLine().New()
	}
	defer grid.Close()
	if collision == nil || orientation == nil || grid == nil {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: numeric chart axis mark defaults: %w", chartAxisError(c))
	}
	label, err := c.AxisValueLabel().NewCenteredAnchorMultiLabelAlignmentCollisionResolutionOffsetsMarksOrientationHorizontalSpacingVerticalSpacingContent(
		nil, nil, nil, collision, nil, orientation, nil, nil, chartsaxis.ValueBuilder[*chartsaxis.Text]{Fallback: mono})
	if err != nil {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: numeric chart axis label: %w", err)
	}
	defer label.Close()
	pair, err := c.BuildAxisMarkPair(grid, label)
	if err != nil {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: numeric chart grid and label: %w", err)
	}
	return viewcore.SwiftValue{Value: pair.SwiftValue()}, nil
}

func chartAxisError(c *chartsaxis.Library) error {
	if err := c.Err(); err != nil {
		return err
	}
	return swiftgo.ErrClosed
}
