//go:build darwin && arm64

package main

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/perf/benchmath"
	"golang.org/x/perf/benchproc"
	"golang.org/x/perf/benchunit"
)

type tableView struct {
	Title          string
	TableKey       string
	Metric         string
	SummaryLabel   string
	Configs        []string
	HasComparisons bool
	Compared       int
	Improved       int
	Regressed      int
	Unchanged      int
	Insight        string
	Domain         metricDomain
	Rows           []rowView
	Summary        summaryRowView
	WarningCount   int
	WarningPreview string
}

type rowView struct {
	Name      string
	Cells     []valueCellView
	SpreadPct float64
	MaxDelta  float64
	Change    int
	Warning   string
}

type valueCellView struct {
	Value    string
	Range    string
	Stat     metricStat
	Delta    string
	DeltaPct float64
	Note     string
	Change   int
	Warning  string
	HasValue bool
	HasDelta bool
}

type metricStat struct {
	Min  float64
	Mean float64
	Max  float64
	OK   bool
}

type metricDomain struct {
	MaxValue float64
	MaxDelta float64
}

type summaryRowView struct {
	Label string
	Cells []summaryCellView
}

type summaryCellView struct {
	Value    string
	Delta    string
	Change   int
	Warning  string
	HasValue bool
	HasDelta bool
}

type highlightView struct {
	Title     string
	Metric    string
	Benchmark string
	Config    string
	Detail    string
	Change    int
}

type rowHighlight struct {
	Valid     bool
	Metric    string
	Benchmark string
	Config    string
	Detail    string
	Value     float64
	Change    int
}

type comparisonView struct {
	Tables         []tableView
	Inputs         int
	Rows           int
	Compared       int
	Improved       int
	Regressed      int
	Unchanged      int
	LiveResults    int
	Mode           string
	HasStreaming   bool
	StreamingLabel string
	Highlights     []highlightView
	Warnings       []string
	Error          string
	Options        analysisOptions
	Preview        string
}

type displayPrefs struct {
	ShowSummaryCards bool
	ShowChangeBar    bool
	ShowHighlights   bool
	ShowAbsolute     bool
	ShowDelta        bool
	ShowRows         bool
	ShowInsights     bool
	CompactRows      bool
	RowLimit         int
}

func buildComparison(inputs []inputSpec) comparisonView {
	return buildComparisonWithOptions(inputs, defaultAnalysisOptions())
}

