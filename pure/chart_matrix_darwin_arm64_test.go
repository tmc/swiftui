//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChartNumericMatrix(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		cells := []ui.ChartMatrixCell{
			{X: 1, Y: 1, Color: ui.ColorOrange},
			{X: 2, Y: 1, Color: ui.ColorRed},
		}
		highlight := ui.ChartMatrixHighlight{
			X: 2, Y: 1, Color: ui.ColorWhite, Size: 80, ZIndex: 5, Annotation: ui.Text("best"),
			Shadow: ui.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.25), Radius: 4, Y: 2},
		}
		chart := ui.ChartNumericMatrix("Model", "Score", cells, 0.42, 0.93, 6, highlight).
			ChartXScalePadding(ui.Chart3DNumericDomain{Lower: 0.5, Upper: 2.5}, 8, 8).
			ChartYScalePadding(ui.Chart3DNumericDomain{Lower: 0.5, Upper: 1.5}, 8, 8).
			ChartXNumberValues([]float64{1, 2}).
			ChartYNumberValues([]float64{1})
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
