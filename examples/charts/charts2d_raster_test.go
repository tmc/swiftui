//go:build darwin && arm64

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestCharts2DRaster(t *testing.T) {
	dir := os.Getenv("CHARTS_2D_RASTER_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	cards := []struct {
		name string
		card func() showcaseCard
	}{
		{"backlog", backlogCard},
		{"distribution", latencyDistributionCard},
		{"envelope", latencyEnvelopeCard},
		{"evaluation", evaluationCard},
		{"matrix", matrixCard},
		{"regional", regionalErrorsCard},
		{"throughput", trainingThroughputCard},
		{"training", trainingLossCard},
	}
	for _, tc := range cards {
		t.Run(tc.name, func(t *testing.T) {
			card := tc.card()
			path := filepath.Join(dir, tc.name+".png")
			err := onChartsTestMain(func() error {
				return ui.RenderPNG(path, card.chart, card.width, card.height, 1)
			})
			if err != nil {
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
			b := img.Bounds()
			if b.Dx() != int(card.width) || b.Dy() != int(card.height) {
				t.Fatalf("raster size %dx%d, want %gx%g", b.Dx(), b.Dy(), card.width, card.height)
			}
			if tc.name == "training" {
				var blue, orange int
				for y := b.Min.Y; y < b.Max.Y; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						r, g, bl, a := img.At(x, y).RGBA()
						if a < 30000 {
							continue
						}
						switch {
						case bl > 45000 && bl > 2*r:
							blue++
						case r > 45000 && g > 25000 && bl*2 < g:
							orange++
						}
					}
				}
				if blue < 100 || orange < 80 {
					t.Fatalf("training loss chart missing rendered curves: blue=%d orange=%d", blue, orange)
				}
			}
		})
	}
}
