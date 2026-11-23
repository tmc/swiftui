//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChart3DAxisLabels(t *testing.T) {
	runOnMain(t, func() error {
		chart := ui.PointChart3D("x", 1.5, "y", 2, "z", 2.5).FrameSize(240, 180)
		variants := []struct {
			name string
			view ui.View
		}{
			{"x", chart.ChartXAxisLabel("Horizontal Δ", ui.AxisLabelPosition(ui.AnnotationBottom), ui.AxisLabelAlignment(ui.AlignTrailing), ui.AxisLabelSpacing(12))},
			{"y", chart.ChartYAxisLabel("Vertical", ui.AxisLabelPosition(ui.AnnotationTop), ui.AxisLabelAlignment(ui.AlignLeading), ui.AxisLabelSpacing(10))},
			{"z default", chart.ChartZAxisLabel("Depth")},
			{"z long", chart.ChartZAxisLabel("Depth axis with Unicode π and a long title", ui.AxisLabelPosition(ui.AnnotationBottomTrailing), ui.AxisLabelAlignment(ui.AlignBottomTrailing), ui.AxisLabelSpacing(9))},
		}
		for _, row := range variants {
			host, err := ui.NewHost(nil, func() ui.Viewable { return row.view })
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
