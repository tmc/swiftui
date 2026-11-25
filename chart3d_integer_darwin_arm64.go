//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftgo"
)

// Chart3DIntegerDomain is a closed domain for a Swift Int scale.
type Chart3DIntegerDomain struct{ Lower, Upper int }

// ChartXIntegerScale applies an integer domain and scale to the x axis.
func (v View) ChartXIntegerScale(domain Chart3DIntegerDomain, scale Chart3DScaleType) View {
	return v.chart3DScale("X", domain.materialize, scale)
}

// ChartYIntegerScale applies an integer domain and scale to the y axis.
func (v View) ChartYIntegerScale(domain Chart3DIntegerDomain, scale Chart3DScaleType) View {
	return v.chart3DScale("Y", domain.materialize, scale)
}

// ChartZIntegerScale applies an integer domain and scale to the z axis.
func (v View) ChartZIntegerScale(domain Chart3DIntegerDomain, scale Chart3DScaleType) View {
	return v.chart3DScale("Z", domain.materialize, scale)
}

func (d Chart3DIntegerDomain) materialize(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
	if d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("swiftui: invalid chart domain [%d, %d]", d.Lower, d.Upper)
	}
	return materializeChart3DScaleDomain(lib, "SNySiG", d.Lower, d.Upper)
}
