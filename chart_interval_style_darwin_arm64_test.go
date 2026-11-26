//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestNativeChartIntervalStylesAndAccessibility(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		series := []ui.CategoryIntervalSeries{
			{Name: "baseline", Whiskers: []ui.CategoryWhisker{{Category: "first", Start: 3, End: 6, Point: 5}}},
			{Name: "current", Ranges: []ui.CategoryRange{{Category: "second", Start: -5, End: 0}}},
		}
		opts := ui.ChartIntervalOptions{
			Accessibility: []ui.ChartIntervalAccessibility{
				{Series: 0, Target: ui.ChartAnnotationTargetWhiskerPoint, Label: "first baseline", Value: "5"},
				{Series: 1, Target: ui.ChartAnnotationTargetRange, Label: "second current delta", Value: "−5%"},
			},
			WhiskerColors:         []ui.ChartSeriesColor{{Name: "baseline", Color: ui.ColorRed}},
			AutomaticPositionAxis: true,
		}
		render := func(name string, opts ui.ChartIntervalOptions) ([]byte, error) {
			chart := ui.GroupedCategoryIntervalChartWithOptions("Value", "Benchmark", "Series", series, ui.ChartSeriesStyle{}, opts).
				ChartYDomain([]string{"first", "second"}).ChartYCategoryAxisLabels()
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
