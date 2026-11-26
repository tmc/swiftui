//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsaxis"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartstraining"
)

// ChartXIntegerScalePadding applies a linear integer domain and plot padding.
func XIntegerScalePadding(minimum, maximum int, lower, upper float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartScalePadding(v, true, func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
			if minimum > maximum {
				return nil, 0, fmt.Errorf("swiftui: reversed integer chart domain [%d, %d]", minimum, maximum)
			}
			return materializeChartScaleDomain(lib, "SNySiG", minimum, maximum)
		}, lower, upper, func(c *chartstraining.Library) (*chartstraining.ScaleType, error) {
			value := c.ScaleType().Linear()
			if value == nil {
				return nil, fmt.Errorf("swiftui: chart linear scale: %w", errors.Join(c.Err(), swiftgo.ErrClosed))
			}
			return value, nil
		})
	}
}

// ChartYPowerScalePadding applies a positive power and plot padding to a
// nonnegative numeric domain.
func YPowerScalePadding(domain NumericDomain, exponent, lower, upper float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartScalePadding(v, false, domain.materialize, lower, upper, func(c *chartstraining.Library) (*chartstraining.ScaleType, error) {
			if !finiteChartCoordinate(exponent) || exponent <= 0 || domain.Lower < 0 {
				return nil, fmt.Errorf("swiftui: chart power scale requires positive finite exponent and nonnegative domain")
			}
			d := chartsdomain.Default()
			if err := d.Err(); err != nil {
				return nil, err
			}
			value, err := d.ScaleType().Power(exponent)
			if err != nil {
				return nil, fmt.Errorf("swiftui: chart power scale: %w", err)
			}
			defer value.Close()
			copied, err := viewcore.CopySwiftValue(c.SwiftLibrary(), value.SwiftValue())
			if err != nil {
				return nil, err
			}
			scale, err := c.ScaleType().AdoptSwiftValue(copied)
			if err != nil {
				_ = copied.Close()
			}
			return scale, err
		})
	}
}

// ChartXAutomaticTickLabels uses native automatic X ticks with label length.
func XAutomaticTickLabels(count int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartStyledAxis(v, chartExplicitX, func(_ *viewcore.Scope, c *chartsaxis.Library, preset *chartsaxis.AxisMarkPreset, position *chartsaxis.AxisMarkPosition, builder chartAxisBuilder) (*chartAxisMarks, error) {
			if count <= 0 {
				return nil, fmt.Errorf("swiftui: chart axis count must be positive")
			}
			round := false
			values, err := c.AxisMarkValues().AutomaticDesiredCount(&count, &round, &round)
			if err != nil {
				return nil, err
			}
			defer values.Close()
			return c.AxisMarks().NewPresetPositionValuesContent(preset, position, values, builder)
		})
	}
}

// ChartYMinimumStrideGrid uses native automatic Y axes with a minimum stride,
// dashed grid lines, and ticks extending past the longest label.
func YMinimumStrideGrid(count int, stride float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartStyledAxis(v, chartAutomaticGrid, func(s *viewcore.Scope, c *chartsaxis.Library, preset *chartsaxis.AxisMarkPreset, position *chartsaxis.AxisMarkPosition, builder chartAxisBuilder) (*chartAxisMarks, error) {
			if count <= 0 || stride <= 0 || !finiteChartCoordinate(stride) {
				return nil, fmt.Errorf("swiftui: chart axis needs positive count and finite stride")
			}
			value, err := viewcore.MaterializeComparable(s, stride)
			if err != nil {
				return nil, err
			}
			minimum, err := viewcore.CopySwiftValue(c.SwiftLibrary(), value.Value)
			if err != nil {
				return nil, err
			}
			defer minimum.Close()
			round := false
			values, err := c.AxisMarkValues().AutomaticMinimumStride(viewcore.SwiftValue{Value: minimum}, &count, &round, &round)
			if err != nil {
				return nil, err
			}
			defer values.Close()
			return c.AxisMarks().NewPresetPositionValuesContent(preset, position, values, builder)
		})
	}
}
