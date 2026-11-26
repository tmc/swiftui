//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestLinePointChartRepeatedRender(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		for i := range 8 {
			points := []charts.ChartPoint{{X: 1, Y: 2}, {X: 2, Y: float64(i + 3)}, {X: 3, Y: 2}}
			view := charts.LinePointChart("Measure", "Count", points).View()
			if err := ui.RenderPNG(filepath.Join(dir, fmt.Sprintf("%d.png", i)), view, 240, 140, 1); err != nil {
				return err
			}
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after render = %d, want %d", got, before)
		}
		return nil
	})
}
