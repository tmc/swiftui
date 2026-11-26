//go:build darwin && arm64

package charts3d_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestNativeChart3DIntegerCoordinates(t *testing.T) {
	runOnMain(t, func() error {
		y := charts3d.Value{Label: "Y", Value: 0.5}
		z := charts3d.Value{Label: "Z", Value: 0.75}
		mark := charts3d.PointMark(charts3d.IntegerValue("X", 17), y, z)
		chart := charts3d.New(mark).View()
		domain := charts3d.IntegerDomain{Lower: 0, Upper: 2}
		for _, row := range []struct {
			name string
			view ui.View
		}{
			{"X", chart.Apply(charts3d.XIntegerScale(charts3d.IntegerDomain{Lower: 13, Upper: 21}, charts3d.ScaleLinear))},
			{"Y", chart.Apply(charts3d.YIntegerScale(domain, charts3d.ScaleAutomatic))},
			{"Z", chart.Apply(charts3d.ZIntegerScale(domain, charts3d.ScaleAutomatic))},
			{"mixed", charts3d.MixedChart([]charts3d.Mark{mark}, nil).View()},
		} {
			host, err := ui.NewHost(func() ui.Viewable { return row.view.FrameSize(240, 180) })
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
			chart.Apply(charts3d.XIntegerScale(charts3d.IntegerDomain{Lower: 5, Upper: 1}, charts3d.ScaleAutomatic)),
			charts3d.New(charts3d.PointMark(y, charts3d.IntegerValue("Y", 2), z)).View(),
		} {
			host, err := ui.NewHost(func() ui.Viewable { return view })
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("accepted an unsupported integer coordinate or domain")
			}
		}
		return nil
	})
}
