//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestGroupedCategoryIntervalChartColors(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		series := []ui.CategoryIntervalSeries{
			{Name: "baseline", Whiskers: []ui.CategoryWhisker{{Category: "shared", Start: -2, End: 5, Point: 1}}},
			{Name: "fast benchmark with Unicode 🐢", Ranges: []ui.CategoryRange{{Category: "shared", Start: -1.5, End: 3.5}}},
		}
		colors := []ui.ChartSeriesColor{
			{Name: series[1].Name, Color: ui.ColorOrange},
			{Name: series[0].Name, Color: ui.ColorTeal},
		}
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		styled := ui.GroupedCategoryIntervalChartWithColors("Time", "Benchmark", "Input", series, colors)
		first, err := render("original", styled)
		if err != nil {
			return err
		}
		colors[0].Color, colors[1].Color = colors[1].Color, colors[0].Color
		changed, err := render("swapped", ui.GroupedCategoryIntervalChartWithColors("Time", "Benchmark", "Input", series, colors))
		if err != nil {
			return err
		}
		if bytes.Equal(first, changed) {
			return fmt.Errorf("swapping the palette left the rendered chart identical")
		}
		colors[0].Name = "different"
		copied, err := render("copied", styled)
		if err != nil {
			return err
		}
		if !bytes.Equal(first, copied) {
			return fmt.Errorf("mutating the caller palette changed the captured chart")
		}
		defaultStyled, err := render("no-palette", ui.GroupedCategoryIntervalChartWithColors("Time", "Benchmark", "Input", series, nil))
		if err != nil {
			return err
		}
		plain, err := render("plain", ui.GroupedCategoryIntervalChart("Time", "Benchmark", "Input", series))
		if err != nil {
			return err
		}
		if !bytes.Equal(defaultStyled, plain) {
			return fmt.Errorf("omitting a palette changed the default chart")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after chart render = %d, want %d", got, before)
		}
		return nil
	})
}
