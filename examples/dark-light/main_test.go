//go:build darwin && arm64

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tmc/swiftui"
)

func init() { runtime.LockOSThread() }

var (
	lightPath, darkPath string
	lightErr, darkErr   error
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "dark-light-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	lightPath = filepath.Join(dir, "light.png")
	darkPath = filepath.Join(dir, "dark.png")

	darkMode := swiftui.NewState(false)
	lightErr = swiftui.RenderPNG(lightPath, darkLightView(darkMode), darkLightWidth, darkLightHeight, 1)
	darkMode.Set(true)
	darkErr = swiftui.RenderPNG(darkPath, darkLightView(darkMode), darkLightWidth, darkLightHeight, 1)

	os.Exit(m.Run())
}

func TestDarkLightRenderPNG(t *testing.T) {
	want := image.Rect(0, 0, darkLightWidth, darkLightHeight)
	for _, tc := range []struct {
		name string
		path string
		err  error
	}{
		{"light", lightPath, lightErr},
		{"dark", darkPath, darkErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err != nil {
				t.Fatalf("render %s view: %v", tc.name, tc.err)
			}
			f, err := os.Open(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()

			img, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			if got := img.Bounds(); got != want {
				t.Fatalf("bounds = %v, want %v", got, want)
			}
			if !hasVisiblePixels(img) {
				t.Fatalf("%s image has no visible pixels", tc.name)
			}
		})
	}
}

func hasVisiblePixels(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}
