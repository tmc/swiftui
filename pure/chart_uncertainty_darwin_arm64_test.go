//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestNativeCategoryUncertaintyChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		rows := []ui.CategoryUncertainty{
			{Category: "task", Series: "old", Lower: 238, Mean: 248, Upper: 259},
			{Category: "task", Series: "new", Lower: 162, Mean: 169, Upper: 176, Annotation: ui.Text("new")},
		}
		var formatted atomic.Int64
		chart := ui.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, ui.Circle()).
			ChartXCategories([]string{"task"}).
			ChartYScale(&ui.Chart3DNumericDomain{Lower: 80, Upper: 280}, ui.Chart3DScaleType{}).
			ChartYFormattedGridStride(40, func(n float64) string {
				formatted.Add(1)
				return fmt.Sprintf("%.0f ns/op", n)
			}).
			ChartSeriesSymbols([]ui.ChartSeriesSymbol{{Name: "old", Symbol: ui.ChartSymbolCircle}, {Name: "new", Symbol: ui.ChartSymbolDiamond}})
		if err := ui.RenderPNG(filepath.Join(dir, "interval.png"), chart, 540, 220, 1); err != nil {
			return err
		}
		if formatted.Load() == 0 {
			return fmt.Errorf("native interval axis did not invoke formatter")
		}
		if n := swiftclosure.EscapingContextsLive(); n != before {
			return fmt.Errorf("rendered interval chart left %d live callbacks, want %d", n, before)
		}
		rows[1].Lower = 500
		invalid := ui.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, ui.Circle())
		if err := ui.RenderPNG(filepath.Join(dir, "invalid.png"), invalid, 540, 220, 1); err == nil || !strings.Contains(err.Error(), "invalid chart uncertainty interval") {
			return fmt.Errorf("reversed interval result: %v", err)
		}
		if n := swiftclosure.EscapingContextsLive(); n != before {
			return fmt.Errorf("rejected interval chart left %d live callbacks, want %d", n, before)
		}
		return nil
	})
}
