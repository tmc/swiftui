//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestErasedViewOwnsValueAndKeepsParentMetadata(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		var parentType uintptr
		for _, body := range []ui.View{ui.Text("Report"), ui.GroupBox("Preview", ui.Text("CSV")), {}} {
			scope := ui.NewScope(lib)
			rendered, err := ui.MaterializeView(ui.VStack(ui.Text("Header"), body.Erased()), scope)
			if err != nil {
				scope.Close()
				return err
			}
			value := rendered.SwiftValue()
			if parentType == 0 {
				parentType = value.Type().Pointer()
			}
			if got := value.Type().Pointer(); got == 0 || got != parentType || value.Closed() {
				scope.Close()
				return fmt.Errorf("erased child changed/open parent metadata: got %#x, want %#x", got, parentType)
			}
			if err := scope.Close(); err != nil {
				return err
			}
			if !value.Closed() {
				return fmt.Errorf("scope did not close erased parent value")
			}
		}
		return nil
	})
}
