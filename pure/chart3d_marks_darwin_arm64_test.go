//go:build darwin && arm64

package pure_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChart3DMarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chart.png")
	runOnMain(t, func() error {
		x := ui.Chart3DValue{Label: "X", Value: 1}
		y := ui.Chart3DValue{Label: "Y", Value: 2}
		z := ui.Chart3DValue{Label: "Z", Value: 3}
		sx, sy := ui.Chart3DRange("X", 0, 2), ui.Chart3DRange("Y", 1, 3)
		for _, c := range []struct {
			name string
			mark ui.Chart3DMark
		}{
			{"point", ui.PointMark3D(x, y, z)},
			{"rectangle", ui.RectangleMark3D(sx, sy, z)},
			{"rule", ui.RuleMark3D(sx, y, z)},
		} {
			red := ui.Chart3D(c.mark.ForegroundStyle(ui.ColorRed))
			original := ui.Chart3D(c.mark.ForegroundStyle(ui.ColorRed).ForegroundStyle(ui.ColorBlue))
			for _, style := range []struct {
				name string
				view ui.View
			}{{"red", red}, {"first-color", original}, {"accent", ui.Chart3D(c.mark)}} {
				view := style.view.FrameSize(240, 180)
				host, err := ui.NewHost(nil, func() ui.Viewable { return view })
				if err != nil {
					return fmt.Errorf("%s %s: %w", c.name, style.name, err)
				}
				size, err := host.FittingSize()
				closeErr := host.Close()
				if err != nil {
					return err
				}
				if closeErr != nil {
					return closeErr
				}
				if size.Width != 240 || size.Height != 180 {
					return fmt.Errorf("%s %s fitting size: %v", c.name, style.name, size)
				}
				if err := ui.RenderPNG(path, view, 240, 180, 1); err != nil {
					return fmt.Errorf("%s %s: %w", c.name, style.name, err)
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				t.Logf("%s-%s %gx%g %x", c.name, style.name, size.Width, size.Height, sha256.Sum256(data))
			}
		}
		bad := ui.Chart3DValue{Label: "X", Value: math.NaN()}
		for _, mark := range []ui.Chart3DMark{
			ui.RectangleMark3D(bad, y, z),
			ui.RectangleMark3D(x, y, z),
			ui.RuleMark3D(x, y, z),
			ui.PointMark3D(sx, y, z),
			ui.RuleMark3D(ui.Chart3DRange("X", 2, 0), y, z),
		} {
			if err := ui.RenderPNG(path, ui.Chart3D(mark), 240, 180, 1); err == nil {
				return fmt.Errorf("native marks accepted invalid extent or coordinate")
			}
		}
		return nil
	})
}
