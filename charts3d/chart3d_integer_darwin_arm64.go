//go:build darwin && arm64

package charts3d

import (
	"fmt"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

// XIntegerScale returns a modifier that applies an integer domain and scale to the x axis.
func XIntegerScale(domain IntegerDomain, scale ScaleType) swiftui.Modifier {
	return charts.XIntegerScale(domain, scale)
}

// YIntegerScale returns a modifier that applies an integer domain and scale to the y axis.
func YIntegerScale(domain IntegerDomain, scale ScaleType) swiftui.Modifier {
	return charts.YIntegerScale(domain, scale)
}

// ZIntegerScale returns a modifier that applies an integer domain and scale to the z axis.
func ZIntegerScale(domain IntegerDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChart3DScale(v, "Z", func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
			return materializeIntegerDomain(lib, domain)
		}, scale)
	}
}

func materializeIntegerDomain(lib *swiftgo.Library, d IntegerDomain) (*swiftgo.Value, uintptr, error) {
	if d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("charts3d: invalid chart domain [%d, %d]", d.Lower, d.Upper)
	}
	return materializeChart3DScaleDomain(lib, "SNySiG", d.Lower, d.Upper)
}
