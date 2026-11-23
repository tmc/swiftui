//go:build darwin && arm64

package swiftui

import (
	"errors"
	"testing"

	"github.com/tmc/swiftui/internal/viewref"
)

func TestLegacyViewRefInterop(t *testing.T) {
	if err := Err(); err != nil {
		t.Fatal(err)
	}
	// The root factory returns a +1 native Box<AnyView>. Its public adopter
	// still owns release and main-queue handling.
	ptr := _SUIEmptyView()
	if ptr == 0 {
		t.Fatal("empty native view")
	}
	view := ViewFromPointer(ptr)
	ref, err := viewref.AdoptLegacy(view.Pointer(), func(uintptr) { view.Release() })
	if err != nil {
		view.Release()
		t.Fatal(err)
	}
	defer ref.Close()
	if err := ref.WithLegacy(func(ptr uintptr) error {
		if view.Pointer() != ptr {
			t.Errorf("legacy pointer = %#x, want %#x", ptr, view.Pointer())
		}
		padded := view.Padding(3)
		defer padded.Release()
		if padded.Pointer() == 0 {
			t.Error("native modifier returned an empty pointer")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	ref.Close()
	if view.Pointer() != 0 {
		t.Error("legacy wrapper was not released")
	}
	if err := ref.WithLegacy(func(uintptr) error {
		t.Error("stale pointer reached the legacy bridge")
		return nil
	}); !errors.Is(err, viewref.ErrClosed) {
		t.Fatalf("borrow closed wrapper = %v", err)
	}
}
