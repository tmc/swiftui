//go:build darwin && swiftui_stock_only

package charts3d

import "github.com/tmc/swiftui"

func registerSurfaceFunc(func(float64, float64) float64) uintptr { return 0 }

func (c Chart3DView) build() swiftui.View {
	if c.builder == nil {
		return swiftui.ViewFromPointer(0)
	}
	panic("charts3d: CHBuildChart3D: charts3d: legacy bridge disabled by swiftui_stock_only")
}
