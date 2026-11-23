//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestCommonRoundedRectangle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rounded.png")
	runOnMain(t, func() error {
		last := 0
		for _, radius := range []float64{0, 8, 12} {
			if err := ui.RenderPNG(path, ui.RoundedRectangle(radius).ForegroundColor(ui.ColorRed), 36, 24, 1); err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			image, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			w, h := image.Bounds().Dx(), image.Bounds().Dy()
			if w != 36 || h != 24 {
				return fmt.Errorf("radius %.0f: image is %dx%d", radius, w, h)
			}
			red, green, blue, center := image.At(w/2, h/2).RGBA()
			_, _, _, corner := image.At(0, 0).RGBA()
			if center == 0 || red <= green || red <= blue || (corner == 0) != (radius > 0) {
				return fmt.Errorf("radius %.0f: unexpected center or corner pixel", radius)
			}
			transparent := 0
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if _, _, _, a := image.At(x, y).RGBA(); a == 0 {
						transparent++
					}
				}
			}
			if radius > 0 && transparent <= last {
				return fmt.Errorf("radius %.0f: increasing radius did not clear additional pixels", radius)
			}
			last = transparent
			t.Logf("rounded-%.0f %x", radius, sha256.Sum256(data))
		}
		return nil
	})
}
