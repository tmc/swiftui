//go:build darwin && arm64

package charts3d_test

import (
	"fmt"
	"testing"
	"time"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestNativeChart3DDateCoordinates(t *testing.T) {
	runOnMain(t, func() error {
		lower := time.UnixMilli(1_700_000_000_123)
		upper := time.UnixMilli(1_700_086_400_456)
		domain := charts3d.DateDomain{Lower: lower, Upper: upper}
		y := charts3d.Value{Label: "Y", Value: 0.5}
		z := charts3d.Value{Label: "Z", Value: 0.75}
		fit := func(name string, view ui.View) error {
			host, err := ui.NewHost(func() ui.Viewable { return view.FrameSize(240, 180) })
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
			unit charts3d.TimeUnit
		}{
			{"day", charts3d.TimeUnitDay},
			{"weekOfYear", charts3d.TimeUnitWeek},
			{"month", charts3d.TimeUnitMonth},
			{"year", charts3d.TimeUnitYear},
			{"hour", charts3d.TimeUnitHour},
			{"minute", charts3d.TimeUnitMinute},
		} {
			mark := charts3d.PointMark(charts3d.DateValue("X", lower, row.unit), y, z)
			if err := fit(row.name, charts3d.New(mark).View().Apply(charts3d.XDateScale(domain, charts3d.ScaleDate))); err != nil {
				return err
			}
		}
		text := ui.Text("Date domains")
		if err := fit("Y domain", text.Apply(charts3d.YDateScale(domain, charts3d.ScaleDate))); err != nil {
			return err
		}
		if err := fit("Z domain", text.Apply(charts3d.ZDateScale(domain, charts3d.ScaleDate))); err != nil {
			return err
		}
		mark := charts3d.PointMark(charts3d.DateValue("X", lower, charts3d.TimeUnitMinute), y, z)
		return fit("mixed", charts3d.MixedChart([]charts3d.Mark{mark}, nil).View().Apply(charts3d.XDateScale(domain, charts3d.ScaleDate)))
	})
}
