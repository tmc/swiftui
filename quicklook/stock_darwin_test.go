//go:build swiftui_stock_only

package quicklook

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "quicklook: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	defer func() {
		const want = "quicklook: QLS_QuickLookPreview: " + disabled
		if got := fmt.Sprint(recover()); got != want {
			t.Errorf("legacy QuickLookPreview panic = %q, want %q", got, want)
		}
	}()
	QuickLookPreview(0, "")
}
