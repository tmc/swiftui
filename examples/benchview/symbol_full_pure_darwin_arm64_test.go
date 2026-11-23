//go:build benchviewpure && chartsfullstock

package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestFullStockAbsoluteSymbolRaster(t *testing.T) {
	series := []ui.CategoryIntervalSeries{
		{Name: "base", Whiskers: []ui.CategoryWhisker{{Category: "One", Start: 9, End: 11, Point: 10}}},
		{Name: "run", Whiskers: []ui.CategoryWhisker{{Category: "One", Start: 11, End: 13, Point: 12}}},
	}
	colors := benchChartStyle([]string{"base", "run"}, 0)
	render := func(symbol *ui.View) []byte {
		t.Helper()
		path := filepath.Join(t.TempDir(), "symbol.png")
		view := ui.GroupedCategoryIntervalChartWithOptions("Value", "Benchmark", "Input", series, colors,
			ui.ChartIntervalOptions{PointArea: new(78.53981633974483), PointSymbol: symbol})
		if err := onBenchviewMain(func() error { return ui.RenderPNG(path, view, 400, 200, 1) }); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Fatal(err)
		}
		return data
	}
	withStroke := render(absolutePointSymbol())
	if bytes.Equal(withStroke, render(nil)) {
		t.Fatal("inset symbol did not affect native raster")
	}
}
