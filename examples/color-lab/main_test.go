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
	dir, err := os.MkdirTemp("", "swiftui-color-lab")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "color-lab.png")
	app := newColorLabApp()
	app.palette.Set([]savedColor{{0.2, 0.5, 0.8}, {0.9, 0.3, 0.2}})
	snapshotErr = swiftui.RenderPNG(snapshot, app.render(), 800, 600, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestColorLabRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render color-lab view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 800, 600); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}
