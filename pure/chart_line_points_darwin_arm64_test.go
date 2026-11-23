//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestStyledLinePointChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		points := []ui.ChartPoint{{X: 1, Y: 20}, {X: 2, Y: 35}, {X: 3, Y: 86}}
		style := ui.LinePointStyle{
			Color: ui.ColorRGB(0.55, 0.40, 0.86), Tension: 0.22, LineWidth: 2.6,
			Point: ui.ChartPointSymbol{Shape: ui.ChartSymbolAsterisk, Size: 76},
		}
		gate := ui.ChartGate{Label: "Risk", Value: 45, Width: 1.5, Dash: []float64{3, 4},
			Color: ui.ColorRGB(0.86, 0.29, 0.28), Annotation: ui.Text("threshold")}
		domain := ui.Chart3DNumericDomain{Lower: 0, Upper: 100}
		makeChart := func(exponent, minimumStride float64) ui.View {
			return ui.StyledLinePointChart("Load", "Backlog", points, style, &gate).
				ChartXIntegerScalePadding(1, 3, 10, 12).
				ChartYPowerScalePadding(domain, exponent, 8, 8).
				ChartXAutomaticTickLabels(3).ChartYMinimumStrideGrid(5, minimumStride)
		}
		power, linear := makeChart(0.65, 20), makeChart(1, 20)
		coarse := makeChart(0.65, 40)
		style.Point.Shape = ui.ChartSymbolCircle
		circle := makeChart(0.65, 20)
		base := filepath.Join(dir, "power.png")
		if err := ui.RenderPNG(base, power, 420, 240, 1); err != nil {
			return err
		}
		want, err := os.ReadFile(base)
		if err != nil {
			return err
		}
		for _, test := range []struct {
			name string
			view ui.View
			diff bool
		}{
			{"unchanged", power, false},
			{"linear", linear, true},
			{"coarse", coarse, true},
			{"circle", circle, true},
		} {
			path := filepath.Join(dir, test.name+".png")
			if err := ui.RenderPNG(path, test.view, 420, 240, 1); err != nil {
				return err
			}
			got, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			diff, err := chartPixelsDiffer(got, want)
			if err != nil {
				return err
			}
			if diff != test.diff {
				return fmt.Errorf("power chart raster changed with %s = %v, want %v", test.name, diff, test.diff)
			}
		}
		err = ui.RenderPNG(filepath.Join(dir, "invalid.png"), makeChart(0, 20), 420, 240, 1)
		if err == nil || !strings.Contains(err.Error(), "positive finite exponent") {
			return fmt.Errorf("zero power exponent error = %v", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("chart retained %d closure contexts", got-before)
		}
		return nil
	})
}
