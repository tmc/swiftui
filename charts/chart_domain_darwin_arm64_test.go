//go:build darwin && arm64

package charts_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestGroupedChartYDomainCopiesAndOrdersCategories(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		base := charts.GroupedCategoryIntervalChart("Time", "Benchmark", "Run", []charts.CategoryIntervalSeries{
			{Name: "first", Ranges: []charts.CategoryRange{{Category: "Z", Start: 0, End: 3}, {Category: "A", Start: 0, End: 6}}},
			{Name: "second", Ranges: []charts.CategoryRange{{Category: "Z", Start: 1, End: 5}, {Category: "A", Start: 1, End: 4}}},
		}).View()
		render := func(name string, view ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, view, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		defaultBefore, err := render("default-before", base)
		if err != nil {
			return err
		}
		domain := []string{"Z", "A", "Å two-byte category"}
		ordered := base.Apply(charts.YDomain(domain))
		first, err := render("ordered", ordered)
		if err != nil {
			return err
		}
		domain[0], domain[1] = domain[1], domain[0]
		copied, err := render("copied", ordered)
		if err != nil {
			return err
		}
		if !bytes.Equal(first, copied) {
			return fmt.Errorf("mutating the input categories changed the rendered chart")
		}
		reversed, err := render("reversed", base.Apply(charts.YDomain(domain)))
		if err != nil {
			return err
		}
		if bytes.Equal(first, reversed) {
			return fmt.Errorf("reversing the categorical domain did not change the native chart")
		}
		defaultAfter, err := render("default-after", base)
		if err != nil {
			return err
		}
		if !bytes.Equal(defaultBefore, defaultAfter) {
			return fmt.Errorf("the explicit scale changed the underlying default chart")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after render = %d, want %d", got, before)
		}
		return nil
	})
}

func TestChartYDomainRejectsMalformedCategory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.png")
	runOnMain(t, func() error {
		bad := ui.Empty().Apply(charts.YDomain([]string{"Å long native string 🐢", "\xff"}))
		err := ui.RenderPNG(path, bad, 100, 100, 1)
		if err == nil || !strings.Contains(err.Error(), "category 1: invalid UTF-8") {
			return fmt.Errorf("invalid categorical domain error = %v", err)
		}
		return nil
	})
}
