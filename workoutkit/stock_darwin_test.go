//go:build swiftui_stock_only

package workoutkit

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	const disabled = "workoutkit: legacy bridge disabled by swiftui_stock_only"
	if err := Err(); err == nil || err.Error() != disabled || Available() {
		t.Fatalf("legacy diagnostics = (%v, %t), want (%q, false)", err, Available(), disabled)
	}
	defer func() {
		const want = "workoutkit: WKS_WorkoutPreview: " + disabled
		if got := fmt.Sprint(recover()); got != want {
			t.Errorf("legacy panic = %q, want %q", got, want)
		}
	}()
	NewWorkoutPreview(0)
}
