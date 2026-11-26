//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeGroupedCategoryBarChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		rows := []charts.CategoryGroupBar[int]{
			{Category: "task", Series: "old", Value: 31},
			{Category: "task", Series: "new", Value: 24, Annotation: ui.Text("new")},
		}
		view := charts.GroupedCategoryBarChart("Task", "Count", "Model", rows, 5).View().
			Apply(charts.XCategories([]string{"task"})).
			Apply(charts.XCategoryLabels([]string{"task"})).
			Apply(charts.YGridStrideLabels(10)).
			Apply(charts.CategoricalSeriesColors([]charts.ChartSeriesColor{{Name: "old", Color: ui.ColorRed}, {Name: "new", Color: ui.ColorCyan}}))
		render := func(file string) ([]byte, error) {
			path := filepath.Join(dir, file+".png")
			if err := ui.RenderPNG(path, view, 540, 220, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		first, err := render("first")
		if err != nil {
			return err
		}
		rows[0].Value = 500
		rows[1].Annotation = ui.Text("discarded")
		second, err := render("second")
		if err != nil {
			return err
		}
		if len(first) == 0 || !bytes.Equal(first, second) {
			return fmt.Errorf("caller mutation changed grouped bars")
		}
		if n := swiftclosure.EscapingContextsLive(); n != before {
			return fmt.Errorf("grouped bars left %d callbacks, want %d", n, before)
		}
		return nil
	})
}