func buildComparisonWithOptions(inputs []inputSpec, opts analysisOptions) comparisonView {
	view := comparisonView{
		Inputs:  len(inputs),
		Mode:    comparisonMode(inputs),
		Options: opts,
	}
	for _, input := range inputs {
		if input.Stream {
			view.HasStreaming = true
			view.StreamingLabel = input.Label
			break
		}
	}
	tables, warnings, err := loadAnalysisTables(inputs, opts)
	view.Warnings = warnings
	if err != nil {
		view.Error = err.Error()
		return view
	}
	switch opts.Format {
	case formatText:
		view.Preview = tables.TextPreview()
	case formatCSV:
		view.Preview = tables.CSVPreview()
	}
	var bestWin, bestLoss, noisiest rowHighlight
	for tableIndex, table := range tables.Tables {
		tableKey := tables.Keys[tableIndex]
		title := tableLabel(tableKey)
		tv := tableView{
			Title:          title,
			TableKey:       tableKey.String(),
			Metric:         table.Unit,
			SummaryLabel:   table.Assumption.SummaryLabel(),
			Configs:        make([]string, len(table.Cols)),
			HasComparisons: len(table.Cols) > 1,
		}
		for i, col := range table.Cols {
			tv.Configs[i] = keyLabel(col, fmt.Sprintf("col%d", i+1))
		}
		better := table.Opts.Units.GetBetter(table.Unit)
		for _, row := range table.Rows {
			scaler := table.rowScaler(row)
			rv := rowView{
				Name:  keyLabel(row, row.StringValues()),
				Cells: make([]valueCellView, len(table.Cols)),
			}
			rowBetter := 0.0
			rowWarningParts := make([]string, 0, 1)
			for i, col := range table.Cols {
				cell, ok := table.Cells[analysisCellKey{Row: row, Col: col}]
				if !ok {
					continue
				}
				lo, center, hi, finiteCI, statOK := finiteSummaryBounds(cell.Summary)
				rangeLabel := cell.Summary.PctRangeString()
				if !finiteCI {
					if cell.Sample != nil && len(cell.Sample.Values) < 6 {
						rangeLabel = "<6 samples"
					} else {
						rangeLabel = "n/a"
					}
				}
				warning := joinWarnings(cell.Sample.Warnings, cell.Summary.Warnings, cell.Comparison.Warnings)
				if !finiteCI && warning == "" {
					warning = "need >= 6 samples for finite confidence interval"
				}
				cv := valueCellView{
					HasValue: true,
					Value:    scaler.Format(cell.Summary.Center),
					Range:    rangeLabel,
					Stat: metricStat{
						Min:  lo,
						Mean: center,
						Max:  hi,
						OK:   statOK,
					},
					Warning: warning,
				}
				if cv.Warning != "" {
					rowWarningParts = append(rowWarningParts, cv.Warning)
					tv.WarningCount++
					if tv.WarningPreview == "" {
						tv.WarningPreview = cv.Warning
					}
				}
				if statOK {
					tv.Domain.MaxValue = math.Max(tv.Domain.MaxValue, hi)
				}
				if spreadPct := summarySpread(cell.Summary); spreadPct > rv.SpreadPct {
					rv.SpreadPct = spreadPct
				}
				if cell.Baseline != nil {
					cv.HasDelta = true
					baseCenter := cell.Baseline.Summary.Center
					cv.Delta = cell.Comparison.FormatDelta(baseCenter, cell.Summary.Center)
					cv.Note = cell.Comparison.String()
					if baseCenter != 0 && isFinite(baseCenter) && isFinite(cell.Summary.Center) {
						cv.DeltaPct = ((cell.Summary.Center / baseCenter) - 1) * 100
						tv.Domain.MaxDelta = math.Max(tv.Domain.MaxDelta, math.Abs(cv.DeltaPct))
						rv.MaxDelta = math.Max(rv.MaxDelta, math.Abs(cv.DeltaPct))
					}
					cv.Change = comparisonChange(better, cell.Comparison, baseCenter, cell.Summary.Center, cv.DeltaPct, cv.Delta)
					tv.Compared++
					view.Compared++
					switch cv.Change {
					case 1:
						tv.Improved++
						view.Improved++
					case -1:
						tv.Regressed++
						view.Regressed++
					default:
						tv.Unchanged++
						view.Unchanged++
					}
					if cv.Change != 0 {
						mag := math.Abs(cv.DeltaPct)
						if rv.Change == 0 || mag > rowBetter {
							rowBetter = mag
							rv.Change = cv.Change
						}
					}
					highlightDetail := formatDeltaPercent(cv.DeltaPct)
					if baseCenter == 0 && cell.Summary.Center != 0 {
						highlightDetail = fmt.Sprintf("0 -> %s", cv.Value)
					}
					if cv.Change == 1 && (!bestWin.Valid || math.Abs(cv.DeltaPct) > bestWin.Value) {
						bestWin = rowHighlight{
							Valid:     true,
							Metric:    table.Unit,
							Benchmark: rv.Name,
							Config:    tv.Configs[i],
							Detail:    highlightDetail,
							Value:     math.Abs(cv.DeltaPct),
							Change:    1,
						}
					}
					if cv.Change == -1 && (!bestLoss.Valid || math.Abs(cv.DeltaPct) > bestLoss.Value) {
						bestLoss = rowHighlight{
							Valid:     true,
							Metric:    table.Unit,
							Benchmark: rv.Name,
							Config:    tv.Configs[i],
							Detail:    highlightDetail,
							Value:     math.Abs(cv.DeltaPct),
							Change:    -1,
						}
					}
				}
				rv.Cells[i] = cv
			}
			rv.Warning = strings.Join(uniqueStrings(rowWarningParts), " • ")
			tv.Rows = append(tv.Rows, rv)
			view.Rows++
			if rv.SpreadPct > 0 && (!noisiest.Valid || rv.SpreadPct > noisiest.Value) {
				noisiest = rowHighlight{
					Valid:     true,
					Metric:    table.Unit,
					Benchmark: rv.Name,
					Detail:    fmt.Sprintf("%s spread", formatPercent(rv.SpreadPct)),
					Value:     rv.SpreadPct,
				}
			}
		}
		if len(table.Rows) > 1 {
			tv.Summary = summaryRowView{
				Label: table.SummaryLabel,
				Cells: make([]summaryCellView, len(table.Cols)),
			}
			summaryScale := summaryScaler(table)
			for i, col := range table.Cols {
				summary := table.Summary[col]
				if summary == nil {
					continue
				}
				cell := summaryCellView{
					Warning: joinWarnings(summary.Warnings),
				}
				if summary.HasSummary {
					cell.HasValue = true
					cell.Value = summaryScale.Format(summary.Summary)
				}
				if i > 0 && summary.HasRatio {
					ratioDelta := (summary.Ratio - 1) * 100
					cell.HasDelta = true
					cell.Delta = fmt.Sprintf("%+.2f%%", ratioDelta)
					if better != 0 && ratioDelta != 0 {
						if ratioDelta*float64(better) > 0 {
							cell.Change = 1
						} else {
							cell.Change = -1
						}
					}
				}
				if cell.Warning != "" {
					tv.WarningCount++
					if tv.WarningPreview == "" {
						tv.WarningPreview = cell.Warning
					}
				}
				tv.Summary.Cells[i] = cell
			}
		}
		if len(tv.Rows) > 0 {
			sortTableRows(&tv)
			tv.Insight = metricInsight(tv)
			view.Tables = append(view.Tables, tv)
		}
	}

	if bestWin.Valid {
		view.Highlights = append(view.Highlights, highlightView{
			Title:     "Biggest Win",
			Metric:    bestWin.Metric,
			Benchmark: bestWin.Benchmark,
			Config:    bestWin.Config,
			Detail:    bestWin.Detail,
			Change:    bestWin.Change,
		})
	}
	if bestLoss.Valid {
		view.Highlights = append(view.Highlights, highlightView{
			Title:     "Biggest Loss",
			Metric:    bestLoss.Metric,
			Benchmark: bestLoss.Benchmark,
			Config:    bestLoss.Config,
			Detail:    bestLoss.Detail,
			Change:    bestLoss.Change,
		})
	}
	if noisiest.Valid {
		view.Highlights = append(view.Highlights, highlightView{
			Title:     "Widest Spread",
			Metric:    noisiest.Metric,
			Benchmark: noisiest.Benchmark,
			Detail:    noisiest.Detail,
			Change:    0,
		})
	}

	for _, input := range inputs {
		if input.Stream {
			view.LiveResults = countBenchmarkLines(input.Data)
			break
		}
	}
	return view
}

