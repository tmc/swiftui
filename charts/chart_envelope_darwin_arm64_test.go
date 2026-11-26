//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestCategoryEnvelopeChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		rows := []charts.ChartEnvelope{
			{Category: "router", Minimum: 28, Lower: 41, Upper: 78, Maximum: 119},
			{Category: "decoder", Minimum: 34, Lower: 62, Upper: 131, Maximum: 192},
			{Category: "retrieval", Minimum: 22, Lower: 31, Upper: 73, Maximum: 118},
			{Category: "reranker", Minimum: 41, Lower: 78, Upper: 151, Maximum: 234},
		}
		categories := []string{"router", "decoder", "retrieval", "reranker"}
		ref := charts.ChartVerticalReference{Label: "SLO", X: 180, Color: ui.ColorRed, LineWidth: 1.5, Dash: []float64{4, 4}}
		note := ui.Text("p95 slo").Font(ui.FontCaption2).MonospacedDigit()
		domain := &charts.NumericDomain{Lower: 0, Upper: 250}
		view := charts.CategoryEnvelopeChart(rows, ref, note).View().Apply(charts.XScale(domain, charts.ScaleAutomatic)).
			Apply(charts.EnvelopeAxes(categories)).Apply(charts.XAxisLabel("latency envelope")).Apply(charts.YAxisLabel("service"))
		before := swiftclosure.EscapingContextsLive()
		render := func(name string, view ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, view, 540, 260, 1); err != nil {
				return nil, err
			}
			out, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(out))
			if err != nil || cfg.Width != 540 || cfg.Height != 260 {
				return nil, fmt.Errorf("%s PNG dimensions %d×%d: %v", name, cfg.Width, cfg.Height, err)
			}
			return out, nil
		}
		original, err := render("original", view)
		if err != nil {
			return err
		}
		rows[0].Maximum = 190
		categories[0], categories[1] = categories[1], categories[0]
		ref.Dash[0] = 10
		repeated, err := render("repeated", view)
		if err != nil {
			return err
		}
		if !bytes.Equal(original, repeated) {
			return fmt.Errorf("copied input changed the stock envelope render")
		}
		changed := charts.CategoryEnvelopeChart(rows, ref, note).View().Apply(charts.XScale(domain, charts.ScaleAutomatic)).
			Apply(charts.EnvelopeAxes(categories)).Apply(charts.XAxisLabel("latency envelope")).Apply(charts.YAxisLabel("service"))
		modified, err := render("modified", changed)
		if err != nil {
			return err
		}
		if bytes.Equal(original, modified) {
			return fmt.Errorf("range, order and reference changes did not affect rendering")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts %d, want %d", got, before)
		}
		return checkCategoryDistributionImages()
	})
}
