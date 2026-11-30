//go:build darwin && arm64

package main

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestPresenterRendersReportAndAppliedPreview(t *testing.T) {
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

func TestChartAnnotationPlans(t *testing.T) {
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

func TestChartNumericLabels(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{0, "0"},
		{math.NaN(), "0"},
		{math.Inf(1), "0"},
		{1e-9, "1.0n"},
		{450e-9, "450n"},
		{12.5e-6, "12.5µ"},
		{1.5e-3, "1.5m"},
		{1.25, "1.2"},
		{-1200, "-1.2K"},
		{1e6, "1.0M"},
		{1e9, "1.0B"},
		{1e12, "1.0T"},
	} {
		if got := compactAxisValue(tc.value); got != tc.want {
			t.Errorf("compact axis value %g = %q, want %q", tc.value, got, tc.want)
		}
	}
	for _, tc := range []struct {
		value float64
		want  string
	}{
		{-20, "-20%"},
		{-0.5, "-0.5%"},
		{0, "0%"},
		{math.NaN(), "0%"},
		{0.5, "0.5%"},
		{12.6, "13%"},
		{20, "20%"},
	} {
		if got := percentAxisValue(tc.value); got != tc.want {
			t.Errorf("percent axis value %g = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestPresenterDefaultsAndSummaryDirection(t *testing.T) {
	base := []byte(strings.Repeat("BenchmarkThing-8 100 10 ns/op\n", 6))
	p := newBenchPresenter(newReportSession([]inputSpec{{Label: "base", Data: base}}))
	if prefs := p.displayPrefs(); prefs.CompactRows {
		t.Fatalf("CompactRows default = true, want false")
	}
	for _, tc := range []struct {
		metric string
		delta  string
		want   int
	}{
		{"sec/op", "-12.50%", 1},
		{"sec/op", "+12.50%", -1},
		{"B/s", "+12.50%", 1},
		{"B/s", "-12.50%", -1},
		{"MB/s", "+5.00%", 1},
		{"GB/s", "-5.00%", -1},
		{"ops/s", "+3.00%", 1},
		{"sec/op", "~", 0},
	} {
		if got := summaryChangeFromDelta(tc.metric, tc.delta); got != tc.want {
			t.Errorf("summaryChangeFromDelta(%q, %q) = %d, want %d", tc.metric, tc.delta, got, tc.want)
		}
	}
}

func TestChartGuardsNonFiniteAndSemanticDelta(t *testing.T) {
	infTable := tableView{
		Metric:  "sec/op",
		Configs: []string{"base", "cand"},
		Domain:  metricDomain{MaxValue: math.Inf(1), MaxDelta: math.Inf(1)},
		Rows: []rowView{
			{
				Name: "BenchmarkAlpha/size=1k-8",
				Cells: []valueCellView{
					{HasValue: true, Value: "100n", Stat: metricStat{OK: true, Min: math.Inf(-1), Mean: 1e-7, Max: math.Inf(1)}},
					{HasValue: true, Value: "80n", Stat: metricStat{OK: true, Min: 7e-8, Mean: 8e-8, Max: 9e-8}, HasDelta: true, DeltaPct: -20, Change: 1},
				},
			},
			{
				Name: "BenchmarkAlpha/size=4k-8",
				Cells: []valueCellView{
					{HasValue: true, Value: "200n", Stat: metricStat{OK: true, Min: 1.9e-7, Mean: 2e-7, Max: 2.1e-7}},
					{HasValue: true, Value: "240n", Stat: metricStat{OK: true, Min: 2.3e-7, Mean: 2.4e-7, Max: 2.5e-7}, HasDelta: true, DeltaPct: 20, Change: -1},
				},
			},
			{
				Name: "BenchmarkBad-8",
				Cells: []valueCellView{
					{HasValue: true, Value: "?", Stat: metricStat{OK: true, Min: math.NaN(), Mean: math.NaN(), Max: math.NaN()}},
					{HasValue: true, Value: "?", Stat: metricStat{OK: true, Min: 1e-7, Mean: 1e-7, Max: 1e-7}, HasDelta: true, DeltaPct: math.Inf(1), Change: 0},
				},
			},
		},
	}
	absSeries, cats, _, _ := absoluteMarks(infTable)
	if len(cats) != 3 || cats[0] == cats[1] {
		t.Fatalf("expected distinct chart categories, got %v", cats)
	}
	for _, s := range absSeries {
		for _, w := range s.Whiskers {
			if !isFiniteChartValue(w.Start) || !isFiniteChartValue(w.Point) || !isFiniteChartValue(w.End) {
				t.Fatalf("non-finite whisker produced: %+v", w)
			}
		}
	}
	semSeries, _, semStyle, _, _, maxAbs := deltaSemanticMarks(infTable)
	if len(semSeries) != 2 || semSeries[0].Name != "Win" || semSeries[1].Name != "Loss" {
		t.Fatalf("expected Win and Loss semantic series, got %+v", semSeries)
	}
	if len(semStyle.Colors) != 2 || maxAbs != 20 {
		t.Fatalf("unexpected semantic style/maxAbs: %+v / %g", semStyle.Colors, maxAbs)
	}
}

func TestRenderVerificationScreenshots(t *testing.T) {
	dir := os.Getenv("BENCHVIEW_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set BENCHVIEW_SCREENSHOT_DIR to render visual verification screenshots")
	}
	makeSeries := func(rows []struct {
		name string
		ns   float64
		mbps float64
	}) []byte {
		var b strings.Builder
		b.WriteString("goos: darwin\ngoarch: arm64\npkg: example.com/bench\ncpu: Apple M3 Max\n")
		for _, r := range rows {
			for i := 0; i < 6; i++ {
				jitter := 1.0 + float64(i-2)*0.008
				b.WriteString("Benchmark")
				b.WriteString(r.name)
				b.WriteString("-16 1000 ")
				b.WriteString(strings.TrimSpace(compactFloat(r.ns * jitter)))
				b.WriteString(" ns/op ")
				b.WriteString(strings.TrimSpace(compactFloat(r.mbps / jitter)))
				b.WriteString(" MB/s\n")
			}
		}
		return []byte(b.String())
	}
	baseData := makeSeries([]struct {
		name string
		ns   float64
		mbps float64
	}{
		{"ParseJSON/size=4k", 1240, 320},
		{"TreeDiff/size=8k", 4820, 145},
		{"EncodeProto/mode=fast", 610, 510},
		{"HashTable/size=16k", 940, 410},
		{"RegexMatch/mode=dfa", 2150, 210},
	})
	candData := makeSeries([]struct {
		name string
		ns   float64
		mbps float64
	}{
		{"ParseJSON/size=4k", 812, 490},
		{"TreeDiff/size=8k", 5410, 129},
		{"EncodeProto/mode=fast", 488, 635},
		{"HashTable/size=16k", 945, 408},
		{"RegexMatch/mode=dfa", 1620, 278},
	})
	altData := makeSeries([]struct {
		name string
		ns   float64
		mbps float64
	}{
		{"ParseJSON/size=4k", 980, 405},
		{"TreeDiff/size=8k", 3920, 178},
		{"EncodeProto/mode=fast", 710, 438},
		{"HashTable/size=16k", 820, 470},
		{"RegexMatch/mode=dfa", 1890, 239},
	})

	render := func(filename string, view ui.Viewable, w, h float64, dark bool) {
		t.Helper()
		out := filepath.Join(dir, filename)
		bg := ui.ColorRGBA(0.98, 0.98, 0.99, 1)
		if dark {
			bg = ui.ColorRGBA(0.11, 0.11, 0.12, 1)
		}
		hosted := view.(ui.View).BackgroundColor(bg)
		if err := onBenchviewMain(func() error {
			_, err := ui.RenderHostingPNG(out, hosted, ui.RenderOptions{
				Width:  w,
				Height: h,
				Scale:  2,
				Dark:   dark,
			})
			return err
		}); err != nil {
			t.Fatalf("render %s: %v", filename, err)
		}
	}

	p2 := newBenchPresenter(newReportSession([]inputSpec{
		{Label: "baseline.txt", Data: baseData},
		{Label: "candidate.txt", Data: candData},
	}))
	render("benchview-after-dark-760.png", p2.render(), 1100, 760, true)
	render("benchview-after-light-760.png", p2.render(), 1100, 760, false)
	render("benchview-after-dark-1450.png", p2.render(), 1100, 1450, true)
	render("benchview-after-light-1450.png", p2.render(), 1100, 1450, false)
	render("benchview-after-options-light.png", p2.options(), 480, 540, false)

	p3 := newBenchPresenter(newReportSession([]inputSpec{
		{Label: "baseline.txt", Data: baseData},
		{Label: "candidate.txt", Data: candData},
		{Label: "alt-opt.txt", Data: altData},
	}))
	render("benchview-after-3way-dark.png", p3.render(), 1100, 1450, true)
}

func compactFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}