func metricSummaryTitle(table tableView) string {
	if len(table.Configs) == 1 {
		return fmt.Sprintf("%d rows with %s and confidence interval", len(table.Rows), table.SummaryLabel)
	}
	if !table.HasComparisons {
		return fmt.Sprintf("%d inputs compared side by side", len(table.Configs))
	}
	return fmt.Sprintf("%d comparisons against baseline across %d inputs", table.Compared, len(table.Configs))
}

func metricInsight(table tableView) string {
	if table.HasComparisons {
		parts := []string{
			fmt.Sprintf("%d wins", table.Improved),
			fmt.Sprintf("%d losses", table.Regressed),
		}
		if highlight := tableTopDelta(table, 1); highlight.Valid {
			parts = append(parts, fmt.Sprintf("largest win %s %s", chartRowLabel(highlight.Benchmark), highlight.Detail))
		}
		if highlight := tableTopDelta(table, -1); highlight.Valid {
			parts = append(parts, fmt.Sprintf("largest loss %s %s", chartRowLabel(highlight.Benchmark), highlight.Detail))
		}
		if widest := tableWidestSpread(table); widest.Valid {
			parts = append(parts, fmt.Sprintf("widest spread %s %s", chartRowLabel(widest.Benchmark), widest.Detail))
		}
		if table.WarningCount > 0 {
			parts = append(parts, fmt.Sprintf("%d warnings", table.WarningCount))
		}
		return strings.Join(parts, " • ")
	}
	if widest := tableWidestSpread(table); widest.Valid {
		return fmt.Sprintf("%d configs side by side; widest spread %s %s", len(table.Configs), chartRowLabel(widest.Benchmark), widest.Detail)
	}
	return fmt.Sprintf("%d configs side by side", len(table.Configs))
}

