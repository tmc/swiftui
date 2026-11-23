//go:build swiftui_stock_only

package spritekit

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "spritekit: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	for _, tc := range []struct {
		symbol string
		call   func()
	}{
		{"SPS_SpriteViewCreate", func() { NewSpriteView(0) }},
		{"SPS_SpriteViewCreateWithTransition", func() { NewSpriteViewWithTransition(0, 0) }},
		{"SPS_SpriteViewCreateWithOptions", func() { NewSpriteViewWithOptions(0, true, 24) }},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			defer func() {
				want := "spritekit: " + tc.symbol + ": " + disabled
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy panic = %q, want %q", got, want)
				}
			}()
			tc.call()
		})
	}
}
