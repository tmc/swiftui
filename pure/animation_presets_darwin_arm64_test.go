//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestNativeAnimationPresets(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		current, err := currentAnimation(lib.SwiftLibrary())
		if err != nil {
			return err
		}
		state := ui.NewState(0)
		host, err := ui.NewHost(lib, func() ui.Viewable {
			return ui.Textf("%d", state.Get()).MonospacedDigit()
		})
		if err != nil {
			return err
		}
		defer host.Close()
		for _, test := range []struct {
			name      string
			animation ui.Animation
		}{
			{"ease in-out", ui.EaseInOut()},
			{"ease in", ui.EaseIn()},
			{"ease out", ui.EaseOut()},
			{"spring", ui.SpringAnimation()},
			{"bouncy", ui.BouncyAnimation()},
		} {
			var active bool
			var readErr error
			if err := host.WithAnimation(test.animation, func() {
				active, readErr = current()
				state.Set(state.Get() + 1)
			}); err != nil {
				return fmt.Errorf("%s transaction: %w", test.name, err)
			}
			if !active || readErr != nil {
				return fmt.Errorf("%s transaction active=%t, err=%v", test.name, active, readErr)
			}
		}
		return nil
	})
}

func TestRoundedRectangleStroke(t *testing.T) {
	path := filepath.Join(t.TempDir(), "outline.png")
	runOnMain(t, func() error {
		view := ui.RoundedRectangleStroke(8, ui.ColorRed, 4).FrameSize(36, 24)
		if err := ui.RenderPNG(path, view, 36, 24, 1); err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		img, err := png.Decode(file)
		if err != nil {
			return err
		}
		_, _, _, interior := img.At(18, 12).RGBA()
		_, _, _, corner := img.At(0, 0).RGBA()
		r, g, b, edge := img.At(18, 1).RGBA()
		if interior != 0 || corner != 0 || edge < 0x8000 || r <= b || r <= g {
			return fmt.Errorf("rounded stroke: interior=%d corner=%d boundary=%d,%d,%d,%d", interior, corner, r, g, b, edge)
		}
		return nil
	})
}
