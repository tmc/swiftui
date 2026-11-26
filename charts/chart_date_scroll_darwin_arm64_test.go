//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeDateSeriesChartAndScroll(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		start := time.Date(2026, time.March, 16, 8, 0, 0, 0, time.UTC)
		areaTint := ui.ColorRGBA(0.11, 0.70, 0.84, 0.22)
		opacity := 0.85
		note := ui.Text("valid 0.81").Font(ui.FontCaption2)
		rows := []charts.DateChartMark{
			{Kind: charts.DateAreaMark, At: start, YLabel: "Train", Value: 2.28, Color: &areaTint, Interpolation: charts.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true, Opacity: &opacity, Blur: 0.45},
			{Kind: charts.DateAreaMark, At: start.Add(time.Hour), YLabel: "Train", Value: 0.71, Color: &areaTint, Interpolation: charts.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true, Opacity: &opacity, Blur: 0.45},
			{Kind: charts.DateLineMark, At: start, YLabel: "Loss", Value: 2.42, Series: "valid", Interpolation: charts.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3}},
			{Kind: charts.DateLineMark, At: start.Add(time.Hour), YLabel: "Loss", Value: 0.81, Series: "valid", Interpolation: charts.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3}},
			{Kind: charts.DatePointMark, At: start.Add(time.Hour), YLabel: "Loss", Value: 0.81, Series: "valid", DiamondSize: 72, Annotation: &note},
		}
		chart := charts.DateSeriesChart("Time", "Series", charts.TimeUnitMinute, rows).View().
			Apply(charts.XDateScale(charts.DateDomain{Lower: start, Upper: start.Add(time.Hour)}, charts.ScaleType{})).
			Apply(charts.YScalePadding(charts.NumericDomain{Lower: 0.55, Upper: 2.55}, 8, 8)).
			Apply(charts.XHourMinuteAxis(20)).
			Apply(charts.YDashedGridAxis(5)).
			Apply(charts.SeriesColors([]charts.ChartSeriesColor{{Name: "valid", Color: ui.ColorOrange}})).
			Apply(charts.TopLegend(8))
		path := filepath.Join(dir, "date.png")
		if err := ui.RenderPNG(path, chart.Apply(charts.HorizontalDateScroll(start.Add(10*time.Minute), 30*time.Minute)), 550, 220, 1); err != nil {
			return err
		}
		if stat, err := os.Stat(path); err != nil || stat.Size() == 0 {
			return fmt.Errorf("date chart PNG %v: %v", stat, err)
		}
		if err := ui.RenderPNG(path, chart.Apply(charts.HorizontalDateScroll(start, 0)), 550, 220, 1); err == nil || !strings.Contains(err.Error(), "interval must be positive") {
			return fmt.Errorf("invalid visible interval: %v", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("date chart left %d live contexts, want %d", got, before)
		}
		return nil
	})
}
