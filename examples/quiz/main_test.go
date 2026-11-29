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
	dir, err := os.MkdirTemp("", "swiftui-quiz")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "quiz.png")
	app := newQuizApp()
	app.score.Set(7)
	app.correctMask.Set(0b0101111111)
	snapshotErr = swiftui.RenderPNG(snapshot, app.resultsScreen(), 500, 650, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestQuizRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render quiz view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 500, 650); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}
