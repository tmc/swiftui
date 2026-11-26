//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestGroupedCategoryIntervalChartAnnotations(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		series := []charts.CategoryIntervalSeries{
			{Name: "first", Whiskers: []charts.CategoryWhisker{{Category: "left", Start: 1.25, End: 9.75, Point: 9.75}}},
			{Name: "empty"},
			{Name: "second", Ranges: []charts.CategoryRange{{Category: "right", Start: -9.75, End: -6.8}}},
		}
		annotations := []charts.ChartIntervalAnnotation{
			{Series: 0, Index: 0, Target: charts.ChartAnnotationTargetWhiskerPoint, Text: "12.345 ns/turtle 🐢", OffsetX: 8, FitPlot: true},
			{Series: 2, Index: 0, Target: charts.ChartAnnotationTargetRange, Text: "−68.00%", Placement: charts.ChartAnnotationPlacementLeading, OffsetX: -8, FitPlot: true},
		}
		chart := func(values []charts.ChartIntervalAnnotation) ui.View {
			return charts.GroupedCategoryIntervalChartWithAnnotations("Mean", "Benchmark", "Input", series, charts.ChartSeriesStyle{}, values).View()
		}
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		captured := chart(annotations)
		fit, err := render("fit", captured)
		if err != nil {
			return err
		}
		for i := range annotations {
			annotations[i].FitPlot = false
		}
		overflow, err := render("overflow", chart(annotations))
		if err != nil {
			return err
		}
		if changed, err := chartPixelsDiffer(fit, overflow); err != nil || !changed {
			return fmt.Errorf("fit-to-plot pixel comparison changed=%t, error=%v", changed, err)
		}
		annotations[1].Series = 1
		if _, err := render("invalid", chart(annotations)); err == nil || !strings.Contains(err.Error(), "mark index 0 out of range") {
			return fmt.Errorf("annotation targeting empty series: %v", err)
		}
		copied, err := render("copied", captured)
		if err != nil {
			return err
		}
		if changed, err := chartPixelsDiffer(fit, copied); err != nil || changed {
			return fmt.Errorf("captured annotation pixel comparison changed=%t, error=%v", changed, err)
		}
		plain, err := render("plain", chart(nil))
		if err != nil {
			return err
		}
		original, err := render("original", charts.GroupedCategoryIntervalChart("Mean", "Benchmark", "Input", series).View())
		if err != nil {
			return err
		}
		if changed, err := chartPixelsDiffer(plain, original); err != nil || changed {
			return fmt.Errorf("omitted annotation pixel comparison changed=%t, error=%v", changed, err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after annotated render = %d, want %d", got, before)
		}
		return nil
	})
}
