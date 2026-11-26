//go:build darwin && arm64

package charts3d_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestNativeChart3DAxisLabels(t *testing.T) {
	runOnMain(t, func() error {
		chart := charts3d.PointChart("x", 1.5, "y", 2, "z", 2.5).View().FrameSize(240, 180)
		variants := []struct {
			name string
			view ui.View
		}{
			{"x", chart.Apply(charts3d.XAxisLabel("Horizontal Δ", charts3d.AxisLabelPosition(charts3d.AnnotationBottom), charts3d.AxisLabelAlignment(ui.AlignTrailing), charts3d.AxisLabelSpacing(12)))},
			{"y", chart.Apply(charts3d.YAxisLabel("Vertical", charts3d.AxisLabelPosition(charts3d.AnnotationTop), charts3d.AxisLabelAlignment(ui.AlignLeading), charts3d.AxisLabelSpacing(10)))},
			{"z default", chart.Apply(charts3d.ZAxisLabel("Depth"))},
			{"z long", chart.Apply(charts3d.ZAxisLabel("Depth axis with Unicode π and a long title", charts3d.AxisLabelPosition(charts3d.AnnotationBottomTrailing), charts3d.AxisLabelAlignment(ui.AlignBottomTrailing), charts3d.AxisLabelSpacing(9)))},
		}
		for _, row := range variants {
			host, err := ui.NewHost(func() ui.Viewable { return row.view })
			if err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
			size, err := host.FittingSize()
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s fitting size: %w", row.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width != 240 || size.Height != 180 {
				return fmt.Errorf("%s fitting size = %v", row.name, size)
			}
			t.Logf("%s %.1fx%.1f", row.name, size.Width, size.Height)
		}
		return nil
	})
}
