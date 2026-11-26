//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestCategoryDistributionChart(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		bars := []charts.CategoryBar{{Category: "0–25", Value: 90}, {Category: "25–50", Value: 36}, {Category: "50–75", Value: 9}}
		ticks := []string{"0–25", "25–50", "50–75"}
		rules := []charts.CategoryRuleStyle{{
			CategoryRule: charts.CategoryRule{Label: "Percentile", Category: "25–50"},
			Color:        ui.ColorRed, Width: 1.5, Dash: []float64{4, 3},
			Annotation: ui.Text("p95").Font(ui.FontCaption2).MonospacedDigit(),
		}}
		view := func(rules []charts.CategoryRuleStyle, scale charts.ScaleType) ui.View {
			return charts.CategoryDistributionChart("Bucket", "Count", bars, ui.ColorBlue, 5, rules).View().
				Apply(charts.XCategories(ticks)).
				Apply(charts.YIntegerScale(charts.IntegerDomain{Lower: 0, Upper: 100}, scale)).
				Apply(charts.XCategoryTicksAt(ticks)).
				Apply(charts.YGridAxis(5))
		}

		before := swiftclosure.EscapingContextsLive()
		for _, variant := range []struct {
			name  string
			rules []charts.CategoryRuleStyle
			scale charts.ScaleType
		}{
			{"stock", rules, charts.ScaleSquareRoot},
			{"no-rule", nil, charts.ScaleSquareRoot},
			{"linear", rules, charts.ScaleLinear},
		} {
			path := filepath.Join(dir, variant.name+".png")
			if err := ui.RenderPNG(path, view(variant.rules, variant.scale), 360, 220, 1); err != nil {
				return fmt.Errorf("render %s: %w", variant.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != 360 || cfg.Height != 220 {
				return fmt.Errorf("render %s: invalid PNG dimensions (%d, %d), err=%v", variant.name, cfg.Width, cfg.Height, err)
			}
			if variant.name != "stock" {
				stock, err := os.ReadFile(filepath.Join(dir, "stock.png"))
				if err != nil {
					return err
				}
				if bytes.Equal(stock, data) {
					return fmt.Errorf("variant %s did not affect the stock distribution plot", variant.name)
				}
			}
		}
		if after := swiftclosure.EscapingContextsLive(); after != before {
			return fmt.Errorf("live escaping contexts = %d, want %d", after, before)
		}
		return checkCategoryDistributionImages()
	})
}

func checkCategoryDistributionImages() error {
	var count func() uint32
	var name func(uint32) string
	purego.RegisterLibFunc(&count, purego.RTLD_DEFAULT, "_dyld_image_count")
	purego.RegisterLibFunc(&name, purego.RTLD_DEFAULT, "_dyld_get_image_name")
	var charts bool
	for i, n := uint32(0), count(); i < n; i++ {
		image := name(i)
		charts = charts || strings.Contains(image, "/Charts.framework/")
		if strings.Contains(image, "SwiftUIBridge") || strings.Contains(image, "ChartsBridge") {
			return fmt.Errorf("loaded a project Swift bridge: %s", image)
		}
	}
	if !charts {
		return fmt.Errorf("the Apple Charts framework was not loaded")
	}
	return nil
}
