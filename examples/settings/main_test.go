//go:build darwin && arm64

package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/tmc/swiftui"
)

func init() { runtime.LockOSThread() }

var (
	snapshot    string
	snapshotErr error
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "settings-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	snapshot = filepath.Join(dir, "settings.png")
	model := newSettingsModel(time.Unix(1710000000, 0))
	_, snapshotErr = swiftui.RenderHostingPNG(snapshot, model.view(), swiftui.RenderOptions{
		Width:  settingsWidth,
		Height: settingsHeight,
		Scale:  1,
	})
	os.Exit(m.Run())
}

func TestSettingsRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render settings view: %v", snapshotErr)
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
	want := image.Rect(0, 0, settingsWidth, settingsHeight)
	if got := img.Bounds(); got != want {
		t.Fatalf("bounds = %v, want %v", got, want)
	}
	if !hasVisiblePixels(img) {
		t.Fatal("rendered image has no visible pixels")
	}
}

func TestSettingsDeleteAccount(t *testing.T) {
	m := newSettingsModel(time.Unix(1710000000, 0))
	m.fontFamily.Set(2) // Serif
	m.theme.Set(1)      // Dark
	if got := diffCount(m.capture(), m.saved.Get()); got != 2 {
		t.Fatalf("diffCount = %d, want 2", got)
	}
	m.deleteAccount()
	if got := m.username.Get(); got != "" {
		t.Fatalf("username after delete = %q, want empty", got)
	}
	if got := m.accountNotice.Get(); got == "" {
		t.Fatal("expected account notice after delete")
	}
	if got := diffCount(m.capture(), m.saved.Get()); got != 0 {
		t.Fatalf("diffCount after delete = %d, want 0", got)
	}
}

func hasVisiblePixels(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}
