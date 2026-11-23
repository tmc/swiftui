//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"
	"time"

	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChart3DDateCoordinates(t *testing.T) {
	runOnMain(t, func() error {
		lower := time.UnixMilli(1_700_000_000_123)
		upper := time.UnixMilli(1_700_086_400_456)
		domain := ui.Chart3DDateDomain{Lower: lower, Upper: upper}
		y := ui.Chart3DValue{Label: "Y", Value: 0.5}
		z := ui.Chart3DValue{Label: "Z", Value: 0.75}
		fit := func(name string, view ui.View) error {
			host, err := ui.NewHost(nil, func() ui.Viewable { return view.FrameSize(240, 180) })
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			size, err := host.FittingSize()
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s fitting: %w", name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width != 240 || size.Height != 180 {
				return fmt.Errorf("%s fitting size = %v", name, size)
			}
			t.Logf("%s %.1fx%.1f", name, size.Width, size.Height)
			return nil
		}
		for _, row := range []struct {
			name string
			unit ui.Chart3DTimeUnit
		}{
			{"day", ui.Chart3DTimeUnitDay},
			{"weekOfYear", ui.Chart3DTimeUnitWeek},
			{"month", ui.Chart3DTimeUnitMonth},
			{"year", ui.Chart3DTimeUnitYear},
			{"hour", ui.Chart3DTimeUnitHour},
			{"minute", ui.Chart3DTimeUnitMinute},
		} {
			mark := ui.PointMark3D(ui.Chart3DDateValue("X", lower, row.unit), y, z)
			if err := fit(row.name, ui.Chart3D(mark).ChartXDateScale(domain, ui.Chart3DScaleDate)); err != nil {
				return err
			}
		}
		text := ui.Text("Date domains")
		if err := fit("Y domain", text.ChartYDateScale(domain, ui.Chart3DScaleDate)); err != nil {
			return err
		}
		if err := fit("Z domain", text.ChartZDateScale(domain, ui.Chart3DScaleDate)); err != nil {
			return err
		}
		mark := ui.PointMark3D(ui.Chart3DDateValue("X", lower, ui.Chart3DTimeUnitMinute), y, z)
		return fit("mixed", ui.MixedChart3D([]ui.Chart3DMark{mark}, nil).ChartXDateScale(domain, ui.Chart3DScaleDate))
	})
}
