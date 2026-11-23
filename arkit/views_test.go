//go:build darwin && !ios

package arkit_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/arkit"
)

func TestARViewPlaceholder(t *testing.T) {
	if !arkit.Available() || arkit.Err() != nil {
		t.Fatalf("ARKit placeholder unavailable: %v", arkit.Err())
	}

	dir := t.TempDir()
	render := func(name string, v swiftui.View) []byte {
		t.Helper()
		defer v.Release()
		path := filepath.Join(dir, name)
		if err := swiftui.RenderPNG(path, v, 73, 29, 1); err != nil {
			t.Fatal(err)
		}
		png, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return png
	}
	if got, want := render("ar.png", arkit.NewARView()), render("empty.png", swiftui.EmptyView()); !bytes.Equal(got, want) {
		t.Fatal("ARKit placeholder and EmptyView render differently")
	}
}
