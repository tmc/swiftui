//go:build darwin && arm64

package pure_test

import (
	"errors"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestRenderPNG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SwiftUI 🦊.png")
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
		if app == 0 {
			return fmt.Errorf("get shared AppKit application")
		}
		countWindows := func() int {
			return objc.Send[int](app.Send(objc.RegisterName("windows")), objc.RegisterName("count"))
		}
		windows := countWindows()
		for _, tc := range []struct {
			scale float64
			w, h  int
		}{{0, 72, 52}, {1.25, 90, 65}, {2, 144, 104}} {
			if err := ui.RenderPNG(path, ui.Text("A line that wraps across the frame"), 72, 52, tc.scale); err != nil {
				return err
			}
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			img, err := png.Decode(file)
			if err := errors.Join(err, file.Close()); err != nil {
				return err
			}
			if b := img.Bounds(); b.Dx() != tc.w || b.Dy() != tc.h {
				return fmt.Errorf("scale %g yielded %v, want %dx%d", tc.scale, b, tc.w, tc.h)
			}
			if _, _, _, a := img.At(tc.w-1, tc.h-1).RGBA(); a != 0 {
				return fmt.Errorf("scale %g: bottom-right alpha = %d, want 0", tc.scale, a)
			}
			painted := 0
			for y := range tc.h {
				for x := range tc.w {
					if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
						painted++
					}
				}
			}
			if painted == 0 {
				return fmt.Errorf("scale %g: expected text, got a transparent image", tc.scale)
			}
		}
		malformed := filepath.Join(dir, "bad-\xff\xe2\x82.png") + "\x00ignored"
		if err := ui.RenderPNG(malformed, ui.View{}, 2, 2, 1); err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(dir, "bad-��.png")); err != nil {
			return fmt.Errorf("read repaired PNG path: %w", err)
		}
		if got := countWindows(); got != windows {
			return fmt.Errorf("RenderPNG changed window count from %d to %d", windows, got)
		}
		if err := ui.RenderPNG(filepath.Join(path, "unwritable.png"), ui.Text("test"), 72, 52, 1); err == nil || !strings.Contains(err.Error(), "write png") {
			return fmt.Errorf("unwritable path: %v, want write png error", err)
		}
		return nil
	})
}

func TestRenderPNGValidation(t *testing.T) {
	for _, tc := range []struct {
		path    string
		root    ui.Viewable
		w, h, s float64
		want    string
	}{
		{"image.png", nil, 1, 1, 1, "nil root view"},
		{"", ui.View{}, 1, 1, 1, "empty path"},
		{"image.png", ui.View{}, 1, 0, 1, "width and height"},
		{"image.png", ui.View{}, math.NaN(), 1, 1, "width and height"},
		{"image.png", ui.View{}, 1, 1, math.Inf(1), "scale"},
	} {
		if err := ui.RenderPNG(tc.path, tc.root, tc.w, tc.h, tc.s); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("RenderPNG(%q, %g, %g, %g) = %v, want %q", tc.path, tc.w, tc.h, tc.s, err, tc.want)
		}
	}
}
