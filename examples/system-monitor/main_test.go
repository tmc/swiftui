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
	dir, err := os.MkdirTemp("", "swiftui-system-monitor")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "system-monitor.png")
	app := newMonitorApp()
	snapshotErr = swiftui.RenderPNG(snapshot, app.render(), 520, 480, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestSystemMonitorRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render system-monitor view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 520, 480); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}

func TestInitialSamplePopulatesGauges(t *testing.T) {
	app := newMonitorApp()
	if app.sysMB.Get() <= 0 || app.sysPct.Get() <= 0 || app.heapPct.Get() <= 0 {
		t.Fatalf("expected non-zero initial gauge values, got sysMB=%v sysPct=%v heapPct=%v",
			app.sysMB.Get(), app.sysPct.Get(), app.heapPct.Get())
	}
}
