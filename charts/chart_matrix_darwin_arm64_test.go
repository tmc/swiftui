//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeChartNumericMatrix(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		cells := []charts.ChartMatrixCell{
			{X: 1, Y: 1, Color: ui.ColorOrange},
			{X: 2, Y: 1, Color: ui.ColorRed},
		}
		highlight := charts.ChartMatrixHighlight{
			X: 2, Y: 1, Color: ui.ColorWhite, Size: 80, ZIndex: 5, Annotation: ui.Text("best"),
			Shadow: charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.25), Radius: 4, Y: 2},
		}
		chart := charts.ChartNumericMatrix("Model", "Score", cells, 0.42, 0.93, 6, highlight).View().Apply(
			charts.XScalePadding(charts.NumericDomain{Lower: 0.5, Upper: 2.5}, 8, 8),
			charts.YScalePadding(charts.NumericDomain{Lower: 0.5, Upper: 1.5}, 8, 8),
			charts.XNumberValues([]float64{1, 2}),
			charts.YNumberValues([]float64{1}),
		)
		render := func(name string) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, chart, 540, 220, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		first, err := render("first")
		if err != nil {
			return err
		}
		cells[0].Y = math.NaN()
		second, err := render("second")
		if err != nil {
			return err
		}
		if len(first) == 0 || !bytes.Equal(first, second) {
			return fmt.Errorf("caller mutation changed the matrix")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("matrix left %d live callbacks, want %d", got, before)
		}
		return nil
	})
}
