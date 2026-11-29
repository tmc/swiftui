//go:build darwin && arm64

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestGalleryCardsMetadata(t *testing.T) {
	entries := galleryEntries()
	if len(entries) != 4 {
		t.Fatalf("len(galleryEntries()) = %d, want 4", len(entries))
	}
	wantSlugs := []string{"weather", "stocks", "health", "storage"}
	for i, want := range wantSlugs {
		if entries[i].slug != want {
			t.Errorf("entry[%d].slug = %q, want %q", i, entries[i].slug, want)
		}
		if entries[i].card.title == "" || entries[i].card.summary == "" || entries[i].card.features == "" {
			t.Errorf("entry[%d] (%s) missing metadata", i, entries[i].slug)
		}
		if entries[i].card.width <= 0 || entries[i].card.height <= 0 {
			t.Errorf("entry[%d] (%s) invalid dimensions %gx%g", i, entries[i].slug, entries[i].card.width, entries[i].card.height)
		}
	}
}

func TestGalleryResolveLaunchFlags(t *testing.T) {
	tests := []struct {
		name string
		in   cliFlags
		want launchTarget
	}{
		{
			name: "-gallery opens Gallery tab",
			in:   cliFlags{gallery: true},
			want: launchTarget{mode: launchShell, initialTab: tabGallery},
		},
		{
			name: "-render-gallery renders all gallery charts to directory",
			in:   cliFlags{renderGallery: "/tmp/gallery"},
			want: launchTarget{mode: launchRenderGallery, renderPath: "/tmp/gallery"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveLaunch(tc.in); got != tc.want {
				t.Fatalf("resolveLaunch(%+v) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestGalleryRaster(t *testing.T) {
	dir := os.Getenv("CHARTS_GALLERY_RASTER_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	for _, entry := range galleryEntries() {
		t.Run(entry.slug, func(t *testing.T) {
			path := filepath.Join(dir, entry.slug+".png")
			if err := onChartsTestMain(func() error {
				return ui.RenderPNG(path, entry.card.chart, entry.card.width, entry.card.height, 1)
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
			b := img.Bounds()
			if b.Dx() != int(entry.card.width) || b.Dy() != int(entry.card.height) {
				t.Fatalf("gallery %s raster size %dx%d, want %gx%g", entry.slug, b.Dx(), b.Dy(), entry.card.width, entry.card.height)
			}
			nonEmpty := 0
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					r, g, bl, a := img.At(x, y).RGBA()
					if a > 30000 && (r > 2000 || g > 2000 || bl > 2000) {
						nonEmpty++
					}
				}
			}
			if nonEmpty < 500 {
				t.Fatalf("gallery %s raster appears empty: nonEmpty=%d", entry.slug, nonEmpty)
			}
		})
	}
}
