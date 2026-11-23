//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestLinePointChartRepeatedRender(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		for i := range 8 {
			points := []ui.ChartPoint{{X: 1, Y: 2}, {X: 2, Y: float64(i + 3)}, {X: 3, Y: 2}}
			view := ui.LinePointChart("Measure", "Count", points)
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
