//go:build chartssectorpure && chartsfullstock

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestBenchstatStockRaster(t *testing.T) {
	for _, plot := range []struct {
		name   string
		view   func() ui.View
		height float64
	}{
		{"bars", benchstatStockBars, tallChart},
		{"uncertainty", benchstatStockUncertainty, tallChart},
		{"delta", benchstatStockDelta, shortChart},
	} {
		t.Run(plot.name, func(t *testing.T) {
			dir := os.Getenv("BENCHSTAT_RASTER_DIR")
			if dir == "" {
				dir = t.TempDir()
			}
			path := filepath.Join(dir, plot.name+".png")
			err := onChartsTestMain(func() error {
				return ui.RenderPNG(path, plot.view(), chartWidth, plot.height, 1)
			})
			if err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			info, err := png.DecodeConfig(file)
			if err != nil {
				t.Fatal(err)
			}
			if info.Width != chartWidth || info.Height != int(plot.height) {
				t.Fatalf("raster size %dx%d, want %dx%g", info.Width, info.Height, chartWidth, plot.height)
			}
		})
	}
}
