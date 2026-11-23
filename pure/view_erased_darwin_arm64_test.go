//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestErasedViewOwnsValueAndKeepsParentMetadata(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		var parentType uintptr
		for _, body := range []ui.View{ui.Text("Report"), ui.GroupBox("Preview", ui.Text("CSV")), {}} {
			scope := ui.NewScope(lib)
			rendered, err := ui.VStack(ui.Text("Header"), body.Erased()).View.Materialize(scope)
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
