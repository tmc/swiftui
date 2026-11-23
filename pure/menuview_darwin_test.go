//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestViewMenuMaterialization(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		content := ui.VStack(ui.Text("Choose"), ui.Text("Help"))
		before := swiftclosure.EscapingContextsLive()
		for _, menu := range []ui.View{
			ui.Menu("Options", content),
			ui.MenuView(ui.Label("Options", "ellipsis.circle"), content),
		} {
			scope := ui.NewScope(lib)
			out, err := menu.Materialize(scope)
			if err != nil {
				scope.Close()
				return err
			}
			erased, err := lib.AnyView().New(out)
			if err != nil {
				scope.Close()
				return err
			}
			if err := erased.Close(); err != nil {
				scope.Close()
				return err
			}
			if err := scope.Close(); err != nil {
				return err
			}
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("menu retained builder contexts: %d, want %d", got, before)
		}
		return nil
	})
}
