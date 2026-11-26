//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestPointChart(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.VStack(ui.Text("Measurements"), charts.PointChart("Latency milliseconds", 3, "Count", 7).View().FrameSize(240, 140))
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width < 240 || size.Height <= 140 {
			return fmt.Errorf("chart stack fitting size = %v, want at least 240 width and room for title", size)
		}
		return nil
	})
}

func TestPointChartRejectsNonFinite(t *testing.T) {
	runOnMain(t, func() error {
		host, err := ui.NewHost(func() ui.Viewable { return charts.PointChart("x", math.NaN(), "y", 7).View() })
		if err == nil {
			_ = host.Close()
			return fmt.Errorf("PointChart accepted NaN")
		}
		return nil
	})
}
