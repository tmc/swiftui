//go:build darwin && arm64

package quicklook_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/quicklook"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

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
		state := swiftui.NewState("")
		base := swiftui.VStack(swiftui.Text("Preview"), swiftui.Text("Metadata")).View
		for _, preview := range []swiftui.View{
			quicklook.Preview(base, state.Binding()),
			base.Apply(quicklook.PreviewModifier(state.Binding())),
		} {
			for _, item := range []string{"", path, ""} {
				state.Set(item)
				live := swiftclosure.EscapingContextsLive()
				scope := viewcore.NewScope(lib)
				out, err := viewcore.MaterializeView(scope, preview)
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
		}
		state.Set(path + "\x00")
		scope := viewcore.NewScope(lib)
		defer scope.Close()
		if _, err := viewcore.MaterializeView(scope, quicklook.Preview(base, state.Binding())); err == nil || !strings.Contains(err.Error(), "contains NUL") {
			return fmt.Errorf("invalid path error = %v", err)
		}
		return nil
	})
}
