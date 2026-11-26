//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftgo"
	"time"

	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartHorizontalDateScroll sets a native horizontally scrollable date chart's
// initial position and visible interval. The interval must be positive.
func HorizontalDateScroll(start time.Time, interval time.Duration) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
			scrollable, err := c.ChartScrollableAxes(viewcore.SwiftValue{Value: base}, chartstraining.AxisSetHorizontal)
			if err != nil {
				return nil, fmt.Errorf("swiftui: enable horizontal date scroll: %w", err)
			}
			defer scrollable.Close()
			date, err := chartDate(start.UnixMilli())
			if err != nil {
				return nil, err
			}
			defer date.Close()
			initial, err := viewcore.CopySwiftValue(lib, date.SwiftValue())
			if err != nil {
				return nil, err
			}
			defer initial.Close()
			positioned, err := c.ChartScrollPosition(scrollable, viewcore.SwiftValue{Value: initial})
			if err != nil {
				return nil, fmt.Errorf("swiftui: set initial chart date: %w", err)
			}
			defer positioned.Close()
			seconds, err := viewcore.MaterializeComparable(s, interval.Seconds())
			if err != nil {
				return nil, err
			}
			length, err := viewcore.CopySwiftValue(lib, seconds.Value)
			if err != nil {
				return nil, err
			}
			defer length.Close()
			out, err := c.ChartXVisibleDomain(positioned, viewcore.SwiftValue{Value: length})
			if err != nil {
				return nil, fmt.Errorf("swiftui: set visible chart date interval: %w", err)
			}
			defer out.Close()
			return copySectorView(s, out.SwiftValue())
		})
	}
}

// ChartXScalePadding applies a numeric X domain with native plot padding.
func XScalePadding(domain NumericDomain, lower, upper float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartScalePadding(v, true, domain.materialize, lower, upper, nil)
	}
}

// ChartYScalePadding applies a numeric Y domain with native plot padding.
func YScalePadding(domain NumericDomain, lower, upper float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartScalePadding(v, false, domain.materialize, lower, upper, nil)
	}
}

// ChartYIntegerScalePadding applies an integral Y domain with native plot padding.
func YIntegerScalePadding(minimum, maximum int, lower, upper float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartScalePadding(v, false, func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
			if minimum > maximum {
				return nil, 0, fmt.Errorf("swiftui: reversed integer chart domain [%d, %d]", minimum, maximum)
			}
			return materializeChartScaleDomain(lib, "SNySiG", minimum, maximum)
		}, lower, upper, nil)
	}
}

func chartScalePadding(v swiftui.View, x bool, domain chartScaleDomainFunc, lower, upper float64, scale func(*chartstraining.Library) (*chartstraining.ScaleType, error)) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
		apply := c.ChartYScale[viewcore.SwiftValue, viewcore.SwiftValue, *chartstraining.PlotDimensionScaleRange]
		if x {
			apply = c.ChartXScaleDomainRange[viewcore.SwiftValue, viewcore.SwiftValue, *chartstraining.PlotDimensionScaleRange]
		}
		var scaleType *chartstraining.ScaleType
		if scale != nil {
			scaleType, err = scale(c)
			if err != nil {
				return nil, err
			}
			defer scaleType.Close()
		}
		out, err := apply(viewcore.SwiftValue{Value: base}, viewcore.SwiftValue{Value: values}, span, scaleType)
		if err != nil {
			return nil, fmt.Errorf("swiftui: set padded chart scale: %w", err)
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	})
}
