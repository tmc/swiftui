//go:build darwin && arm64

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestPurePresenterRendersReportAndAppliedPreview(t *testing.T) {
	base := []byte(strings.Repeat("BenchmarkThing-8 100 10 ns/op\n", 6))
	report := newReportSession([]inputSpec{{Label: "baseline", Data: base}, {Label: "live", Stream: true}})
	p := newBenchPresenter(report)
	report.stream(strings.NewReader(strings.Repeat("BenchmarkThing-8 100 12 ns/op\n", 6)), p.results.Set, p.refreshStream)
	if p.results.Get() != 6 || p.progress.Get().status != "Input complete" || report.snapshot().Compared != 1 {
		t.Fatalf("report did not publish stream results: %+v", report.snapshot())
	}

	check := func(name string, view ui.Viewable) {
		t.Helper()
		path := filepath.Join(t.TempDir(), name+".png")
		if err := onBenchviewMain(func() error { return ui.RenderPNG(path, view, 960, 720, 1) }); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		cfg, err := png.DecodeConfig(f)
		if err != nil || cfg.Width != 960 || cfg.Height != 720 {
			t.Fatalf("%s dimensions = %d×%d, %v", name, cfg.Width, cfg.Height, err)
		}
	}
	check("dashboard", p.render())
	check("options", p.options())
	for i := range p.display {
		p.display[i].Set(false)
	}
	p.rowLimit.Set(9)
	if want := (displayPrefs{RowLimit: 9}); p.displayPrefs() != want {
		t.Fatalf("display controls = %+v, want %+v", p.displayPrefs(), want)
	}
	check("without-metrics", p.render())
	p.format.Set(formatIndex(formatCSV))
	p.draft[5].Set("invalid")
	p.apply()
	if p.optionErr.Get() == "" || report.snapshot().Options.Format != formatDashboard {
		t.Fatal("invalid options unexpectedly changed report")
	}
	p.draft[5].Set("0.05")
	p.apply()
	if v := report.snapshot(); p.optionErr.Get() != "" || v.Options.Format != formatCSV || !strings.Contains(v.Preview, "Thing-8") {
		t.Fatalf("apply did not publish CSV preview: %+v", v)
	}
	check("csv", p.render())
	p.format.Set(formatIndex(formatText))
	if got := report.snapshot().Options.Format; got != formatCSV {
		t.Fatalf("format selection applied without Apply: got %q", got)
	}
	p.apply()
	if v := report.snapshot(); v.Options.Format != formatText || !strings.Contains(v.Preview, "Thing-8") {
		t.Fatalf("apply did not publish text preview: %+v", v)
	}
	check("text", p.render())
	p.defaults()
	if want := (displayPrefs{RowLimit: 9}); p.displayPrefs() != want {
		t.Fatalf("analysis defaults changed display controls: %+v", p.displayPrefs())
	}
	if v := report.snapshot(); v.Options.Format != formatDashboard || v.Options.Alpha != defaultAnalysisOptions().Alpha {
		t.Fatalf("defaults did not restore report options: %+v", v.Options)
	}
}

func TestPureChartAnnotationPlans(t *testing.T) {
	value := valueCellView{HasValue: true, Value: "10.00n", Stat: metricStat{OK: true, Min: 9, Max: 11, Mean: 10}}
	single := tableView{Metric: "ns/op", Configs: []string{"base"}, Rows: []rowView{
		{Name: "A", Cells: []valueCellView{value}},
		{Name: "B"},
		{Name: "C", Cells: []valueCellView{value}},
		{Name: "D", Cells: []valueCellView{value}},
		{Name: "E", Cells: []valueCellView{value}},
	}}
	series, _, _, abs := absoluteMarks(single)
	if len(series[0].Whiskers) != 4 || len(abs) != 2 {
		t.Fatalf("marks = %v, annotations = %v", series, abs)
	}
	for i, label := range abs {
		want := charts.ChartIntervalAnnotation{Index: i, Target: charts.ChartAnnotationTargetWhiskerPoint, Text: value.Value, Placement: charts.ChartAnnotationPlacementTrailing, OffsetX: 8, FitPlot: true}
		if label != want {
			t.Fatalf("absolute annotation %d = %+v, want %+v", i, label, want)
		}
	}
	_, _, _, small := absoluteMarks(tableView{Configs: single.Configs, Rows: single.Rows[:4]})
	if len(small) != 3 {
		t.Fatalf("four-row case should annotate all three present values, got %v", small)
	}

	makeDelta := func(pct float64, change int) valueCellView {
		return valueCellView{HasDelta: true, DeltaPct: pct, Change: change}
	}
	delta := tableView{Configs: []string{"base", "one", "two"}, Domain: metricDomain{MaxDelta: 100}, Rows: []rowView{
		{Name: "A", Cells: []valueCellView{{}, makeDelta(59, 1), makeDelta(90, 0)}},
		{Name: "B", Cells: []valueCellView{{}, makeDelta(-60, -1), makeDelta(89, 0)}},
		{Name: "C", Cells: []valueCellView{{}, makeDelta(0, 0)}},
	}}
	ranges, _, labels, bound := deltaMarks(delta)
	if bound != 100 || len(labels) != 2 {
		t.Fatalf("delta bound = %g, annotations = %v", bound, labels)
	}
	for i, want := range []struct {
		label charts.ChartIntervalAnnotation
		rng   charts.CategoryRange
	}{
		{charts.ChartIntervalAnnotation{Series: 1, Index: 0, Target: charts.ChartAnnotationTargetRange, Text: formatDeltaPercent(90), Placement: charts.ChartAnnotationPlacementTrailing, OffsetX: 8, FitPlot: true}, charts.CategoryRange{Category: "A", Start: 0, End: 90}},
		{charts.ChartIntervalAnnotation{Series: 0, Index: 1, Target: charts.ChartAnnotationTargetRange, Text: formatDeltaPercent(-60), Placement: charts.ChartAnnotationPlacementLeading, OffsetX: -8, FitPlot: true}, charts.CategoryRange{Category: "B", Start: -60, End: 0}},
	} {
		if labels[i] != want.label || ranges[want.label.Series].Ranges[want.label.Index] != want.rng {
			t.Fatalf("delta annotation %d = %+v in %v, want %+v", i, labels[i], ranges, want)
		}
	}

	path := t.TempDir()
	if err := onBenchviewMain(func() error {
		if err := ui.RenderPNG(filepath.Join(path, "single.png"), absolutePreview(single), 960, 300, 1); err != nil {
			return err
		}
		return ui.RenderPNG(filepath.Join(path, "delta.png"), deltaPreview(delta), 960, 300, 1)
	}); err != nil {
		t.Fatal(err)
	}
}

var benchviewMainWork = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-benchviewMainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func onBenchviewMain(fn func() error) error {
	done := make(chan error, 1)
	benchviewMainWork <- func() { done <- fn() }
	return <-done
}

func TestPureChartLegacyNumericLabels(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{0, "0.0"}, {1.25, "1.2"}, {-1200, "-1.2K"}, {1e6, "1.0M"}, {1e9, "1.0B"}, {1e12, "1.0T"},
	} {
		if got := compactAxisValue(tc.value); got != tc.want {
			t.Errorf("compact axis value %g = %q, want %q", tc.value, got, tc.want)
		}
	}
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{-20, "-2000%"}, {-0.125, "-12%"}, {0, "0%"}, {0.125, "12%"}, {20, "2000%"},
	} {
		if got := percentAxisValue(tc.value); got != tc.want {
			t.Errorf("percent axis value %g = %q, want %q", tc.value, got, tc.want)
		}
	}
}
