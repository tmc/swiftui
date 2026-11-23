//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestGroupedCategoryIntervalChartSymbols(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		var series []ui.CategoryIntervalSeries
		style := ui.ChartSeriesStyle{}
		for i, symbol := range []ui.ChartSymbol{
			ui.ChartSymbolCircle, ui.ChartSymbolSquare, ui.ChartSymbolDiamond, ui.ChartSymbolTriangle,
			ui.ChartSymbolPentagon, ui.ChartSymbolPlus, ui.ChartSymbolCross, ui.ChartSymbolAsterisk,
		} {
			name := fmt.Sprintf("series %d 🐢", i)
			series = append(series, ui.CategoryIntervalSeries{
				Name:     name,
				Whiskers: []ui.CategoryWhisker{{Category: "shared", Start: 1, End: 5, Point: 2}},
			})
			style.Colors = append(style.Colors, ui.ChartSeriesColor{Name: name, Color: ui.ColorOrange})
			style.Symbols = append(style.Symbols, ui.ChartSeriesSymbol{Name: name, Symbol: symbol})
		}
		chart := func(style ui.ChartSeriesStyle) ui.View {
			return ui.GroupedCategoryIntervalChartWithStyle("Time", "Benchmark", "Input", series, style)
		}
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 480, 360, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		captured := chart(style)
		first, err := render("symbols", captured)
		if err != nil {
			return err
		}
		style.Symbols[0].Symbol, style.Symbols[1].Symbol = style.Symbols[1].Symbol, style.Symbols[0].Symbol
		swapped, err := render("swapped", chart(style))
		if err != nil {
			return err
		}
		changed, err := symbolPixelsDiffer(first, swapped)
		if err != nil {
			return err
		}
		if !changed {
			return fmt.Errorf("swapping circle and square left the chart identical")
		}
		// Invalidating the caller slice must not invalidate the captured chart.
		style.Symbols[0].Name = "changed"
		style.Symbols[1].Symbol = ui.ChartSymbol(255)
		copied, err := render("copied", captured)
		if err != nil {
			return err
		}
		changed, err = symbolPixelsDiffer(first, copied)
		if err != nil {
			return err
		}
		if changed {
			return fmt.Errorf("mutating caller symbols changed the captured chart")
		}
		if _, err := render("invalid", chart(style)); err == nil || !strings.Contains(err.Error(), "unknown shape 255") {
			return fmt.Errorf("invalid symbol produced error %v", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after chart render = %d, want %d", got, before)
		}
		return nil
	})
}

// symbolPixelsDiffer ignores two levels of premultiplied 8-bit color or alpha.
// AppKit can vary this much along antialiased edges even with untouched inputs.
func symbolPixelsDiffer(first, second []byte) (bool, error) {
	a, err := png.Decode(bytes.NewReader(first))
	if err != nil {
		return false, err
	}
	b, err := png.Decode(bytes.NewReader(second))
	if err != nil {
		return false, err
	}
	rect := a.Bounds()
	if rect != b.Bounds() {
		return true, nil
	}
	const tolerance = 2 * 257 // RGBA reports each channel expanded to 16 bits.
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb, ba := b.At(x, y).RGBA()
			for _, delta := range [4]int32{int32(ar) - int32(br), int32(ag) - int32(bg), int32(ab) - int32(bb), int32(aa) - int32(ba)} {
				if delta < -tolerance || delta > tolerance {
					return true, nil
				}
			}
		}
	}
	return false, nil
}
