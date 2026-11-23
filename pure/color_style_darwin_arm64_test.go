//go:build darwin && arm64

package pure_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestForegroundStyleColor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "style.png")
	runOnMain(t, func() error {
		view := ui.Text("SwiftUI").ForegroundStyle(ui.ColorRGB(.85, .15, .15))
		return ui.RenderPNG(path, view, 100, 30, 1)
	})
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
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a > 0 && r > g+4096 && r > b+4096 {
				return
			}
		}
	}
	t.Fatal("SwiftUI foreground style rendered no red text")
}
