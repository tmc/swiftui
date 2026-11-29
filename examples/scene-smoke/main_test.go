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

var onMain = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-onMain:
			work()
		case result := <-done:
			os.Exit(result)
		}
	}
}

func TestSceneSmokePreRunChecks(t *testing.T) {
	if err := checkPreRunOpenWindow(); err != nil {
		t.Fatal(err)
	}
	app := buildSceneApp()
	if got, want := len(app.Windows), 3; got != want {
		t.Fatalf("len(app.Windows) = %d, want %d", got, want)
	}
	if got, want := len(app.Commands), 2; got != want {
		t.Fatalf("len(app.Commands) = %d, want %d", got, want)
	}
}

func TestSceneSmokeRenderMainWindow(t *testing.T) {
	app := buildSceneApp()
	mainWin := app.Windows[0]
	pngPath := filepath.Join(t.TempDir(), "scene-smoke.png")

	errCh := make(chan error, 1)
	onMain <- func() {
		errCh <- ui.RenderPNG(pngPath, mainWin.Root, mainWin.Width, mainWin.Height, 1)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}

	file, err := os.Open(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	frame, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := frame.Bounds(), image.Rect(0, 0, int(mainWin.Width), int(mainWin.Height)); got != want {
		t.Fatalf("rendered bounds = %v, want %v", got, want)
	}
}
