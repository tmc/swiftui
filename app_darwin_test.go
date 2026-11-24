//go:build darwin && arm64

package swiftui_test

import (
	"errors"
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	pure "github.com/tmc/swiftui"
)

func TestAppValidatesBeforeLoading(t *testing.T) {
	opens := swiftcall.OpenCount()
	for _, test := range []struct {
		name string
		app  pure.App
		want error
	}{
		{"no surface", pure.App{}, pure.ErrNoSurface},
		{"settings only", pure.App{Settings: &pure.SettingsConfig{}}, pure.ErrNoSurface},
		{"missing ID", pure.App{Windows: []pure.WindowConfig{{}, {ID: "second"}}}, pure.ErrWindowID},
		{"duplicate ID", pure.App{Windows: []pure.WindowConfig{{ID: "a"}, {ID: "a"}}}, pure.ErrWindowID},
		{"settings ID", pure.App{Windows: []pure.WindowConfig{{ID: "settings"}}, Settings: &pure.SettingsConfig{}}, pure.ErrWindowID},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := pure.Run(test.app); !errors.Is(err, test.want) {
				t.Fatalf("Run = %v, want %v", err, test.want)
			}
		})
	}
	if got := swiftcall.OpenCount(); got != opens {
		t.Fatalf("invalid app opened %d Swift images", got-opens)
	}
	if err := pure.OpenWindow("main"); !errors.Is(err, pure.ErrAppNotRunning) {
		t.Fatalf("OpenWindow when inactive = %v", err)
	}
	if err := pure.ProbeAppMainInactive(); !errors.Is(err, pure.ErrAppNotRunning) {
		t.Fatalf("main dispatch when inactive = %v", err)
	}
}

func TestAppWindowLifecycle(t *testing.T) {
	runOnMain(t, pure.ExerciseAppLifecycle)
}

func TestAppInitialRenderFailure(t *testing.T) {
	runOnMain(t, pure.ExerciseAppInitialRenderFailure)
}
