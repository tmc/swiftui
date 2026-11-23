//go:build swiftui_stock_only

package charts

import (
	"fmt"
	"testing"
	"time"
)

func TestStockOnlyLegacyRefusal(t *testing.T) {
	chart := Chart(PointMark(XFloat("x", 1), YFloat("y", 2)))
	if got := len(chart.builder.toSpec().Marks); got != 1 {
		t.Fatalf("stock chart description has %d marks, want 1", got)
	}
	if p := (ChartView{}).Pointer(); p != 0 {
		t.Fatalf("empty ChartView adopted %x", p)
	}
	for _, tc := range []struct {
		name, symbol string
		call         func()
	}{
		{"pointer", "CHBuildChart", func() { chart.Pointer() }},
		{"view", "CHBuildChart", func() { chart.View() }},
		{"as view", "CHBuildChart", func() { chart.AsView() }},
		{"frame", "CHBuildChart", func() { chart.Frame(10, 10) }},
		{"number", "CHStateCreateNumber", func() { NewNumberState(0) }},
		{"date", "CHStateCreateDate", func() { NewDateState(time.Time{}) }},
		{"optional number", "CHStateCreateOptionalNumber", func() { NewOptionalNumberState(0, false) }},
		{"optional date", "CHStateCreateOptionalDate", func() { NewOptionalDateState(time.Time{}, false) }},
		{"number range", "CHStateCreateNumberRange", func() { NewNumberRangeState(0, 1, false) }},
		{"date range", "CHStateCreateDateRange", func() { NewDateRangeState(time.Time{}, time.Time{}, false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				want := "charts: " + tc.symbol + ": charts: legacy bridge disabled by swiftui_stock_only"
				if got := fmt.Sprint(recover()); got != want {
					t.Errorf("legacy panic = %q, want %q", got, want)
				}
			}()
			tc.call()
		})
	}
	if chart.builder.memo != nil {
		t.Fatal("stock-only raw chart initialized legacy memoization")
	}
}
