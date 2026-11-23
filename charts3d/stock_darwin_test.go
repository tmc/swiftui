//go:build darwin && swiftui_stock_only

package charts3d

import (
	"fmt"
	"testing"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	t.Setenv("LIBCHARTS3DBRIDGE_PATH", "/usr/lib/libSystem.B.dylib")
	if p := (Chart3DView{}).Pointer(); p != 0 {
		t.Fatalf("zero chart pointer = %#x", p)
	}

	point := PointMark(XFloat("X", 1), YFloat("Y", 2), ZFloat("Z", 3))
	surface := SurfacePlot("X", "Y", "Z", func(x, z float64) float64 {
		t.Error("stock-only materialization called the surface function")
		return x + z
	})
	if surface.spec.CallbackID != 0 {
		t.Fatal("stock-only surface description registered a callback")
	}
	chart := Chart3D(point).Surface(surface)
	for _, tc := range []struct {
		name string
		call func()
	}{
		{"Pointer", func() { chart.Pointer() }},
		{"View", func() { chart.View() }},
		{"AsView", func() { chart.AsView() }},
		{"Frame", func() { chart.Frame(320, 240) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				const want = "charts3d: CHBuildChart3D: charts3d: legacy bridge disabled by swiftui_stock_only"
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy panic = %q, want %q", got, want)
				}
			}()
			tc.call()
		})
	}
}
