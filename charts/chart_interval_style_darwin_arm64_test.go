//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeChartIntervalStylesAndAccessibility(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		series := []charts.CategoryIntervalSeries{
			{Name: "baseline", Whiskers: []charts.CategoryWhisker{{Category: "first", Start: 3, End: 6, Point: 5}}},
			{Name: "current", Ranges: []charts.CategoryRange{{Category: "second", Start: -5, End: 0}}},
		}
		opts := charts.ChartIntervalOptions{
			Accessibility: []charts.ChartIntervalAccessibility{
				{Series: 0, Target: charts.ChartAnnotationTargetWhiskerPoint, Label: "first baseline", Value: "5"},
				{Series: 1, Target: charts.ChartAnnotationTargetRange, Label: "second current delta", Value: "−5%"},
			},
			WhiskerColors:         []charts.ChartSeriesColor{{Name: "baseline", Color: ui.ColorRed}},
			AutomaticPositionAxis: true,
		}
		render := func(name string, opts charts.ChartIntervalOptions) ([]byte, error) {
			chart := charts.GroupedCategoryIntervalChartWithOptions("Value", "Benchmark", "Series", series, charts.ChartSeriesStyle{}, opts).View().
				Apply(charts.YDomain([]string{"first", "second"})).Apply(charts.YCategoryAxisLabels())
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, chart, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		square, err := render("square", opts)
		if err != nil {
			return err
		}
		opts.RangeCornerRadius = 5
		rounded, err := render("rounded", opts)
		if err != nil {
			return err
		}
		if changed, err := chartPixelsDiffer(square, rounded); err != nil || !changed {
			return fmt.Errorf("chart rounded corners changed=%t, error=%v", changed, err)
		}
		opts.Accessibility[1].Index = 1
		if _, err := render("invalid", opts); err == nil || !strings.Contains(err.Error(), "accessibility 1: mark index 1 out of range") {
			return fmt.Errorf("invalid mark accessibility: %v", err)
		}
		return nil
	})
}
