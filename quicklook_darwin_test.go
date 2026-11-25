//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestQuickLookPreviewMaterialization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview résumé.txt")
	if err := os.WriteFile(path, []byte("SwiftUI Quick Look"), 0o600); err != nil {
		t.Fatal(err)
	}
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		state := ui.NewState("")
		base := ui.VStack(ui.Text("Preview"), ui.Text("Metadata")).View
		preview := base.QuickLookPreview(state.Binding())
		for _, item := range []string{"", path, ""} {
			state.Set(item)
			live := swiftclosure.EscapingContextsLive()
			scope := ui.NewScope(lib)
			out, err := ui.MaterializeView(preview, scope)
			if err != nil {
				scope.Close()
				return fmt.Errorf("Quick Look materialization for %q: %w", item, err)
			}
			typ, err := out.SwiftType()
			if err != nil || !typ.Valid() {
				scope.Close()
				return fmt.Errorf("invalid Quick Look result type: %v", err)
			}
			erased, err := lib.AnyView().New(out)
			if err != nil {
				scope.Close()
				return fmt.Errorf("Quick Look result does not conform to SwiftUI View: %w", err)
			}
			if err := scope.Close(); err != nil {
				erased.Close()
				return err
			}
			if err := erased.Close(); err != nil {
				return err
			}
			if got := swiftclosure.EscapingContextsLive(); got != live {
				return fmt.Errorf("Quick Look callback contexts after close = %d, want %d", got, live)
			}
		}
		state.Set(path + "\x00")
		scope := ui.NewScope(lib)
		defer scope.Close()
		if _, err := ui.MaterializeView(preview, scope); err == nil || !strings.Contains(err.Error(), "contains NUL") {
			return fmt.Errorf("invalid path error = %v", err)
		}
		return nil
	})
}
