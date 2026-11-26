//go:build darwin && arm64

package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestFullStockAbsoluteSymbolRaster(t *testing.T) {
	series := []charts.CategoryIntervalSeries{
		{Name: "base", Whiskers: []charts.CategoryWhisker{
			{Category: "One", Start: 9, End: 11, Point: 10}, {Category: "Two", Start: 19, End: 21, Point: 20},
		}},
		{Name: "run", Whiskers: []charts.CategoryWhisker{
			{Category: "One", Start: 17, End: 19, Point: 18}, {Category: "Two", Start: 13, End: 15, Point: 14},
		}},
	}
	colors := benchChartStyle([]string{"base", "run"}, 0)
	render := func(symbol *ui.View) []byte {
		t.Helper()
		path := filepath.Join(t.TempDir(), "symbol.png")
		if dir := os.Getenv("BENCHVIEW_RASTER_DIR"); dir != "" {
			name := "plain.png"
			if symbol != nil {
				name = "inset.png"
			}
			path = filepath.Join(dir, name)
		}
		view := charts.GroupedCategoryIntervalChartWithOptions("Value", "Benchmark", "Input", series, colors,
			charts.ChartIntervalOptions{PointArea: new(78.53981633974483), PointSymbol: symbol, AutomaticPositionAxis: true}).View().
			Apply(charts.YDomain([]string{"One", "Two"})).
			Apply(charts.XScale(&charts.NumericDomain{Lower: 0, Upper: 24}, charts.ScaleAutomatic))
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
	if !bytes.Equal(withStroke, render(nil)) {
		t.Fatal("native symbol precedence diverged from the stock Swift fixture")
	}
	// Charts preserves the symbol scale's raster when both symbol(by:) and
	// symbol(content:) are present. Check the inset view separately too.
	path := filepath.Join(t.TempDir(), "stroke.png")
	if err := onBenchviewMain(func() error {
		return ui.RenderPNG(path, absolutePointSymbol().FrameSize(24, 24), 24, 24, 1)
	}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	center, _, _, _ := img.At(12, 12).RGBA()
	edge, _, _, _ := img.At(12, 0).RGBA()
	if center == edge {
		t.Fatal("standalone inset symbol did not affect its edge")
	}
}
