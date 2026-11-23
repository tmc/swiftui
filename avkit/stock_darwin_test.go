//go:build swiftui_stock_only

package avkit

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "avkit: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	for _, tc := range []struct {
		symbol string
		call   func()
	}{
		{"AVS_VideoPlayerCreate", func() { NewVideoPlayer(0) }},
		{"AVS_VideoPlayerWithOverlayCreate", func() { NewVideoPlayerWithOverlay(0, 0) }},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			defer func() {
				want := "avkit: " + tc.symbol + ": " + disabled
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy AVKit panic = %q, want %q", got, want)
				}
			}()
			tc.call()
		})
	}
}
