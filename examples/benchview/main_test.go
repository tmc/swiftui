//go:build darwin && arm64

package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseInputsImplicitStdinOnly(t *testing.T) {
	inputs, err := parseInputs(nil, true)
	if err != nil {
		t.Fatalf("parseInputs: %v", err)
	}
	if len(inputs) != 1 {
		t.Fatalf("len(inputs) = %d, want 1", len(inputs))
	}
	if !inputs[0].Stream {
		t.Fatalf("inputs[0].Stream = false, want true")
	}
	if got, want := inputs[0].Label, "stdin"; got != want {
		t.Fatalf("inputs[0].Label = %q, want %q", got, want)
	}
}

func TestParseInputsImplicitStdinWithFiles(t *testing.T) {
	inputs, err := parseInputs([]string{"bench-old.txt", "bench-new.txt"}, true)
	if err != nil {
		t.Fatalf("parseInputs: %v", err)
	}
	if len(inputs) != 3 {
		t.Fatalf("len(inputs) = %d, want 3", len(inputs))
	}
	if got, want := inputs[0].Label, "bench-old.txt"; got != want {
		t.Fatalf("inputs[0].Label = %q, want %q", got, want)
	}
	if got, want := inputs[1].Label, "bench-new.txt"; got != want {
		t.Fatalf("inputs[1].Label = %q, want %q", got, want)
	}
	if !inputs[2].Stream {
		t.Fatalf("inputs[2].Stream = false, want true")
	}
}

func TestBuildComparisonMultipleInputs(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data:  []byte("goos: darwin\npkg: example\nBenchmarkFoo-8\t1\t100 ns/op\nBenchmarkBar-8\t1\t200 ns/op\n"),
		},
		{
			Label: "new",
			Data:  []byte("goos: darwin\npkg: example\nBenchmarkFoo-8\t1\t90 ns/op\nBenchmarkBar-8\t1\t210 ns/op\n"),
		},
		{
			Label: "trial",
			Data:  []byte("goos: darwin\npkg: example\nBenchmarkFoo-8\t1\t95 ns/op\nBenchmarkBar-8\t1\t205 ns/op\n"),
		},
	}

	view := buildComparison(inputs)
	if got, want := view.Inputs, 3; got != want {
		t.Fatalf("view.Inputs = %d, want %d", got, want)
	}
	if len(view.Tables) == 0 {
		t.Fatal("len(view.Tables) = 0, want > 0")
	}
	table := view.Tables[0]
	if got, want := len(table.Configs), 3; got != want {
		t.Fatalf("len(table.Configs) = %d, want %d", got, want)
	}
	if !table.HasComparisons {
		t.Fatal("table.HasComparisons = false, want true for baseline comparisons")
	}
	if len(table.Rows) == 0 {
		t.Fatal("len(table.Rows) = 0, want > 0")
	}
	if got, want := len(table.Rows[0].Cells), 3; got != want {
		t.Fatalf("len(table.Rows[0].Cells) = %d, want %d", got, want)
	}
	if got, want := view.Mode, "multi"; got != want {
		t.Fatalf("view.Mode = %q, want %q", got, want)
	}
	if got := table.Insight; got == "" {
		t.Fatal("table.Insight = empty, want non-empty")
	}
}

