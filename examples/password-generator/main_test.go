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
	dir, err := os.MkdirTemp("", "swiftui-password-generator")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "password-generator.png")
	app := newGeneratorApp()
	snapshotErr = swiftui.RenderPNG(snapshot, app.render(), 560, 700, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestPasswordGeneratorRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render password-generator view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 560, 700); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}

func TestPoolSizeMath(t *testing.T) {
	if got, want := poolSize(true, true, true, true, ""), 26+26+10+len(symbolChars); got != want {
		t.Fatalf("full poolSize = %d, want %d", got, want)
	}
	// Duplicate or out-of-pool exclusions must not reduce pool size below active characters.
	if got, want := poolSize(false, false, true, false, "000xyz"), 9; got != want {
		t.Fatalf("digit poolSize excluding 000xyz = %d, want %d", got, want)
	}
}
