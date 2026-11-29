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
	path := os.Getenv("HELLO_WORLD_PNG")
	var dispose func()
	if path == "" {
		dir, err := os.MkdirTemp("", "hello-world")
		if err != nil {
			panic(err)
		}
		path = filepath.Join(dir, "hello.png")
		dispose = func() {
			os.Remove(path)
			os.Remove(dir)
		}
	}
	snapshot = path
	snapshotErr = swiftui.RenderPNG(path, helloContent(), helloWidth, helloHeight, 1)
	code := m.Run()
	if dispose != nil {
		dispose()
	}
	os.Exit(code)
}

func TestHelloContentPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render hello-world view: %v", snapshotErr)
	}
	file, err := os.Open(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	frame, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := frame.Bounds(), image.Rect(0, 0, helloWidth, helloHeight); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
	if _, _, _, alpha := frame.At(helloWidth/2, helloHeight/3).RGBA(); alpha == 0 {
		t.Fatal("center of the colored badge is transparent")
	}
}
