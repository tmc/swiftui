package swiftui_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestNativeGradients(t *testing.T) {
	colors := []ui.Color{ui.ColorRed, ui.ColorBlue}
	for _, tc := range []struct {
		name                     string
		view                     ui.View
		redX, redY, blueX, blueY int
	}{
		{"linear", ui.LinearGradient(colors, ui.UnitPoint{Y: .5}, ui.UnitPoint{X: 1, Y: .5}), 5, 40, 74, 40},
		{"radial", ui.RadialGradient(colors, ui.UnitPoint{X: .5, Y: .5}, 0, 40), 40, 40, 4, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gradient.png")
			runOnMain(t, func() error { return ui.RenderPNG(path, tc.view, 80, 80, 1) })
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			r, _, b, a := img.At(tc.redX, tc.redY).RGBA()
			if r <= b || a != 0xffff {
				t.Errorf("red sample = (%d, %d, alpha %d)", r, b, a)
			}
			r, _, b, a = img.At(tc.blueX, tc.blueY).RGBA()
			if b <= r || a != 0xffff {
				t.Errorf("blue sample = (%d, %d, alpha %d)", r, b, a)
			}
		})
	}
}

func ExampleLinearGradient() {
	view := ui.LinearGradient([]ui.Color{ui.ColorRed, ui.ColorBlue}, ui.UnitPoint{}, ui.UnitPoint{X: 1})
	fmt.Println(view.IsEmpty())
	// Output: false
}

func ExampleRadialGradient() {
	view := ui.RadialGradient([]ui.Color{ui.ColorRed, ui.ColorBlue}, ui.UnitPoint{X: .5, Y: .5}, 0, 100)
	fmt.Println(view.IsEmpty())
	// Output: false
}
