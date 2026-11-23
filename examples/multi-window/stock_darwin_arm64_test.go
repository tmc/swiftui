//go:build darwin && arm64

package main

import (
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestApplicationScenes(t *testing.T) {
	app := application(ui.NewState(0))
	if len(app.Windows) != 2 {
		t.Fatalf("got %d startup windows, want 2", len(app.Windows))
	}
	for i, want := range []struct {
		id, title     string
		width, height float64
	}{{"main", "Multi-Window", 520, 360}, {"inspector", "Inspector", 320, 320}} {
		window := app.Windows[i]
		if window.ID != want.id || window.Title != want.title ||
			window.Width != want.width || window.Height != want.height ||
			window.Render == nil || !window.RestoreFrame ||
			window.OpenOnLaunch != nil || window.Resizable != nil {
			t.Errorf("unexpected window %d: %+v", i, window)
		}
	}
	settings := app.Settings
	if settings == nil || settings.Title != "Settings" || settings.Width != 360 ||
		settings.Height != 240 || settings.Root == nil || !app.StandardMenus {
		t.Errorf("unexpected Settings scene or app menu: %+v", settings)
	}
}
