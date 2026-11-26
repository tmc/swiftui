//go:build darwin && arm64

package charts3d_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestNativeChart3DMarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chart.png")
	runOnMain(t, func() error {
		x := charts3d.Value{Label: "X", Value: 1}
		y := charts3d.Value{Label: "Y", Value: 2}
		z := charts3d.Value{Label: "Z", Value: 3}
		sx, sy := charts3d.Range("X", 0, 2), charts3d.Range("Y", 1, 3)
		for _, c := range []struct {
			name string
			mark charts3d.Mark
		}{
			{"point", charts3d.PointMark(x, y, z)},
			{"rectangle", charts3d.RectangleMark(sx, sy, z)},
			{"rule", charts3d.RuleMark(sx, y, z)},
		} {
			red := charts3d.New(c.mark.ForegroundStyle(ui.ColorRed)).View()
			original := charts3d.New(c.mark.ForegroundStyle(ui.ColorRed).ForegroundStyle(ui.ColorBlue)).View()
			for _, style := range []struct {
				name string
				view ui.View
			}{{"red", red}, {"first-color", original}, {"accent", charts3d.New(c.mark).View()}} {
				view := style.view.FrameSize(240, 180)
				host, err := ui.NewHost(func() ui.Viewable { return view })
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
		bad := charts3d.Value{Label: "X", Value: math.NaN()}
		for _, mark := range []charts3d.Mark{
			charts3d.RectangleMark(bad, y, z),
			charts3d.RectangleMark(x, y, z),
			charts3d.RuleMark(x, y, z),
			charts3d.PointMark(sx, y, z),
			charts3d.RuleMark(charts3d.Range("X", 2, 0), y, z),
		} {
			if err := ui.RenderPNG(path, charts3d.New(mark).View(), 240, 180, 1); err == nil {
				return fmt.Errorf("native marks accepted invalid extent or coordinate")
			}
		}
		return nil
	})
}
