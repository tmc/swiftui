package swiftui_test

import (
	"fmt"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestNativeGeometryReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "geometry.png")
	var snapshots []ui.GeometryProxy
	runOnMain(t, func() error {
		view := ui.GeometryReader(func(p ui.GeometryProxy) ui.Viewable {
			snapshots = append(snapshots, p)
			return ui.Text("Geometry")
		}).FrameSize(100, 80)
		return ui.RenderPNG(path, view, 100, 80, 1)
	})
	for _, p := range snapshots {
		if p.Size() == (ui.Size{Width: 100, Height: 80}) &&
			p.Frame(ui.CoordinateSpaceLocal) == (ui.Rect{Width: 100, Height: 80}) &&
			p.Frame(ui.CoordinateSpaceGlobal) == (ui.Rect{Width: 100, Height: 80}) &&
			p.SafeAreaInsets() == (ui.EdgeInsets{}) {
			return
		}
	}
	t.Fatalf("no matching geometry snapshot: %+v", snapshots)
}

func ExampleGeometryReader() {
	view := ui.GeometryReader(func(p ui.GeometryProxy) ui.Viewable {
		return ui.Textf("%.0f points wide", p.Size().Width)
	})
	fmt.Println(view.IsEmpty())
	// Output: false
}
