//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestSectorMarkComposable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sector-composable.png")
	runOnMain(t, func() error {
		chart := charts.Chart(
			charts.SectorMark(
				charts.Value("Share", 45),
				charts.MarkDimensionRatio(0.5),
				charts.MarkDimensionAutomatic(),
				2,
			).ForegroundStyleBy("Category", "Alpha").Opacity(0.95).ZIndex(1),
			charts.SectorMark(
				charts.Value("Share", 35),
				charts.MarkDimensionRatio(0.5),
				charts.MarkDimensionInset(4),
				2,
			).ForegroundStyleBy("Category", "Beta").Offset(2, -1).Blur(0.5),
			charts.SectorMark(
				charts.Value("Share", 20),
				charts.MarkDimensionFixed(24),
				charts.MarkDimensionAutomatic(),
				0,
			).ForegroundStyleBy("Category", "Gamma").Shadow(charts.ChartMarkShadow{
				Color:  ui.ColorBlack,
				Radius: 2,
				X:      0,
				Y:      1,
			}),
		)
		view := chart.View().FrameSize(220, 220)
		return ui.RenderPNG(path, view, 220, 220, 1)
	})
}

func TestSectorMarkValidation(t *testing.T) {
	cases := []struct {
		name string
		mark charts.ChartContent
	}{
		{
			name: "negative angle",
			mark: charts.SectorMark(charts.Value("Share", -1), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0),
		},
		{
			name: "NaN angle",
			mark: charts.SectorMark(charts.Value("Share", math.NaN()), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0),
		},
		{
			name: "ratio out of range",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionRatio(1.5), charts.MarkDimensionAutomatic(), 0),
		},
		{
			name: "negative inset",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), -1),
		},
		{
			name: "negative blur",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0).Blur(-2),
		},
		{
			name: "NaN offset",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0).Offset(math.NaN(), 0),
		},
		{
			name: "Inf opacity",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0).Opacity(math.Inf(1)),
		},
		{
			name: "NaN zIndex",
			mark: charts.SectorMark(charts.Value("Share", 10), charts.MarkDimensionAutomatic(), charts.MarkDimensionAutomatic(), 0).ZIndex(math.NaN()),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runOnMain(t, func() error {
				host, err := ui.NewHost(func() ui.Viewable { return charts.Chart(tc.mark).View() })
				if err == nil {
					_ = host.Close()
					return fmt.Errorf("%s: expected error, got nil", tc.name)
				}
				return nil
			})
		})
	}
}

func ExampleSectorMark() {
	chart := charts.Chart(
		charts.SectorMark(charts.Value("Share", 60), charts.MarkDimensionRatio(0.5), charts.MarkDimensionAutomatic(), 2).
			Offset(1, 0).
			Blur(0.5),
		charts.SectorMark(charts.Value("Share", 40), charts.MarkDimensionRatio(0.5), charts.MarkDimensionAutomatic(), 2),
	)
	fmt.Println(chart.View().IsEmpty())
	// Output: false
}
