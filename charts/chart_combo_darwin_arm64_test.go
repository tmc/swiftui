//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeCategoryBarLineChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		contexts := swiftclosure.EscapingContextsLive()
		rows := []charts.CategoryBarLineRow{
			{Category: "start", Bar: 122, LineValue: 94},
			{Category: "end", Bar: 151, LineValue: 55},
		}
		style := charts.CategoryBarLineStyle{
			BarColor: ui.ColorCyan, LineColor: ui.ColorOrange, BarRadius: 6,
			LineTension: 0.2, LineWidth: 2.4, PointSize: 54, PointYOffset: -1, PointZIndex: 3,
			PointShadow: charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.22), Radius: 6, Y: 3},
		}
		gate := charts.ChartGate{
			Label: "Gate", Value: 65, Width: 1.5, ZIndex: 4, Color: ui.ColorRed,
			Dash: []float64{5, 4}, Annotation: ui.Text("deploy gate"),
		}
		categories := []string{"start", "end"}
		chart := charts.CategoryBarLineChart("Stage", "Level", rows, style, &gate).View().
			Apply(charts.XCategories(categories)).
			Apply(charts.XCategoryTicks()).
			Apply(charts.YDashedGridStride(25)).
			Apply(charts.LegendHidden())
		read := func(name string, view ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, view, 540, 220, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		before, err := read("before", chart)
		if err != nil {
			return err
		}
		rows[0].Bar = math.NaN()
		categories[0] = "changed"
		gate.Dash[0] = 25
		gate.Annotation = ui.Text("changed annotation")
		after, err := read("after", chart)
		if err != nil {
			return err
		}
		if len(before) == 0 || !bytes.Equal(before, after) {
			return fmt.Errorf("caller mutation changed the retained chart")
		}
		if _, err := read("invalid", charts.CategoryBarLineChart("Stage", "Level", rows, style, nil).View()); err == nil || !strings.Contains(err.Error(), "nonfinite bar or line") {
			return fmt.Errorf("expected nonfinite mark refusal, got %v", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != contexts {
			return fmt.Errorf("combo chart left %d live contexts, want %d", got, contexts)
		}
		return nil
	})
}
