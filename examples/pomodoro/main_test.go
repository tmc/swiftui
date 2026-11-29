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
	dir, err := os.MkdirTemp("", "swiftui-pomodoro")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "pomodoro.png")
	p := newPomodoroApp()
	p.setProgress(0.4)
	snapshotErr = swiftui.RenderPNG(snapshot, p.view(), 280, 340, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestPomodoroRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render pomodoro view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 280, 340); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}

func TestRapidRestartClosesPreviousStopChannel(t *testing.T) {
	p := newPomodoroApp()
	defer p.pauseTimer()

	p.startTimer()
	p.mu.Lock()
	first := p.stopCh
	p.mu.Unlock()
	if first == nil {
		t.Fatal("startTimer did not allocate stop channel")
	}

	p.pauseTimer()
	select {
	case <-first:
	default:
		t.Fatal("pauseTimer did not close first stop channel")
	}

	p.startTimer()
	p.mu.Lock()
	second := p.stopCh
	p.mu.Unlock()
	if second == nil || second == first {
		t.Fatal("second startTimer did not allocate a fresh stop channel")
	}
}