func TestBuildComparisonHighlightsAndMode(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkFast-8\t1\t100 ns/op\n" +
				"BenchmarkFast-8\t1\t101 ns/op\n" +
				"BenchmarkFast-8\t1\t99 ns/op\n" +
				"BenchmarkFast-8\t1\t100 ns/op\n" +
				"BenchmarkFast-8\t1\t101 ns/op\n" +
				"BenchmarkFast-8\t1\t99 ns/op\n" +
				"BenchmarkSlow-8\t1\t100 ns/op\n" +
				"BenchmarkSlow-8\t1\t101 ns/op\n" +
				"BenchmarkSlow-8\t1\t99 ns/op\n" +
				"BenchmarkSlow-8\t1\t100 ns/op\n" +
				"BenchmarkSlow-8\t1\t101 ns/op\n" +
				"BenchmarkSlow-8\t1\t99 ns/op\n"),
		},
		{
			Label: "new",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkFast-8\t1\t80 ns/op\n" +
				"BenchmarkFast-8\t1\t81 ns/op\n" +
				"BenchmarkFast-8\t1\t79 ns/op\n" +
				"BenchmarkFast-8\t1\t80 ns/op\n" +
				"BenchmarkFast-8\t1\t81 ns/op\n" +
				"BenchmarkFast-8\t1\t79 ns/op\n" +
				"BenchmarkSlow-8\t1\t140 ns/op\n" +
				"BenchmarkSlow-8\t1\t141 ns/op\n" +
				"BenchmarkSlow-8\t1\t139 ns/op\n" +
				"BenchmarkSlow-8\t1\t140 ns/op\n" +
				"BenchmarkSlow-8\t1\t141 ns/op\n" +
				"BenchmarkSlow-8\t1\t139 ns/op\n"),
		},
		{
			Label:  "stdin",
			Path:   "-",
			Stream: true,
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkFast-8\t1\t82 ns/op\n" +
				"BenchmarkSlow-8\t1\t138 ns/op\n"),
		},
	}

	view := buildComparison(inputs[:2])
	if got, want := view.Mode, "compare"; got != want {
		t.Fatalf("view.Mode = %q, want %q", got, want)
	}
	if len(view.Highlights) == 0 {
		t.Fatal("len(view.Highlights) = 0, want > 0")
	}
	table := view.Tables[0]
	if !table.HasComparisons {
		t.Fatal("table.HasComparisons = false, want true")
	}
	if got := table.Domain.MaxValue; got <= 0 {
		t.Fatalf("table.Domain.MaxValue = %f, want > 0", got)
	}
	if got := table.Domain.MaxDelta; got <= 0 {
		t.Fatalf("table.Domain.MaxDelta = %f, want > 0", got)
	}
	if got := table.Insight; got == "" {
		t.Fatal("table.Insight = empty, want non-empty")
	}

	streamView := buildComparison(inputs)
	if got, want := streamView.Mode, "stream-compare"; got != want {
		t.Fatalf("streamView.Mode = %q, want %q", got, want)
	}
	if !streamView.HasStreaming {
		t.Fatal("streamView.HasStreaming = false, want true")
	}
	if got, want := streamView.StreamingLabel, "stdin"; got != want {
		t.Fatalf("streamView.StreamingLabel = %q, want %q", got, want)
	}
	if got := streamView.LiveResults; got != 2 {
		t.Fatalf("streamView.LiveResults = %d, want 2", got)
	}
}

func TestMetricInsight(t *testing.T) {
	table := tableView{
		Metric:         "ns/op",
		Configs:        []string{"old", "new"},
		HasComparisons: true,
		Improved:       1,
		Regressed:      1,
		Rows: []rowView{
			{
				Name:      "BenchmarkFast",
				SpreadPct: 0.04,
				Cells: []valueCellView{
					{},
					{HasDelta: true, Change: 1, DeltaPct: -20.0},
				},
			},
			{
				Name:      "BenchmarkSlow",
				SpreadPct: 0.08,
				Cells: []valueCellView{
					{},
					{HasDelta: true, Change: -1, DeltaPct: 40.0},
				},
			},
		},
	}

	got := metricInsight(table)
	if got == "" {
		t.Fatal("metricInsight(table) = empty, want non-empty")
	}
	if want := "largest win Fast -20.00%"; !containsAll(got, "1 wins", "1 losses", want, "largest loss Slow +40.00%", "widest spread Slow 8.0% spread") {
		t.Fatalf("metricInsight(table) = %q, want required substrings", got)
	}
}

func TestSortTableRows(t *testing.T) {
	table := tableView{
		HasComparisons: true,
		Rows: []rowView{
			{Name: "steady", Change: 0, MaxDelta: 0.01, SpreadPct: 0.09},
			{Name: "small-win", Change: 1, MaxDelta: 0.10, SpreadPct: 0.02},
			{Name: "big-loss", Change: -1, MaxDelta: 0.35, SpreadPct: 0.01},
		},
	}

	sortTableRows(&table)

	got := []string{table.Rows[0].Name, table.Rows[1].Name, table.Rows[2].Name}
	want := []string{"big-loss", "small-win", "steady"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row order = %v, want %v", got, want)
		}
	}
}

func TestMetricSummaryTitleSingleInput(t *testing.T) {
	table := tableView{
		Configs:      []string{"stdin"},
		SummaryLabel: "median",
		Rows:         []rowView{{Name: "BenchmarkFoo"}, {Name: "BenchmarkBar"}},
	}

	if got, want := metricSummaryTitle(table), "2 rows with median and confidence interval"; got != want {
		t.Fatalf("metricSummaryTitle(table) = %q, want %q", got, want)
	}
}

