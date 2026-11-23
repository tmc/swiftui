//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestToolbarItemPlacementsMaterialize(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		for p := ui.ToolbarItemPlacementAutomatic; p <= ui.ToolbarItemPlacementStatus+1; p++ {
			view := ui.Text("Document").ToolbarItem(p, ui.Text("Toolbar item"))
			scope := ui.NewScope(lib)
			value, err := view.Materialize(scope)
			if err != nil {
				scope.Close()
				return fmt.Errorf("placement %d: %w", p, err)
			}
			erased, err := lib.AnyView().New(value)
			if err != nil {
				scope.Close()
				return fmt.Errorf("placement %d: %w", p, err)
			}
			if err := erased.Close(); err != nil {
				scope.Close()
				return err
			}
			if err := scope.Close(); err != nil {
				return err
			}
		}
		return nil
	})
}
