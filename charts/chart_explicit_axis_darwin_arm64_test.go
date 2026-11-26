//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeChartExplicitAxisArrayLifetime(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		categories := []string{"us-east Stockholm–long", "eu-west"}
		ticks := []int{0, 50, 100}
		view := charts.StyledCategoryBarChart("Region", "Errors", []charts.StyledCategoryBar{
			{Category: categories[0], Value: 80, Annotation: ui.Text("80 errors")},
			{Category: categories[1], Value: 42},
		}, 7).View().Apply(charts.YIntegerScalePadding(0, 100, 0, 12))
		explicit := view.Apply(charts.XCategoryValues(categories)).Apply(charts.YIntegerValues(ticks))
		read := func(name string, chart ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, chart, 540, 220, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		first, err := read("first", explicit)
		if err != nil {
			return err
		}
		categories[0] = "changed"
		ticks[1] = 27
		second, err := read("second", explicit)
		if err != nil {
			return err
		}
		if len(first) == 0 || !bytes.Equal(first, second) {
			return fmt.Errorf("explicit array snapshot changed under caller mutation")
		}
		empty, err := read("empty", view.Apply(charts.XCategoryValues(nil)).Apply(charts.YIntegerValues(nil)))
		if err != nil {
			return err
		}
		if len(empty) == 0 || bytes.Equal(empty, first) {
			return fmt.Errorf("empty ticks did not produce a distinct raster")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("explicit axes left %d live callbacks, want %d", got, before)
		}
		return nil
	})
}
