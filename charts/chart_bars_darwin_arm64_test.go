//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestCategoryBarChartRendersCopiedBars(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		bars := []charts.CategoryBar{{Category: "0–25", Value: 880}, {Category: "25–50", Value: 610}, {Category: "50–75", Value: 390}}
		rules := []charts.CategoryRule{{Label: "Percentile", Category: "75–100"}}
		view := charts.CategoryBarChart("Response Time", "Requests", bars, rules...).View()
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 360, 220, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		original, err := render("original", view)
		if err != nil {
			return err
		}
		bars[0].Value = 61
		bars[1].Category = "other"
		rules[0].Category = "changed"
		copied, err := render("copied", view)
		if err != nil {
			return err
		}
		if !bytes.Equal(original, copied) {
			return fmt.Errorf("mutating caller data changed the chart view")
		}
		updated, err := render("updated", charts.CategoryBarChart("Response Time", "Requests", bars).View())
		if err != nil {
			return err
		}
		if bytes.Equal(original, updated) {
			return fmt.Errorf("updating category labels and counts did not change the chart")
		}
		withoutRule, err := render("without-rule", charts.CategoryBarChart("Response Time", "Requests",
			[]charts.CategoryBar{{Category: "0–25", Value: 880}, {Category: "25–50", Value: 610}, {Category: "50–75", Value: 390}}).View())
		if err != nil {
			return err
		}
		if bytes.Equal(original, withoutRule) {
			return fmt.Errorf("adding a rule at a new category did not change the chart")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after render = %d, want %d", got, before)
		}
		return nil
	})
}
