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

	"github.com/ebitengine/purego"
	ui "github.com/tmc/swiftui"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var isMain func() int32
	purego.RegisterFunc(&isMain, addr)
	if isMain() == 0 {
		fmt.Fprintln(os.Stderr, "Quick Look startup is not on the AppKit main thread")
		os.Exit(1)
	}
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

func TestOpenDocument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Préview test.txt")
	if err := os.WriteFile(path, []byte("local Quick Look preview"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, cleanup, err := openDocument([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if doc.path != path || doc.name != filepath.Base(path) || doc.kind != ".txt" || doc.size == "" || doc.modified == "" {
		t.Fatalf("unexpected explicit document metadata: %+v", doc)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("cleanup removed explicit document: %v", err)
	}
	if _, _, err := openDocument([]string{path, path}); err == nil {
		t.Fatal("accepted two file paths")
	}
	if _, _, err := openDocument([]string{path + ".missing"}); err == nil {
		t.Fatal("accepted missing file")
	}
}

func TestSampleCleanup(t *testing.T) {
	doc, cleanup, err := openDocument(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if data, err := os.ReadFile(doc.path); err != nil || len(data) == 0 {
		t.Fatalf("could not read generated sample, bytes=%d err=%v", len(data), err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(doc.path)); !os.IsNotExist(err) {
		t.Fatalf("temporary session directory remains: %v", err)
	}
}

func TestQuickLookViewRender(t *testing.T) {
	doc, cleanup, err := openDocument(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	pngPath := filepath.Join(t.TempDir(), "quicklook-preview.png")
	runOnMain(t, func() error {
		previewPath := ui.NewState("")
		host, err := ui.NewHost(func() ui.Viewable {
			return buildPreviewView(doc, previewPath).FrameSize(windowWidth, windowHeight)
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
			return fmt.Errorf("quicklook fitting size = %v, want {%g %g}", size, float64(windowWidth), float64(windowHeight))
		}

		return ui.RenderPNG(pngPath, buildPreviewView(doc, previewPath), windowWidth, windowHeight, 1)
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
