//go:build darwin && arm64

package viewcore_test

import (
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

var (
	bridgeImportImageOpens   = swiftcall.OpenCount()
	bridgeImportRuntimeOpens = swiftruntime.OpenCount()
)

func TestSwiftUIBridgeLazyOpen(t *testing.T) {
	if bridgeImportImageOpens != 0 || bridgeImportRuntimeOpens != 0 {
		t.Fatalf("importing swiftui + viewcore opened native libraries: image=%d runtime=%d",
			bridgeImportImageOpens, bridgeImportRuntimeOpens)
	}
}

func TestSwiftUIBridgeMaterialization(t *testing.T) {
	lib, err := swiftuibind.Open()
	if err != nil {
		t.Fatalf("swiftuibind.Open: %v", err)
	}
	defer lib.Close()

	scope := viewcore.NewScope(lib)
	defer func() {
		if err := scope.Close(); err != nil {
			t.Errorf("scope.Close: %v", err)
		}
	}()

	// Round-trip NewView -> BuildOf -> MaterializeView.
	wrapped := viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		return viewcore.MaterializeView(s, swiftui.Text("hello from viewcore"))
	})
	if viewcore.BuildOf(wrapped) == nil {
		t.Fatal("BuildOf(wrapped) == nil")
	}
	mv, err := viewcore.MaterializeView(scope, wrapped)
	if err != nil {
		t.Fatalf("MaterializeView: %v", err)
	}
	if mv == nil || mv.SwiftValue() == nil {
		t.Fatal("MaterializeView returned nil SwiftValue")
	}

	// CopySwiftValue round-trip.
	copied, err := viewcore.CopySwiftValue(scope.SwiftLibrary(), mv.SwiftValue())
	if err != nil {
		t.Fatalf("CopySwiftValue: %v", err)
	}
	scope.Track(copied)

	// Style materializers.
	if c, err := viewcore.MaterializeColor(scope, swiftui.ColorBlue); err != nil || c == nil {
		t.Fatalf("MaterializeColor: c=%v err=%v", c, err)
	}
	if f, err := viewcore.MaterializeFont(scope, swiftui.FontHeadline); err != nil || f == nil {
		t.Fatalf("MaterializeFont: f=%v err=%v", f, err)
	}
	if a, err := viewcore.MaterializeAlignment(scope, swiftui.AlignTopLeading); err != nil || a == nil {
		t.Fatalf("MaterializeAlignment: a=%v err=%v", a, err)
	}

	// Shared ABI helpers.
	if s, err := viewcore.BoxSwiftString(scope, "abc"); err != nil || s.SwiftValue() == nil {
		t.Fatalf("BoxSwiftString: s=%v err=%v", s, err)
	}
	if n, err := viewcore.MaterializeComparable(scope, 42); err != nil || n.SwiftValue() == nil {
		t.Fatalf("MaterializeComparable: n=%v err=%v", n, err)
	}
	if b, err := viewcore.ConstantBoolBinding(scope, true); err != nil || b == nil {
		t.Fatalf("ConstantBoolBinding: b=%v err=%v", b, err)
	}
}
