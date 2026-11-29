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
	dir, err := os.MkdirTemp("", "swiftui-dashboard")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "dashboard.png")
	app := newDashboardApp()
	snapshotErr = swiftui.RenderPNG(snapshot, app.root(), 750, 650, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestDashboardRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render dashboard view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 750, 650); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}
