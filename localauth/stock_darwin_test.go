//go:build swiftui_stock_only

package localauth

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "localauth: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	defer func() {
		const want = "localauth: LAS_LocalAuthViewCreate: " + disabled
		if got := fmt.Sprint(recover()); got != want {
			t.Errorf("legacy panic = %q, want %q", got, want)
		}
	}()
	NewLocalAuthView("Authenticate")
}
