//go:build darwin && swiftui_stock_only

package swiftui

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRejection(t *testing.T) {
	const disabled = "swiftui: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled {
		t.Fatalf("Err = %v, want %q", err, disabled)
	}
	if Available() || len(MissingSymbols()) != 0 || libHandle != 0 {
		t.Fatal("stock-only diagnostics report a legacy bridge")
	}
	if err := Run(App{Windows: []WindowConfig{{Title: "legacy"}}}); err != Err() {
		t.Fatalf("legacy app returned %v, want %v", err, Err())
	}
	if ViewFromPointer(0) != (View{}) {
		t.Fatal("zero pointer no longer produces an empty view")
	}
	for _, tc := range []struct {
		name string
		call func()
		want string
	}{
		{"text", func() { Text("legacy") }, "swiftui: SwiftUI bridge unavailable: " + disabled + " (symbol SUIText)"},
		{"raw view", func() { ViewFromPointer(1) }, disabled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); got != tc.want {
					t.Errorf("panic = %q, want %q", got, tc.want)
				}
			}()
			tc.call()
		})
	}
}
