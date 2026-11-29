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
	dir, err := os.MkdirTemp("", "swiftui-kanban")
	if err != nil {
		panic(err)
	}
	snapshot = filepath.Join(dir, "kanban.png")
	app := newKanbanApp()
	snapshotErr = swiftui.RenderPNG(snapshot, app.root(), 900, 600, 1)
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestKanbanRenderPNG(t *testing.T) {
	if snapshotErr != nil {
		t.Fatalf("render kanban view: %v", snapshotErr)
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
	if got, want := img.Bounds(), image.Rect(0, 0, 900, 600); got != want {
		t.Fatalf("image bounds = %v, want %v", got, want)
	}
}

func TestMoveAndDeleteByCardID(t *testing.T) {
	app := newKanbanApp()
	// Delete card 1 from column 0, then move card 2 (now at index 0) by its stable ID.
	app.deleteCardByID(0, 1)
	app.moveCardByID(0, 1, 2)
	if len(app.columns[0]) != 0 {
		t.Fatalf("column 0 has %d cards, want 0", len(app.columns[0]))
	}
	if len(app.columns[1]) != 2 || app.columns[1][1].ID != 2 {
		t.Fatalf("column 1 = %+v, want card ID 2 moved into it", app.columns[1])
	}
}
