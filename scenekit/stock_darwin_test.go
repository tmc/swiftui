//go:build swiftui_stock_only

package scenekit

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "scenekit: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	for _, tc := range []struct {
		symbol string
		call   func()
	}{
		{"SKS_SceneViewCreate", func() { NewSceneView(0) }},
		{"SKS_SceneViewCreateWithOptions", func() { NewSceneViewWithOptions(0, 0) }},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			defer func() {
				want := "scenekit: " + tc.symbol + ": " + disabled
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy panic = %q, want %q", got, want)
				}
			}()
			tc.call()
		})
	}
}