func modeSummary(view comparisonView) string {
	switch view.Mode {
	case "single":
		return "Single input: summary and confidence interval."
	case "single-live":
		return fmt.Sprintf("Streaming single input on %s.", view.StreamingLabel)
	case "compare":
		return "Two-input compare against the first column baseline."
	case "stream-compare":
		return fmt.Sprintf("Streaming comparison on %s.", view.StreamingLabel)
	default:
		return "Multi-input comparison against the first column baseline."
	}
}

func comparisonMode(inputs []inputSpec) string {
	streaming := false
	for _, input := range inputs {
		if input.Stream {
			streaming = true
			break
		}
	}
	switch {
	case len(inputs) <= 1 && streaming:
		return "single-live"
	case len(inputs) <= 1:
		return "single"
	case streaming:
		return "stream-compare"
	case len(inputs) == 2:
		return "compare"
	default:
		return "multi"
	}
}

func tableGroupTitle(table tableView) string {
	if table.Title != "" {
		title := compactTableTitle(table.Title)
		if table.Metric != "" && !strings.Contains(title, table.Metric) {
			return title + " • " + table.Metric
		}
		return title
	}
	return table.Metric
}

func metricSubtitle(table tableView) string {
	parts := []string{table.SummaryLabel, table.Metric}
	if table.WarningCount > 0 {
		parts = append(parts, fmt.Sprintf("%d warn", table.WarningCount))
	}
	return strings.Join(parts, " • ")
}

func summaryScaler(table *analysisTable) benchunit.Scaler {
	values := make([]float64, 0, len(table.Cols))
	for _, col := range table.Cols {
		summary := table.Summary[col]
		if summary != nil && summary.HasSummary {
			values = append(values, summary.Summary)
		}
	}
	return benchunit.CommonScale(values, benchunit.ClassOf(table.Unit))
}

func keyLabel(key benchproc.Key, fallback string) string {
	label := key.StringValues()
	if label != "" {
		return label
	}
	if fallback != "" {
		return fallback
	}
	return "value"
}

