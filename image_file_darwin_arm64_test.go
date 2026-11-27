//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestImageNamed(t *testing.T) {
	runOnMain(t, func() error {
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.ImageNamed("AppIcon").FrameSize(32, 32)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width != 32 || size.Height != 32 {
			return fmt.Errorf("ImageNamed fitting size = %+v, want 32x32", size)
		}
		return nil
	})
}

func TestImageFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 24, 16))
	for y := range 16 {
		for x := range 24 {
			img.Set(x, y, color.RGBA{R: 0x33, G: 0x88, B: 0xcc, A: 0xff})
		}
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	runOnMain(t, func() error {
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.ImageFromFile(path)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width != 24 || size.Height != 16 {
			return fmt.Errorf("ImageFromFile fitting size = %+v, want 24x16", size)
		}

		for _, bad := range []string{"", "bad\x00path.png", filepath.Join(dir, "missing.png")} {
			badHost, err := ui.NewHost(func() ui.Viewable {
				return ui.ImageFromFile(bad)
			})
			if err == nil {
				_ = badHost.Close()
				return fmt.Errorf("ImageFromFile(%q) unexpectedly succeeded", bad)
			}
		}
		return nil
	})
}
