//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftgo"
	"time"

	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartHorizontalDateScroll sets a native horizontally scrollable date chart's
// initial position and visible interval. The interval must be positive.
func (v View) ChartHorizontalDateScroll(start time.Time, interval time.Duration) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if interval <= 0 {
			return nil, fmt.Errorf("swiftui: chart visible interval must be positive")
		}
		c := chartstraining.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		base, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		scrollable, err := c.ChartScrollableAxes(swiftValue{base}, chartstraining.AxisSetHorizontal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: enable horizontal date scroll: %w", err)
		}
		defer scrollable.Close()
		date, err := chartDate(start.UnixMilli())
		if err != nil {
			return nil, err
		}
		defer date.Close()
		initial, err := copyChartValue(lib, date.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer initial.Close()
		positioned, err := c.ChartScrollPosition(scrollable, swiftValue{initial})
		if err != nil {
			return nil, fmt.Errorf("swiftui: set initial chart date: %w", err)
		}
		defer positioned.Close()
		seconds, err := materializeComparable(s, interval.Seconds())
		if err != nil {
			return nil, err
		}
		length, err := copyChartValue(lib, seconds.Value)
		if err != nil {
			return nil, err
		}
		defer length.Close()
		out, err := c.ChartXVisibleDomain(positioned, swiftValue{length})
		if err != nil {
			return nil, fmt.Errorf("swiftui: set visible chart date interval: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}

// ChartXScalePadding applies a numeric X domain with native plot padding.
func (v View) ChartXScalePadding(domain Chart3DNumericDomain, lower, upper float64) View {
	return v.chartScalePadding(true, domain.materialize, lower, upper, nil)
}

// ChartYScalePadding applies a numeric Y domain with native plot padding.
func (v View) ChartYScalePadding(domain Chart3DNumericDomain, lower, upper float64) View {
	return v.chartScalePadding(false, domain.materialize, lower, upper, nil)
}

// ChartYIntegerScalePadding applies an integral Y domain with native plot padding.
func (v View) ChartYIntegerScalePadding(minimum, maximum int, lower, upper float64) View {
	return v.chartScalePadding(false, func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
		if minimum > maximum {
			return nil, 0, fmt.Errorf("swiftui: reversed integer chart domain [%d, %d]", minimum, maximum)
		}
		return materializeChart3DScaleDomain(lib, "SNySiG", minimum, maximum)
	}, lower, upper, nil)
}

func (v View) chartScalePadding(x bool, domain chart3DDomain, lower, upper float64, scale func(*chartstraining.Library) (*chartstraining.ScaleType, error)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if !finiteChartCoordinate(lower) || !finiteChartCoordinate(upper) {
			return nil, fmt.Errorf("swiftui: chart padding must be finite")
		}
		c := chartstraining.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		values, _, err := domain(lib)
		if err != nil {
			return nil, err
		}
		defer values.Close()
		span, err := c.PlotDimensionScaleRange().PlotDimensionStartPadding(lower, upper)
		if err != nil {
			return nil, err
		}
		defer span.Close()
		base, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		apply := c.ChartYScale[swiftValue, swiftValue, *chartstraining.PlotDimensionScaleRange]
		if x {
			apply = c.ChartXScaleDomainRange[swiftValue, swiftValue, *chartstraining.PlotDimensionScaleRange]
		}
		var scaleType *chartstraining.ScaleType
		if scale != nil {
			scaleType, err = scale(c)
			if err != nil {
				return nil, err
			}
			defer scaleType.Close()
		}
		out, err := apply(swiftValue{base}, swiftValue{values}, span, scaleType)
		if err != nil {
			return nil, fmt.Errorf("swiftui: set padded chart scale: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}
