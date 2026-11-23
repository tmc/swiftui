//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChartXNumericAxis(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		root := ui.GroupedCategoryIntervalChart("Delta", "Benchmark", "Input", []ui.CategoryIntervalSeries{
			{Name: "sample", Ranges: []ui.CategoryRange{
				{Category: "one", Start: 0, End: 1600},
				{Category: "two", Start: -1600, End: 0},
			}},
		}).ChartXScale(&ui.Chart3DNumericDomain{Lower: -2000, Upper: 2000}, ui.Chart3DScaleAutomatic)
		var zero, positive, negative bool
		custom := root.ChartXNumericAxis(func(n float64) string {
			zero = zero || n == 0
			positive = positive || n > 0
			negative = negative || n < 0
			return fmt.Sprintf("[%.1fK]", n/1000)
		})
		render := func(name string, view ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, view, 400, 260, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		old, err := render("default", root)
		if err != nil {
			return err
		}
		first, err := render("custom", custom)
		if err != nil {
			return err
		}
		if !zero || !positive || !negative {
			return fmt.Errorf("numeric formatter calls: zero=%t positive=%t negative=%t", zero, positive, negative)
		}
		if changed, err := chartPixelsDiffer(old, first); err != nil || !changed {
			return fmt.Errorf("custom tick pixel comparison changed=%t error=%v", changed, err)
		}
		next, err := render("repeat", custom)
		if err != nil {
			return err
		}
		if changed, err := chartPixelsDiffer(first, next); err != nil || changed {
			return fmt.Errorf("repeat tick pixel comparison changed=%t error=%v", changed, err)
		}
		return nil
	})
}
