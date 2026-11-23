//go:build darwin && arm64

package pure

import (
	"fmt"

	"github.com/tmc/swiftgo"
	"time"

	"github.com/tmc/swiftui/pure/internal/chartstraining"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// ChartHorizontalDateScroll sets a native horizontally scrollable date chart's
// initial position and visible interval. The interval must be positive.
func (v View) ChartHorizontalDateScroll(start time.Time, interval time.Duration) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		if interval <= 0 {
			return nil, fmt.Errorf("ui: chart visible interval must be positive")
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
			return nil, fmt.Errorf("ui: enable horizontal date scroll: %w", err)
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
			return nil, fmt.Errorf("ui: set initial chart date: %w", err)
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
			return nil, fmt.Errorf("ui: set visible chart date interval: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}

// ChartYScalePadding applies a numeric Y domain with native plot padding.
func (v View) ChartYScalePadding(domain Chart3DNumericDomain, lower, upper float64) View {
	return v.chartYScalePadding(domain.materialize, lower, upper)
}

// ChartYIntegerScalePadding applies an integral Y domain with native plot padding.
func (v View) ChartYIntegerScalePadding(minimum, maximum int, lower, upper float64) View {
	return v.chartYScalePadding(func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
		if minimum > maximum {
			return nil, 0, fmt.Errorf("ui: reversed integer chart domain [%d, %d]", minimum, maximum)
		}
		return materializeChart3DScaleDomain(lib, "SNySiG", minimum, maximum)
	}, lower, upper)
}

func (v View) chartYScalePadding(domain chart3DDomain, lower, upper float64) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		if !finiteChartCoordinate(lower) || !finiteChartCoordinate(upper) {
			return nil, fmt.Errorf("ui: chart Y padding must be finite")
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
		out, err := c.ChartYScale(swiftValue{base}, swiftValue{values}, span, nil)
		if err != nil {
			return nil, fmt.Errorf("ui: set padded chart Y scale: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}