func TestBenchmarkLabelParts(t *testing.T) {
	gotLabel, gotMeta := benchmarkLabelParts("BenchmarkMLXGenerate/model=Qwen3.5-4B-4bit/language=Python/Generation-16")
	if got, want := gotLabel, "Python Generation"; got != want {
		t.Fatalf("benchmarkLabelParts label = %q, want %q", got, want)
	}
	if got, want := gotMeta, "Qwen3.5-4B"; got != want {
		t.Fatalf("benchmarkLabelParts meta = %q, want %q", got, want)
	}
	if got, want := chartRowLabel("BenchmarkMLXGenerate/model=Qwen3.5-4B-4bit/language=Python/Generation-16"), "Py Gen (Qwen3.5-4B)"; got != want {
		t.Fatalf("chartRowLabel = %q, want %q", got, want)
	}
}

func TestBenchmarkLabelAttributeDisambiguation(t *testing.T) {
	cases := [][2]string{
		{"BenchmarkWork/n=10-8", "BenchmarkWork/n=1000-8"},
		{"BenchmarkWork/size=4k-8", "BenchmarkWork/size=8k-8"},
		{"BenchmarkAlpha/Parse-16", "BenchmarkBeta/Parse-16"},
	}
	for _, pair := range cases {
		a := chartRowLabel(pair[0])
		b := chartRowLabel(pair[1])
		if a == b {
			t.Errorf("chartRowLabel collision: %q and %q both -> %q", pair[0], pair[1], a)
		}
		if strings.Contains(a, " 8") || strings.Contains(a, " 16") || strings.Contains(b, " 8") || strings.Contains(b, " 16") {
			t.Errorf("leaked GOMAXPROCS suffix in labels: %q, %q", a, b)
		}
	}
	if _, meta := benchmarkLabelParts("BenchmarkWork/n=10-8"); meta != "n=10" {
		t.Fatalf("meta = %q, want %q", meta, "n=10")
	}
}

func TestFiniteCIBoundsUnderSixSamples(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkSmall-8\t1\t100 ns/op\n" +
				"BenchmarkSmall-8\t1\t110 ns/op\n" +
				"BenchmarkSmall-8\t1\t105 ns/op\n"),
		},
	}
	view := buildComparison(inputs)
	if len(view.Tables) != 1 {
		t.Fatalf("len(Tables) = %d, want 1", len(view.Tables))
	}
	table := view.Tables[0]
	if math.IsInf(table.Domain.MaxValue, 0) || math.IsNaN(table.Domain.MaxValue) || table.Domain.MaxValue <= 0 {
		t.Fatalf("Domain.MaxValue = %v, want finite > 0", table.Domain.MaxValue)
	}
	row := table.Rows[0]
	if row.SpreadPct != 0 {
		t.Fatalf("row.SpreadPct = %v, want 0 for non-finite CI", row.SpreadPct)
	}
	cell := row.Cells[0]
	if !isFinite(cell.Stat.Min) || !isFinite(cell.Stat.Max) || !isFinite(cell.Stat.Mean) {
		t.Fatalf("non-finite Stat: %+v", cell.Stat)
	}
	if cell.Range != "<6 samples" {
		t.Fatalf("cell.Range = %q, want %q", cell.Range, "<6 samples")
	}
	if cell.Warning == "" {
		t.Fatal("cell.Warning = empty, want warning for n<6 CI")
	}
	if table.Summary.Label != "" || len(table.Summary.Cells) != 0 {
		t.Fatalf("1-row table should omit geomean summary, got %+v", table.Summary)
	}
}

func TestZeroBaselineRegressionAndImprovement(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example\n" +
				"Unit B/s better=higher\n" +
				strings.Repeat("BenchmarkAlloc-8\t1\t0 B/op\t0 B/s\n", 6)),
		},
		{
			Label: "new",
			Data: []byte("goos: darwin\npkg: example\n" +
				"Unit B/s better=higher\n" +
				strings.Repeat("BenchmarkAlloc-8\t1\t16 B/op\t100 B/s\n", 6)),
		},
	}
	view := buildComparison(inputs)
	if len(view.Tables) != 2 {
		t.Fatalf("len(Tables) = %d, want 2", len(view.Tables))
	}
	byMetric := map[string]tableView{}
	for _, tbl := range view.Tables {
		byMetric[tbl.Metric] = tbl
	}
	bop := byMetric["B/op"]
	if got := bop.Rows[0].Cells[1].Change; got != -1 {
		t.Fatalf("0 -> 16 B/op Change = %d, want -1 (regression)", got)
	}
	if got := bop.Rows[0].Change; got != -1 {
		t.Fatalf("0 -> 16 B/op row Change = %d, want -1", got)
	}
	bps := byMetric["B/s"]
	if got := bps.Rows[0].Cells[1].Change; got != 1 {
		t.Fatalf("0 -> 100 B/s Change = %d, want 1 (improvement)", got)
	}
}

