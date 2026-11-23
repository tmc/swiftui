//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChart3DIntegerCoordinates(t *testing.T) {
	runOnMain(t, func() error {
		y := ui.Chart3DValue{Label: "Y", Value: 0.5}
		z := ui.Chart3DValue{Label: "Z", Value: 0.75}
		mark := ui.PointMark3D(ui.Chart3DIntegerValue("X", 17), y, z)
		chart := ui.Chart3D(mark)
		domain := ui.Chart3DIntegerDomain{Lower: 0, Upper: 2}
		for _, row := range []struct {
			name string
			view ui.View
		}{
			{"X", chart.ChartXIntegerScale(ui.Chart3DIntegerDomain{Lower: 13, Upper: 21}, ui.Chart3DScaleLinear)},
			{"Y", chart.ChartYIntegerScale(domain, ui.Chart3DScaleAutomatic)},
			{"Z", chart.ChartZIntegerScale(domain, ui.Chart3DScaleAutomatic)},
			{"mixed", ui.MixedChart3D([]ui.Chart3DMark{mark}, nil)},
		} {
			host, err := ui.NewHost(nil, func() ui.Viewable { return row.view.FrameSize(240, 180) })
			if err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
			size, err := host.FittingSize()
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s fitting: %w", row.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width != 240 || size.Height != 180 {
				return fmt.Errorf("%s fitting size = %v", row.name, size)
			}
			t.Logf("%s %.1fx%.1f", row.name, size.Width, size.Height)
		}
		for _, view := range []ui.View{
			chart.ChartXIntegerScale(ui.Chart3DIntegerDomain{Lower: 5, Upper: 1}, ui.Chart3DScaleAutomatic),
			ui.Chart3D(ui.PointMark3D(y, ui.Chart3DIntegerValue("Y", 2), z)),
		} {
			host, err := ui.NewHost(nil, func() ui.Viewable { return view })
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("accepted an unsupported integer coordinate or domain")
			}
		}
		return nil
	})
}
