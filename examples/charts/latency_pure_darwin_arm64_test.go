//go:build darwin && arm64 && !legacy

package main

import (
	"flag"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

var latencyRasterDir = flag.String("latency-raster-dir", "", "save the rendered Ops latency fixture to this directory")

func TestLatencyPercentileStockRaster(t *testing.T) {
	dir := t.TempDir()
	if *latencyRasterDir != "" {
		dir = *latencyRasterDir
	}
	path := filepath.Join(dir, "latency.png")
	card := latencyPercentileStockCard()
	if card.title != latencyPercentileTitle || card.width != chartWidth || card.height != tallChart {
		t.Fatalf("latency card = %q %.0fx%.0f", card.title, card.width, card.height)
	}
	start, rows := latencyPercentileData()
	err := onChartsTestMain(func() error {
		return ui.RenderPNG(path, latencyPercentileStockPlot(start, rows), card.width, card.height, 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() != int(card.width) || b.Dy() != int(card.height) {
		t.Fatalf("raster bounds = %v", b)
	}
	var amber, red, teal, blue int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a < 30000 {
				continue
			}
			switch {
			case r > 45000 && g > 24000 && b*2 < g:
				amber++
			case r > 40000 && r > 2*g && r > 2*b:
				red++
			case r*2 < g && g > 30000 && b > 25000 && g >= b:
				teal++
			case b > 40000 && b > 2*r && g > 20000:
				blue++
			}
		}
	}
	if amber < 30 || red < 30 || teal < 30 || blue < 30 {
		t.Fatalf("missing native chart colors: amber=%d red=%d teal=%d blue=%d", amber, red, teal, blue)
	}
}

// Keep the startup thread available for AppKit work dispatched by TestMain.
func init() { runtime.LockOSThread() }

var chartsMainWork = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case run := <-chartsMainWork:
			run()
		case status := <-done:
			os.Exit(status)
		}
	}
}

func onChartsTestMain(run func() error) error {
	done := make(chan error, 1)
	chartsMainWork <- func() { done <- run() }
	return <-done
}
