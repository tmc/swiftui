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

func TestCategoryRangeChartCopiesAndClosesRanges(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		ranges := []charts.CategoryRange{
			{Category: "base", Start: -3.5, End: 1.5},
			{Category: "reversed", Start: 4, End: -2},
			{Category: "same", Start: -1, End: -1},
		}
		before := swiftclosure.EscapingContextsLive()
		original := charts.CategoryRangeChart("Delta", "Benchmark", ranges).View()
		render := func(name string, view ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, view, 320, 200, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		first, err := render("first", original)
		if err != nil {
			return err
		}
		ranges[0] = charts.CategoryRange{Category: "changed", Start: 0, End: 8}
		second, err := render("second", original)
		if err != nil {
			return err
		}
		if !bytes.Equal(first, second) {
			return fmt.Errorf("mutating caller ranges changed the captured chart")
		}
		updated, err := render("updated", charts.CategoryRangeChart("Delta", "Benchmark", ranges).View())
		if err != nil {
			return err
		}
		if bytes.Equal(first, updated) {
			return fmt.Errorf("changing the range did not affect the render")
		}
		empty, err := render("empty", charts.CategoryRangeChart("Delta", "Benchmark", nil).View())
		if err != nil {
			return err
		}
		if bytes.Equal(first, empty) {
			return fmt.Errorf("category ranges rendered as empty")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after render = %d, want %d", got, before)
		}
		return nil
	})
}

func TestCategoryRangeChartRejectsNonFiniteEndpoints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.png")
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		for _, r := range []charts.CategoryRange{
			{Category: "nan", Start: math.NaN(), End: 0},
			{Category: "inf", Start: 0, End: math.Inf(1)},
			{Category: "negative-inf", Start: math.Inf(-1), End: 0},
		} {
			err := ui.RenderPNG(path, charts.CategoryRangeChart("Delta", "Benchmark", []charts.CategoryRange{r}).View(), 320, 200, 1)
			if err == nil || !strings.Contains(err.Error(), "endpoints must be finite") {
				return fmt.Errorf("nonfinite range %q produced error %v", r.Category, err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				return fmt.Errorf("nonfinite range %q created a PNG: %v", r.Category, err)
			}
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("nonfinite range left %d live contexts, want %d", got, before)
		}
		return nil
	})
}
