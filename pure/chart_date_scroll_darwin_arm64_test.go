//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestNativeDateSeriesChartAndScroll(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		start := time.Date(2026, time.March, 16, 8, 0, 0, 0, time.UTC)
		areaTint := ui.ColorRGBA(0.11, 0.70, 0.84, 0.22)
		opacity := 0.85
		note := ui.Text("valid 0.81").Font(ui.FontCaption2)
		rows := []ui.DateChartMark{
			{Kind: ui.DateAreaMark, At: start, YLabel: "Train", Value: 2.28, Color: &areaTint, Interpolation: ui.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true, Opacity: &opacity, Blur: 0.45},
			{Kind: ui.DateAreaMark, At: start.Add(time.Hour), YLabel: "Train", Value: 0.71, Color: &areaTint, Interpolation: ui.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true, Opacity: &opacity, Blur: 0.45},
			{Kind: ui.DateLineMark, At: start, YLabel: "Loss", Value: 2.42, Series: "valid", Interpolation: ui.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3}},
			{Kind: ui.DateLineMark, At: start.Add(time.Hour), YLabel: "Loss", Value: 0.81, Series: "valid", Interpolation: ui.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3}},
			{Kind: ui.DatePointMark, At: start.Add(time.Hour), YLabel: "Loss", Value: 0.81, Series: "valid", DiamondSize: 72, Annotation: &note},
		}
		chart := ui.DateSeriesChart("Time", "Series", ui.Chart3DTimeUnitMinute, rows).
			ChartXDateScale(ui.Chart3DDateDomain{Lower: start, Upper: start.Add(time.Hour)}, ui.Chart3DScaleType{}).
			ChartYScalePadding(ui.Chart3DNumericDomain{Lower: 0.55, Upper: 2.55}, 8, 8).
			ChartXHourMinuteAxis(20).
			ChartYDashedGridAxis(5).
			ChartSeriesColors([]ui.ChartSeriesColor{{Name: "valid", Color: ui.ColorOrange}}).
			ChartTopLegend(8)
		path := filepath.Join(dir, "date.png")
		if err := ui.RenderPNG(path, chart.ChartHorizontalDateScroll(start.Add(10*time.Minute), 30*time.Minute), 550, 220, 1); err != nil {
			return err
		}
		if stat, err := os.Stat(path); err != nil || stat.Size() == 0 {
			return fmt.Errorf("date chart PNG %v: %v", stat, err)
		}
		if err := ui.RenderPNG(path, chart.ChartHorizontalDateScroll(start, 0), 550, 220, 1); err == nil || !strings.Contains(err.Error(), "interval must be positive") {
			return fmt.Errorf("invalid visible interval: %v", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("date chart left %d live contexts, want %d", got, before)
		}
		return nil
	})
}