func tableLabel(key benchproc.Key) string {
	lines := keyLines(key, false)
	if len(lines) == 0 {
		return key.Get(key.Projection().FlattenedFields()[len(key.Projection().FlattenedFields())-1])
	}
	return strings.Join(lines, " • ")
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func finiteSummaryBounds(summary benchmath.Summary) (lo, center, hi float64, finiteCI, ok bool) {
	if !isFinite(summary.Center) {
		return 0, 0, 0, false, false
	}
	center = summary.Center
	lo = summary.Lo
	hi = summary.Hi
	finiteCI = isFinite(lo) && isFinite(hi)
	if !isFinite(lo) {
		lo = center
	}
	if !isFinite(hi) {
		hi = center
	}
	return lo, center, hi, finiteCI, true
}

func summarySpread(summary benchmath.Summary) float64 {
	if summary.Center == 0 || !isFinite(summary.Center) || !isFinite(summary.Lo) || !isFinite(summary.Hi) {
		return 0
	}
	spread := math.Max(summary.Hi/summary.Center-1, 1-summary.Lo/summary.Center)
	if !isFinite(spread) || spread < 0 {
		return 0
	}
	return spread
}

func comparisonChange(better int, cmp benchmath.Comparison, baseCenter, curCenter, deltaPct float64, deltaLabel string) int {
	if deltaLabel == "~" || better == 0 || cmp.P > cmp.Alpha {
		return 0
	}
	if baseCenter == 0 {
		if !isFinite(curCenter) || curCenter == 0 {
			return 0
		}
		if curCenter*float64(better) > 0 {
			return 1
		}
		return -1
	}
	if deltaLabel == "?" || deltaPct == 0 {
		return 0
	}
	if deltaPct*float64(better) > 0 {
		return 1
	}
	return -1
}

func joinWarnings(groups ...[]error) string {
	parts := make([]string, 0, 4)
	for _, group := range groups {
		for _, err := range group {
			if err == nil {
				continue
			}
			parts = append(parts, err.Error())
		}
	}
	return strings.Join(uniqueStrings(parts), "; ")
}

func uniqueStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func changeFromDeltaLabel(delta string) int {
	switch {
	case strings.HasPrefix(delta, "-"):
		return 1
	case strings.HasPrefix(delta, "+"):
		return -1
	default:
		return 0
	}
}

func shouldShowCharts(table tableView) bool {
	if len(table.Rows) == 0 {
		return false
	}
	limit := 6
	if len(table.Configs) == 1 {
		limit = 8
	}
	return len(table.Rows) <= limit
}

func chartRowLabel(name string) string {
	label, meta := benchmarkLabelParts(name)
	label = abbreviateBenchmarkLabel(label)
	if meta == "" {
		return label
	}
	return label + " (" + meta + ")"
}

func benchmarkLabelParts(name string) (string, string) {
	raw := strings.TrimPrefix(name, "Benchmark")
	if raw == "" {
		return name, ""
	}
	raw = trimBenchmarkSuffix(raw)
	parts := strings.Split(raw, "/")
	base := parts[0]
	attrs := make(map[string]string)
	attrOrder := make([]string, 0, len(parts))
	segments := make([]string, 0, len(parts))
	for _, part := range parts[1:] {
		if key, value, ok := strings.Cut(part, "="); ok {
			if _, exists := attrs[key]; !exists {
				attrOrder = append(attrOrder, key)
			}
			attrs[key] = value
			continue
		}
		segments = append(segments, part)
	}
	baseLabel := cleanBenchmarkSegment(base, false)
	op := baseLabel
	if len(segments) > 0 {
		op = cleanBenchmarkSegment(segments[len(segments)-1], false)
	}
	titleParts := make([]string, 0, 2)
	if language := shortLanguage(attrs["language"]); language != "" {
		titleParts = append(titleParts, language)
	}
	if op != "" {
		titleParts = append(titleParts, op)
	}
	title := strings.Join(titleParts, " ")
	if title == "" {
		title = baseLabel
	}
	meta := make([]string, 0, 4)
	usedAttr := map[string]bool{"language": true}
	for _, key := range []string{"model", "size", "mode"} {
		if value := attrs[key]; value != "" {
			meta = append(meta, compactAttrValue(key, value))
			usedAttr[key] = true
		}
	}
	for _, key := range attrOrder {
		if usedAttr[key] {
			continue
		}
		if value := attrs[key]; value != "" {
			meta = append(meta, key+"="+value)
		}
	}
	if len(segments) > 0 && attrs["language"] == "" && baseLabel != "" && baseLabel != op {
		meta = append(meta, baseLabel)
	}
	if len(segments) > 1 {
		for _, segment := range segments[:len(segments)-1] {
			meta = append(meta, cleanBenchmarkSegment(segment, false))
		}
	}
	return title, strings.Join(meta, " • ")
}

func abbreviateBenchmarkLabel(label string) string {
	replacer := strings.NewReplacer(
		"Python", "Py",
		"Generation", "Gen",
	)
	return replacer.Replace(label)
}

func compactTableTitle(title string) string {
	parts := strings.Split(title, " • ")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, ".config="):
			config := strings.TrimPrefix(part, ".config=")
			for _, field := range strings.Fields(config) {
				switch {
				case strings.HasPrefix(field, "pkg="):
					out = append(out, filepath.Base(strings.TrimPrefix(field, "pkg=")))
				case strings.HasPrefix(field, "cpu="):
					out = append(out, strings.TrimPrefix(field, "cpu="))
				case strings.HasPrefix(field, "goos="), strings.HasPrefix(field, "goarch="):
				default:
					out = append(out, field)
				}
			}
		case strings.HasPrefix(part, "pkg="):
			out = append(out, filepath.Base(strings.TrimPrefix(part, "pkg=")))
		case strings.HasPrefix(part, "cpu="):
			out = append(out, strings.TrimPrefix(part, "cpu="))
		case strings.HasPrefix(part, "goos="), strings.HasPrefix(part, "goarch="):
		default:
			out = append(out, part)
		}
	}
	out = uniqueStrings(out)
	if len(out) == 0 {
		return title
	}
	return strings.Join(out, " • ")
}