func TestMultiColumnSignificanceNotMaskedByInsignificantColumn(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "base",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkWork-8\t1\t100 ns/op\n" +
				"BenchmarkWork-8\t1\t101 ns/op\n" +
				"BenchmarkWork-8\t1\t99 ns/op\n" +
				"BenchmarkWork-8\t1\t100 ns/op\n" +
				"BenchmarkWork-8\t1\t101 ns/op\n" +
				"BenchmarkWork-8\t1\t99 ns/op\n"),
		},
		{
			Label: "sig-reg",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkWork-8\t1\t120 ns/op\n" +
				"BenchmarkWork-8\t1\t121 ns/op\n" +
				"BenchmarkWork-8\t1\t119 ns/op\n" +
				"BenchmarkWork-8\t1\t120 ns/op\n" +
				"BenchmarkWork-8\t1\t121 ns/op\n" +
				"BenchmarkWork-8\t1\t119 ns/op\n"),
		},
		{
			Label: "noisy-insig",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkWork-8\t1\t50 ns/op\n" +
				"BenchmarkWork-8\t1\t200 ns/op\n" +
				"BenchmarkWork-8\t1\t60 ns/op\n" +
				"BenchmarkWork-8\t1\t210 ns/op\n" +
				"BenchmarkWork-8\t1\t70 ns/op\n" +
				"BenchmarkWork-8\t1\t220 ns/op\n"),
		},
	}
	view := buildComparison(inputs)
	if len(view.Tables) != 1 || len(view.Tables[0].Rows) != 1 {
		t.Fatalf("unexpected tables: %+v", view.Tables)
	}
	row := view.Tables[0].Rows[0]
	if row.Cells[1].Change != -1 {
		t.Fatalf("col 1 Change = %d, want -1", row.Cells[1].Change)
	}
	if row.Cells[2].Change != 0 {
		t.Fatalf("col 2 Change = %d, want 0 (insignificant)", row.Cells[2].Change)
	}
	if row.Change != -1 {
		t.Fatalf("row.Change = %d, want -1 (must not be masked by col 2)", row.Change)
	}
	if len(view.Highlights) == 0 || view.Highlights[0].Config != "sig-reg" {
		t.Fatalf("expected highlight with Config=sig-reg, got %+v", view.Highlights)
	}
}

func TestHigherIsBetterGeomeanChange(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example\n" +
				"Unit B/s better=higher\n" +
				strings.Repeat("BenchmarkA-8\t1\t100 B/s\n", 6) +
				strings.Repeat("BenchmarkB-8\t1\t200 B/s\n", 6)),
		},
		{
			Label: "new",
			Data: []byte("goos: darwin\npkg: example\n" +
				"Unit B/s better=higher\n" +
				strings.Repeat("BenchmarkA-8\t1\t150 B/s\n", 6) +
				strings.Repeat("BenchmarkB-8\t1\t300 B/s\n", 6)),
		},
	}
	view := buildComparison(inputs)
	if len(view.Tables) != 1 {
		t.Fatalf("len(Tables) = %d, want 1", len(view.Tables))
	}
	summaryCell := view.Tables[0].Summary.Cells[1]
	if !summaryCell.HasDelta || summaryCell.Change != 1 {
		t.Fatalf("higher-is-better geomean cell = %+v, want HasDelta=true Change=1", summaryCell)
	}
}

func TestTextPreviewAndGroupTitleIncludeUnits(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example/foo\n" +
				"BenchmarkA-8\t1\t100 ns/op\t64 B/op\n"),
		},
	}
	opts := defaultAnalysisOptions()
	opts.Format = formatText
	view := buildComparisonWithOptions(inputs, opts)
	if !containsAll(view.Preview, "old sec/op", "old B/op") {
		t.Fatalf("TextPreview missing unit headers:\n%s", view.Preview)
	}
	if len(view.Tables) != 2 {
		t.Fatalf("len(Tables) = %d, want 2", len(view.Tables))
	}
	t0 := tableGroupTitle(view.Tables[0])
	t1 := tableGroupTitle(view.Tables[1])
	if t0 == t1 {
		t.Fatalf("tableGroupTitle collided across metrics: %q", t0)
	}
	if !strings.Contains(t0, view.Tables[0].Metric) || !strings.Contains(t1, view.Tables[1].Metric) {
		t.Fatalf("tableGroupTitle missing metric: %q, %q", t0, t1)
	}
}

