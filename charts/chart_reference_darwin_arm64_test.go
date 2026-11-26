//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeChartReferenceLineDashes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rule.png")
	runOnMain(t, func() error {
		ref := charts.ChartVerticalReference{
			Label: "Baseline", Color: ui.ColorRGB(1, 0, 0), LineWidth: 3,
			Dash: []float64{3, 3}, AccessibilityHidden: true,
		}
		root := charts.GroupedCategoryIntervalChartWithOptions("Delta", "Benchmark", "Input", []charts.CategoryIntervalSeries{
			{Name: "sample", Ranges: []charts.CategoryRange{{Category: "one", Start: 0, End: 1}, {Category: "two", Start: -1, End: 0}}},
		}, charts.ChartSeriesStyle{}, charts.ChartIntervalOptions{Reference: &ref}).View().
			Apply(charts.YDomain([]string{"one", "two"})).
			Apply(charts.XScale(&charts.NumericDomain{Lower: -2, Upper: 2}, charts.ScaleAutomatic))
		// The returned view must own the original dash pattern.
		ref.Dash[0] = 300
		ref.X = 100
		if err := ui.RenderPNG(path, root, 360, 240, 1); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			return err
		}
		b := img.Bounds()
		most := 0
		transitions := 0
		bestX := 0
		for x := b.Min.X; x < b.Max.X; x++ {
			count, changes := 0, 0
			var wasRed bool
			for y := b.Min.Y; y < b.Max.Y; y++ {
				r, g, b, a := img.At(x, y).RGBA()
				red := a > 30000 && r > 30000 && g*2 < r && b*2 < r
				if red {
					count++
				}
				if red != wasRed {
					changes++
					wasRed = red
				}
			}
			if count > most {
				most, transitions, bestX = count, changes, x
			}
		}
		if most < 45 || transitions < 20 || bestX < 140 || bestX > 230 {
			return fmt.Errorf("zero rule at x=%d, red pixels=%d, dash transitions=%d", bestX, most, transitions)
		}
		return nil
	})
}
