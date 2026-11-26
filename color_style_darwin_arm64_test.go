//go:build darwin && arm64

package swiftui_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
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

func TestColorAndRGBAHelpers(t *testing.T) {
	dir := t.TempDir()
	hexPath := filepath.Join(dir, "hex.png")
	rgbaPath := filepath.Join(dir, "rgba.png")
	opacityPath := filepath.Join(dir, "opacity.png")

	runOnMain(t, func() error {
		if err := ui.RenderPNG(hexPath, ui.ColorHex(0x00CC44).View().FrameSize(20, 20), 20, 20, 1); err != nil {
			return err
		}
		rgba := ui.RGBA{Red: 0.1, Green: 0.2, Blue: 0.9, Alpha: 1}
		if err := ui.RenderPNG(rgbaPath, rgba.View().FrameSize(20, 20), 20, 20, 1); err != nil {
			return err
		}
		if err := ui.RenderPNG(opacityPath, ui.ColorBlue.Opacity(0.25).View().FrameSize(20, 20), 20, 20, 1); err != nil {
			return err
		}
		return nil
	})

	readCenter := func(path string) (r, g, b, a uint32) {
		t.Helper()
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		return img.At(10, 10).RGBA()
	}

	r, g, b, a := readCenter(hexPath)
	if a == 0 || g <= r || g <= b {
		t.Fatalf("ColorHex(0x00CC44) center = (%d,%d,%d,%d), want green", r, g, b, a)
	}
	r, g, b, a = readCenter(rgbaPath)
	if a == 0 || b <= r || b <= g {
		t.Fatalf("RGBA.View() center = (%d,%d,%d,%d), want blue", r, g, b, a)
	}
	_, _, _, opA := readCenter(opacityPath)
	if opA == 0 || opA >= 0xC000 {
		t.Fatalf("ColorBlue.Opacity(0.25) center alpha = %d, want translucent", opA)
	}
}
