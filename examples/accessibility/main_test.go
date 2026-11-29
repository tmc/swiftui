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
	snapshot    string
	snapshotErr error
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "accessibility-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	snapshot = filepath.Join(dir, "accessibility.png")
	name := swiftui.NewState("Taylor")
	volume := swiftui.NewState(50.0)
	status := swiftui.NewState("Ready.")
	snapshotErr = swiftui.RenderPNG(snapshot, accessibilityContent(name, volume, status), accessibilityWidth, accessibilityHeight, 1)
	os.Exit(m.Run())
}

func TestAccessibilityRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render accessibility view: %v", snapshotErr)
	}
	f, err := os.Open(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	want := image.Rect(0, 0, accessibilityWidth, accessibilityHeight)
	if got := img.Bounds(); got != want {
		t.Fatalf("bounds = %v, want %v", got, want)
	}
	if !hasVisiblePixels(img) {
		t.Fatal("rendered image has no visible pixels")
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
