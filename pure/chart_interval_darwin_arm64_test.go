//go:build darwin && arm64

package pure_test

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestCategoryIntervalChartCopiesAndClosesMarks(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		ranges := []ui.CategoryRange{{Category: "base", Start: -3.5, End: 1.5}}
		whiskers := []ui.CategoryWhisker{
			{Category: "base", Start: -2, End: 5, Point: 1},
			{Category: "reversed", Start: 4, End: -2, Point: -1},
			{Category: "same", Start: -1, End: -1, Point: -1},
		}
		original := ui.CategoryIntervalChart("Time", "Benchmark", ranges, whiskers)
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		first, err := render("first", original)
		if err != nil {
			return err
		}
		ranges[0].End = 8
		whiskers[0].Point = 7
		copied, err := render("copied", original)
		if err != nil {
			return err
		}
		if !bytes.Equal(first, copied) {
			return fmt.Errorf("mutating the caller slices changed the captured marks")
		}
		updated, err := render("updated", ui.CategoryIntervalChart("Time", "Benchmark", ranges, whiskers))
		if err != nil {
			return err
		}
		if bytes.Equal(first, updated) {
			return fmt.Errorf("updating the interval and point did not change the chart")
		}
		rangesOnly, err := render("ranges", ui.CategoryRangeChart("Time", "Benchmark", ranges))
		if err != nil {
			return err
		}
		if bytes.Equal(updated, rangesOnly) {
			return fmt.Errorf("whisker marks did not change the range-only chart")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after render = %d, want %d", got, before)
		}
		return nil
	})
}

func TestCategoryIntervalChartRejectsNonFiniteWhiskers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.png")
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		for _, w := range []ui.CategoryWhisker{
			{Category: "start", Start: math.NaN()},
			{Category: "end", End: math.Inf(-1)},
			{Category: "point", Point: math.Inf(1)},
		} {
			err := ui.RenderPNG(path, ui.CategoryIntervalChart("Time", "Benchmark", nil, []ui.CategoryWhisker{w}), 360, 240, 1)
			if err == nil || !strings.Contains(err.Error(), "coordinates must be finite") {
				return fmt.Errorf("nonfinite whisker %q produced error %v", w.Category, err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				return fmt.Errorf("nonfinite whisker %q created a PNG: %v", w.Category, err)
			}
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("nonfinite whisker left %d live contexts, want %d", got, before)
		}
		return nil
	})
}

func TestGroupedCategoryIntervalChartCopiesSeriesAndPositionsMarks(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		before := swiftclosure.EscapingContextsLive()
		series := []ui.CategoryIntervalSeries{
			{
				Name:     "first",
				Ranges:   []ui.CategoryRange{{Category: "shared", Start: -3.5, End: 1.5}},
				Whiskers: []ui.CategoryWhisker{{Category: "shared", Start: -2, End: 5, Point: 1}},
			},
			{
				Name:     "second",
				Ranges:   []ui.CategoryRange{{Category: "shared", Start: -1.5, End: 3.5}},
				Whiskers: []ui.CategoryWhisker{{Category: "shared", Start: 0, End: 7, Point: 3}},
			},
		}
		render := func(name string, v ui.View) ([]byte, error) {
			path := filepath.Join(dir, name+".png")
			if err := ui.RenderPNG(path, v, 360, 240, 1); err != nil {
				return nil, err
			}
			return os.ReadFile(path)
		}
		grouped := ui.GroupedCategoryIntervalChart("Time", "Benchmark", "Input", series)
		first, err := render("grouped", grouped)
		if err != nil {
			return err
		}
		series[1].Name = series[0].Name
		collapsed, err := render("collapsed", ui.GroupedCategoryIntervalChart("Time", "Benchmark", "Input", series))
		if err != nil {
			return err
		}
		if bytes.Equal(first, collapsed) {
			return fmt.Errorf("collapsing both series into one left the layout unchanged")
		}
		series[1].Ranges[0].End = 9
		series[1].Whiskers[0].Point = 6
		copied, err := render("copied", grouped)
		if err != nil {
			return err
		}
		if !bytes.Equal(first, copied) {
			return fmt.Errorf("mutating series data changed the captured chart")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("live escaping contexts after grouped render = %d, want %d", got, before)
		}
		return nil
	})
}