func trimBenchmarkSuffix(name string) string {
	if i := strings.LastIndex(name, "-"); i > 0 && name[i-1] != '=' && name[i-1] != '/' && allDigits(name[i+1:]) {
		return name[:i]
	}
	return name
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func cleanBenchmarkSegment(segment string, short bool) string {
	segment = strings.ReplaceAll(segment, "-", " ")
	segment = strings.ReplaceAll(segment, "_", " ")
	segment = strings.TrimSpace(segment)
	if !short {
		return segment
	}
	return abbreviateBenchmarkLabel(segment)
}

func shortLanguage(value string) string {
	switch value {
	case "Go", "Python":
		return value
	default:
		return value
	}
}

func compactAttrValue(key, value string) string {
	switch key {
	case "model":
		return strings.TrimSuffix(value, "-4bit")
	default:
		return value
	}
}

func shouldAnnotateDelta(table tableView, cell valueCellView) bool {
	if cell.DeltaPct == 0 || table.Domain.MaxDelta == 0 {
		return false
	}
	if cell.Change != 0 && math.Abs(cell.DeltaPct) >= table.Domain.MaxDelta*0.6 {
		return true
	}
	return math.Abs(cell.DeltaPct) >= table.Domain.MaxDelta*0.9
}

func tableTopDelta(table tableView, change int) rowHighlight {
	var best rowHighlight
	for _, row := range table.Rows {
		for i, cell := range row.Cells {
			if !cell.HasDelta || cell.Change != change {
				continue
			}
			value := math.Abs(cell.DeltaPct)
			if !best.Valid || value > best.Value {
				best = rowHighlight{
					Valid:     true,
					Metric:    table.Metric,
					Benchmark: row.Name,
					Config:    table.Configs[i],
					Detail:    formatDeltaPercent(cell.DeltaPct),
					Value:     value,
					Change:    change,
				}
			}
		}
	}
	return best
}

func tableWidestSpread(table tableView) rowHighlight {
	var widest rowHighlight
	for _, row := range table.Rows {
		if row.SpreadPct <= 0 {
			continue
		}
		if !widest.Valid || row.SpreadPct > widest.Value {
			widest = rowHighlight{
				Valid:     true,
				Metric:    table.Metric,
				Benchmark: row.Name,
				Detail:    fmt.Sprintf("%s spread", formatPercent(row.SpreadPct)),
				Value:     row.SpreadPct,
			}
		}
	}
	return widest
}

func sortTableRows(table *tableView) {
	sort.SliceStable(table.Rows, func(i, j int) bool {
		a := table.Rows[i]
		b := table.Rows[j]
		if table.HasComparisons {
			aSig := a.Change != 0
			bSig := b.Change != 0
			if aSig != bSig {
				return aSig
			}
			aDelta := a.MaxDelta
			bDelta := b.MaxDelta
			if aDelta != bDelta {
				return aDelta > bDelta
			}
		}
		if a.SpreadPct != b.SpreadPct {
			return a.SpreadPct > b.SpreadPct
		}
		return a.Name < b.Name
	})
}

func formatPercent(value float64) string {
	return fmt.Sprintf("%.1f%%", value*100)
}

func formatDeltaPercent(value float64) string {
	return fmt.Sprintf("%+.2f%%", value)
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func formatConfidence(v float64) string {
	return fmt.Sprintf("%.0f%%", v*100)
}

func formatIndex(format string) int {
	switch format {
	case formatText:
		return 1
	case formatCSV:
		return 2
	default:
		return 0
	}
}

func formatFromIndex(index int) string {
	switch index {
	case 1:
		return formatText
	case 2:
		return formatCSV
	default:
		return formatDashboard
	}
}

func clampIndex(v, n int) int {
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

func parseAnalysisOptions(filter, table, row, col, ignore, alpha, confidence, format string) (analysisOptions, error) {
	opts := defaultAnalysisOptions()
	if strings.TrimSpace(filter) != "" {
		opts.Filter = strings.TrimSpace(filter)
	}
	if strings.TrimSpace(table) != "" {
		opts.Table = strings.TrimSpace(table)
	}
	if strings.TrimSpace(row) != "" {
		opts.Row = strings.TrimSpace(row)
	}
	if strings.TrimSpace(col) != "" {
		opts.Col = strings.TrimSpace(col)
	}
	opts.Ignore = strings.TrimSpace(ignore)
	if strings.TrimSpace(alpha) != "" {
		v, err := strconv.ParseFloat(strings.TrimSpace(alpha), 64)
		if err != nil {
			return analysisOptions{}, fmt.Errorf("invalid alpha: %w", err)
		}
		opts.Alpha = v
	}
	if strings.TrimSpace(confidence) != "" {
		v, err := strconv.ParseFloat(strings.TrimSpace(confidence), 64)
		if err != nil {
			return analysisOptions{}, fmt.Errorf("invalid confidence: %w", err)
		}
		opts.Confidence = v
	}
	opts.Format = format
	if err := validateAnalysisOptions(opts); err != nil {
		return analysisOptions{}, err
	}
	return opts, nil
}

func benchviewWidth(n int) float64 {
	width := 620 + 140*n
	if width < 920 {
		return 920
	}
	if width > 1600 {
		return 1600
	}
	return float64(width)
}

func shouldAnnotateSingleInput(table tableView, index int) bool {
	if len(table.Rows) <= 4 {
		return true
	}
	return index < 3
}

func changeColor(change int) (float64, float64, float64) {
	switch change {
	case 1:
		return 0.10, 0.54, 0.24
	case -1:
		return 0.82, 0.34, 0.08
	default:
		return 0.46, 0.50, 0.58
	}
}

func rowTint(table tableView, row rowView) float64 {
	if !table.HasComparisons {
		return 0.03
	}
	switch row.Change {
	case 1, -1:
		return 0.08
	default:
		return 0.04
	}
}

func valueColumnWidth(n int) float64 {
	switch {
	case n >= 6:
		return 112
	case n >= 4:
		return 132
	case n == 3:
		return 156
	default:
		return 172
	}
}

func onOffLabel(v bool) string {
	if v {
		return "On"
	}
	return "Off"
}