func TestParseAnalysisOptionsValidation(t *testing.T) {
	cases := []struct {
		name                                             string
		filter, table, row, col, ignore, alpha, conf     string
	}{
		{name: "bad filter", filter: "(unclosed", alpha: "0.05", conf: "0.95"},
		{name: "bad table", table: "a:b:c", alpha: "0.05", conf: "0.95"},
		{name: "bad row", row: "a@(", alpha: "0.05", conf: "0.95"},
		{name: "bad col", col: "a@(", alpha: "0.05", conf: "0.95"},
		{name: "alpha > 1", alpha: "1.5", conf: "0.95"},
		{name: "alpha < 0", alpha: "-0.1", conf: "0.95"},
		{name: "confidence > 1", alpha: "0.05", conf: "2.0"},
		{name: "confidence < 0", alpha: "0.05", conf: "-0.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseAnalysisOptions(tc.filter, tc.table, tc.row, tc.col, tc.ignore, tc.alpha, tc.conf, formatDashboard); err == nil {
				t.Fatalf("parseAnalysisOptions(%s) succeeded, want error", tc.name)
			}
		})
	}
}

func TestParseInputsEdgeCases(t *testing.T) {
	// Existing file containing '=' should not be split as label=path.
	dir := t.TempDir()
	eqFile := filepath.Join(dir, "run=1.txt")
	if err := os.WriteFile(eqFile, []byte("BenchmarkX-8 1 10 ns/op\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inputs, err := parseInputs([]string{eqFile}, false)
	if err != nil {
		t.Fatalf("parseInputs(file with '='): %v", err)
	}
	if inputs[0].Path != eqFile || inputs[0].Label != "run=1.txt" {
		t.Fatalf("got %+v, want Path=%q Label=%q", inputs[0], eqFile, "run=1.txt")
	}

	// Explicit '-' without piped stdin should be rejected.
	if _, err := parseInputs([]string{"-"}, false); err == nil {
		t.Fatal("parseInputs('-', stdinPiped=false) succeeded, want error")
	}
	if _, err := parseInputs([]string{"live=-"}, false); err == nil {
		t.Fatal("parseInputs('live=-', stdinPiped=false) succeeded, want error")
	}
}

func TestValueColumnWidthForFewConfigs(t *testing.T) {
	if w := valueColumnWidth(2); w < 156 || w > 180 {
		t.Fatalf("valueColumnWidth(2) = %v, want in [156, 180]", w)
	}
	if w := valueColumnWidth(3); w < 156 || w > 180 {
		t.Fatalf("valueColumnWidth(3) = %v, want in [156, 180]", w)
	}
}

func TestCompactTableTitle(t *testing.T) {
	title := ".config=goos=darwin goarch=arm64 pkg=github.com/tmc/mlx-go-lm/benchmarks/perfdelta cpu=Apple-M4-Max"
	if got, want := compactTableTitle(title), "perfdelta • Apple-M4-Max"; got != want {
		t.Fatalf("compactTableTitle = %q, want %q", got, want)
	}
}

func TestBuildComparisonWithProjectionAndFilter(t *testing.T) {
	inputs := []inputSpec{
		{
			Label: "old",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkFoo/size=4k-8\t1\t100 ns/op\n" +
				"BenchmarkFoo/size=8k-8\t1\t200 ns/op\n"),
		},
		{
			Label: "new",
			Data: []byte("goos: darwin\npkg: example\n" +
				"BenchmarkFoo/size=4k-8\t1\t90 ns/op\n" +
				"BenchmarkFoo/size=8k-8\t1\t210 ns/op\n"),
		},
	}

	opts := defaultAnalysisOptions()
	opts.Row = "/size"
	opts.Filter = "/size:4k"
	view := buildComparisonWithOptions(inputs, opts)
	if view.Error != "" {
		t.Fatalf("view.Error = %q, want empty", view.Error)
	}
	if got, want := len(view.Tables), 1; got != want {
		t.Fatalf("len(view.Tables) = %d, want %d", got, want)
	}
	if got, want := len(view.Tables[0].Rows), 1; got != want {
		t.Fatalf("len(view.Tables[0].Rows) = %d, want %d", got, want)
	}
	if got, want := view.Tables[0].Rows[0].Name, "4k"; got != want {
		t.Fatalf("row name = %q, want %q", got, want)
	}
}

func TestNextStreamRefresh(t *testing.T) {
	tests := []struct {
		results int
		want    int
	}{
		{results: 0, want: 1},
		{results: 1, want: 2},
		{results: 2, want: 3},
		{results: 3, want: 4},
		{results: 4, want: 8},
		{results: 8, want: 12},
	}
	for _, tt := range tests {
		if got := nextStreamRefresh(tt.results); got != tt.want {
			t.Fatalf("nextStreamRefresh(%d) = %d, want %d", tt.results, got, tt.want)
		}
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}
