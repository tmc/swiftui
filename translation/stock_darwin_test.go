//go:build swiftui_stock_only

package translation

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "translation: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	for _, ptr := range []uintptr{0, 1} {
		t.Run(fmt.Sprint(ptr), func(t *testing.T) {
			defer func() {
				const want = "translation: TRS_TranslationPresentation: " + disabled
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy panic = %q, want %q", got, want)
				}
			}()
			TranslationPresentation(ptr, "")
		})
	}
}
