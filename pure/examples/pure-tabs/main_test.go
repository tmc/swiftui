//go:build darwin && arm64

package main

import "testing"

func TestPreferences(t *testing.T) {
	w := newWorkspace()
	if got, want := w.previewSummary(), "dark, 15 pt, comfortable"; got != want {
		t.Fatalf("initial preview = %q, want %q", got, want)
	}
	fontSize := w.fontSizeBinding()
	fontSize.Set(19.75)
	w.darkMode.Binding().Set(false)
	w.compactMode.Binding().Set(true)
	if got, want := fontSize.Get(), 19.0; got != want {
		t.Errorf("slider readback = %v, want %v", got, want)
	}
	if got, want := w.previewSummary(), "light, 19 pt, compact"; got != want {
		t.Errorf("updated preview = %q, want %q", got, want)
	}
}
