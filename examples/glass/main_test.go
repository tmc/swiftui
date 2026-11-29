//go:build darwin && arm64

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	ui "github.com/tmc/swiftui"
)

func init() { runtime.LockOSThread() }

var (
	snapshot    string
	snapshotErr error
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "swiftui-glass")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "glass.png")
	p := newPlayer()
	snapshotErr = ui.RenderPNG(snapshot, p.view(), width, height, 1)
	p.close()
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestGlassRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render glass view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, width, height); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}

func TestPlayerControls(t *testing.T) {
	p := newPlayer()
	defer p.close()
	p.togglePlayback()
	if !p.playing.Get() {
		t.Fatal("togglePlayback did not enable playback")
	}
	p.nextTrack()
	if p.trackIdx.Get() != 1 {
		t.Fatalf("trackIdx after nextTrack = %d, want 1", p.trackIdx.Get())
	}
	p.prevTrack()
	if p.trackIdx.Get() != 0 {
		t.Fatalf("trackIdx after prevTrack = %d, want 0", p.trackIdx.Get())
	}
	p.toggleShuffle()
	p.toggleRepeat()
	p.toggleQueue()
	p.cycleGlassStyle()
	p.cycleOutput()
	if !p.shuffle.Get() || !p.repeat.Get() || !p.showQueue.Get() || p.glassStyle.Get() != 1 || p.outputIdx.Get() != 1 {
		t.Fatal("control actions did not update player state")
	}
}
