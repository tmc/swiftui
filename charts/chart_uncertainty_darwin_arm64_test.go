//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeCategoryUncertaintyChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		rows := []charts.CategoryUncertainty{
			{Category: "task", Series: "old", Lower: 238, Mean: 248, Upper: 259},
			{Category: "task", Series: "new", Lower: 162, Mean: 169, Upper: 176, Annotation: ui.Text("new")},
		}
		var formatted atomic.Int64
		chart := charts.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, ui.Circle()).View().
			Apply(charts.XCategories([]string{"task"})).
			Apply(charts.YScale(&charts.NumericDomain{Lower: 80, Upper: 280}, charts.ScaleType{})).
			Apply(charts.YFormattedGridStride(40, func(n float64) string {
				formatted.Add(1)
				return fmt.Sprintf("%.0f ns/op", n)
			})).
			Apply(charts.SeriesSymbols([]charts.ChartSeriesSymbol{{Name: "old", Symbol: charts.ChartSymbolCircle}, {Name: "new", Symbol: charts.ChartSymbolDiamond}}))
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
		invalid := charts.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, ui.Circle()).View()
		if err := ui.RenderPNG(filepath.Join(dir, "invalid.png"), invalid, 540, 220, 1); err == nil || !strings.Contains(err.Error(), "invalid chart uncertainty interval") {
			return fmt.Errorf("reversed interval result: %v", err)
		}
		if n := swiftclosure.EscapingContextsLive(); n != before {
			return fmt.Errorf("rejected interval chart left %d live callbacks, want %d", n, before)
		}
		return nil
	})
}
