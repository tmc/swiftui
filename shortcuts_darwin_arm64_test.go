//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestKeyboardShortcut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shortcut.png")
	runOnMain(t, func() error {
		cases := []struct {
			name string
			key  ui.KeyEquivalent
			mods ui.EventModifiers
		}{
			{"char-cmd", ui.KeyChar('s'), ui.ModifierCommand},
			{"char-cmd-shift", ui.KeyChar('k'), ui.ModifierCommand | ui.ModifierShift},
			{"char-all-mods", ui.KeyChar('a'), ui.ModifierCapsLock | ui.ModifierShift | ui.ModifierControl | ui.ModifierOption | ui.ModifierCommand},
			{"char-none", ui.KeyChar('x'), ui.ModifierNone},
			{"unicode-char", ui.KeyChar('é'), ui.ModifierOption},
			{"return", ui.KeyReturn, ui.ModifierCommand},
			{"escape", ui.KeyEscape, ui.ModifierNone},
			{"tab", ui.KeyTab, ui.ModifierControl},
			{"space", ui.KeySpace, ui.ModifierCommand},
			{"delete", ui.KeyDelete, ui.ModifierCommand},
			{"up-arrow", ui.KeyUpArrow, ui.ModifierOption},
			{"down-arrow", ui.KeyDownArrow, ui.ModifierOption},
			{"left-arrow", ui.KeyLeftArrow, ui.ModifierCommand},
			{"right-arrow", ui.KeyRightArrow, ui.ModifierCommand},
		}
		for _, tc := range cases {
			view := ui.Button("Action", nil).KeyboardShortcut(tc.key, tc.mods)
			if err := ui.RenderPNG(path, view, 120, 40, 1); err != nil {
				return fmt.Errorf("%s: %w", tc.name, err)
			}
		}
		if err := ui.RenderPNG(path, ui.Button("Invalid", nil).KeyboardShortcut(ui.KeyEquivalent{}, ui.ModifierCommand), 120, 40, 1); err == nil {
			return fmt.Errorf("expected error for zero KeyEquivalent")
		} else if !strings.Contains(err.Error(), "invalid key equivalent") {
			return fmt.Errorf("unexpected error for zero KeyEquivalent: %v", err)
		}
		return nil
	})
}

func TestSearchable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "searchable.png")
	runOnMain(t, func() error {
		query := ui.NewState("")
		if err := ui.RenderPNG(path, ui.Text("Results").Searchable(query.Binding(), "Search items"), 200, 80, 1); err != nil {
			return fmt.Errorf("Searchable: %w", err)
		}
		for _, tc := range []struct {
			name      string
			placement ui.SearchFieldPlacement
		}{
			{"automatic", ui.SearchFieldPlacementAutomatic},
			{"toolbar", ui.SearchFieldPlacementToolbar},
			{"sidebar", ui.SearchFieldPlacementSidebar},
			{"fallback", ui.SearchFieldPlacement(99)},
		} {
			view := ui.Text("Results").SearchablePlacement(query.Binding(), tc.placement, "Filter")
			if err := ui.RenderPNG(path, view, 200, 80, 1); err != nil {
				return fmt.Errorf("SearchablePlacement(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}
