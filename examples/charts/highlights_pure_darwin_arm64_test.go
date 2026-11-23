//go:build darwin && arm64 && !legacy

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestHighlightsCardOrder(t *testing.T) {
	cards := highlightsStockCards()
	want := []struct {
		title  string
		height float64
	}{
		{trainingLossTitle, tallChart},
		{trainingThroughputTitle, tallChart},
		{tokenShareTitle, shortChart},
		{regionalErrorsTitle, tallChart},
	}
	for i, card := range cards {
		if card.title != want[i].title || card.width != chartWidth || card.height != want[i].height {
			t.Errorf("card %d: %q %g×%g, want %q %d×%g", i, card.title, card.width, card.height, want[i].title, chartWidth, want[i].height)
		}
	}
}

func TestHighlightsTokenShareRaster(t *testing.T) {
	card := highlightsStockCards()[2]
	path := os.Getenv("TOKEN_SHARE_RASTER")
	if path == "" {
		path = filepath.Join(t.TempDir(), "token-share.png")
	}
	if err := onChartsTestMain(func() error {
		return ui.RenderPNG(path, card.chart, card.width, card.height, 1)
	}); err != nil {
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
	if info.Width != int(card.width) || info.Height != int(card.height) {
		t.Fatalf("token share raster is %dx%d, want %gx%g", info.Width, info.Height, card.width, card.height)
	}
}
