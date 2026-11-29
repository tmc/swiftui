//go:build darwin && arm64

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/avkit"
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

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	onMain <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestSourceLabel(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", "Untitled"},
		{"  ", "Untitled"},
		{defaultURL, "master.m3u8"},
		{"/tmp/sample.mp4", "sample.mp4"},
		{"clip.mov", "clip.mov"},
	} {
		if got := sourceLabel(tc.input); got != tc.want {
			t.Errorf("sourceLabel(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestVideoPlayerViewRender(t *testing.T) {
	pngPath := filepath.Join(t.TempDir(), "video-player.png")
	runOnMain(t, func() error {
		video, err := avkit.NewVideoPlayerWithOverlay(0, overlayBadge("master.m3u8"))
		if err != nil {
			return err
		}
		defer video.Close()

		view := buildPlayerView(defaultURL, video, true, func() {}, func() {})
		host, err := ui.NewHost(func() ui.Viewable {
			return view.FrameSize(windowWidth, windowHeight)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size != (ui.Size{Width: windowWidth, Height: windowHeight}) {
			return fmt.Errorf("video-player fitting size = %v, want {%g %g}", size, float64(windowWidth), float64(windowHeight))
		}

		return ui.RenderPNG(pngPath, view, windowWidth, windowHeight, 1)
	})

	file, err := os.Open(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	frame, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := frame.Bounds(), image.Rect(0, 0, windowWidth, windowHeight); got != want {
		t.Fatalf("rendered bounds = %v, want %v", got, want)
	}
}
