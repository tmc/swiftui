//go:build darwin && arm64

package main

import (
	"fmt"
	"io"
	"math"
	"strconv"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

type benchPresenter struct {
	report      *reportSession
	sources     string
	stream      string
	progress    *ui.State[streamProgress]
	results     *ui.State[int]
	version     *ui.State[uint64]
	draft       [7]*ui.State[string]
	format      *ui.State[int]
	optionErr   *ui.State[string]
	optionsOpen *ui.State[bool]
	display     [8]*ui.State[bool]
	rowLimit    *ui.State[int]
}

type streamProgress struct {
	status string
	err    string
}

var optionLabels = [...]string{"Filter", "Table", "Row", "Col", "Ignore", "Alpha", "Confidence"}
var displayLabels = [...]string{"Summary", "Change", "Highlights", "Insights", "Absolute", "Delta", "Rows", "Compact"}

func newBenchPresenter(report *reportSession) *benchPresenter {
	inputs := report.inputs
	p := &benchPresenter{
		report: report, sources: summarizeInputs(inputs), stream: streamLabel(inputs),
		progress: ui.NewState(streamProgress{status: initialStatus(inputs)}), results: ui.NewState(0),
		version: ui.NewState(uint64(0)), format: ui.NewState(0),
		optionErr: ui.NewState(""), optionsOpen: ui.NewState(false), rowLimit: ui.NewState(8),
	}
	for i := range p.draft {
		p.draft[i] = ui.NewState("")
	}
	for i := range p.display {
		// Default CompactRows (index 7) to false so subtitles, spread, and warnings are visible.
		p.display[i] = ui.NewState(i != 7)
	}
	p.setDraft(defaultAnalysisOptions())
	if index := findStreamInput(inputs); index >= 0 {
		p.results.Set(countBenchmarkLines(inputs[index].Data))
	}
	return p
}

func runBackend(report *reportSession, stdin io.Reader) error {
	p := newBenchPresenter(report)
	if findStreamInput(report.inputs) >= 0 {
		go report.stream(stdin, p.results.Set, p.refreshStream)
	}
	return ui.Run(ui.App{Windows: []ui.WindowConfig{{
		ID: "benchview", Title: "Benchview",
		Width: benchviewWidth(len(report.inputs)), Height: 760, Render: p.render,
	}}})
}

func (p *benchPresenter) refreshStream(status string, err error) {
	update := streamProgress{status: status}
	if err != nil {
		update.err = err.Error()
	}
	p.progress.Set(update)
	p.refresh()
}

func (p *benchPresenter) refresh() {
	p.version.Update(func(v uint64) uint64 { return v + 1 })
}

func (p *benchPresenter) reload() {
	err := p.report.reload()
	p.progress.Update(func(state streamProgress) streamProgress {
		state.status = "Reloaded"
		state.err = ""
		if err != nil {
			state.status = fmt.Sprintf("reload error: %v", err)
			state.err = err.Error()
		}
		return state
	})
	if err == nil {
		p.refresh()
	}
}

func (p *benchPresenter) setDraft(opts analysisOptions) {
	fields := [...]string{opts.Filter, opts.Table, opts.Row, opts.Col, opts.Ignore, trimFloat(opts.Alpha), trimFloat(opts.Confidence)}
	for i, value := range fields {
		p.draft[i].Set(value)
	}
	p.format.Set(formatIndex(opts.Format))
}

func (p *benchPresenter) apply() {
	d := p.draft
	opts, err := parseAnalysisOptions(d[0].Get(), d[1].Get(), d[2].Get(), d[3].Get(), d[4].Get(), d[5].Get(), d[6].Get(), formatFromIndex(p.format.Get()))
	if err != nil {
		p.optionErr.Set(err.Error())
		return
	}
	p.optionErr.Set("")
	p.report.apply(opts)
	p.refresh()
}

func (p *benchPresenter) defaults() {
	opts := defaultAnalysisOptions()
	p.setDraft(opts)
	p.optionErr.Set("")
	p.report.apply(opts)
	p.refresh()
}

func (p *benchPresenter) displayPrefs() displayPrefs {
	return displayPrefs{
		ShowSummaryCards: p.display[0].Get(),
		ShowChangeBar:    p.display[1].Get(),
		ShowHighlights:   p.display[2].Get(),
		ShowInsights:     p.display[3].Get(),
		ShowAbsolute:     p.display[4].Get(),
		ShowDelta:        p.display[5].Get(),
		ShowRows:         p.display[6].Get(),
		CompactRows:      p.display[7].Get(),
		RowLimit:         p.rowLimit.Get(),
	}
}

func (p *benchPresenter) optionField(index int) ui.View {
	label := optionLabels[index]
	return benchVLeading(3,
		ui.Text(label).Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		ui.TextField(label, p.draft[index].Binding()).FillWidth(),
	).FillWidth()
}

func (p *benchPresenter) options() ui.View {
	fields := []ui.Viewable{
		p.optionField(0),
		benchH(8, p.optionField(1), p.optionField(2)),
		benchH(8, p.optionField(3), p.optionField(4)),
		benchH(8, p.optionField(5), p.optionField(6)),
		ui.Picker("View", p.format.Binding(),
			ui.Text("Dashboard").Tag(0),
			ui.Text("Text").Tag(1),
			ui.Text("CSV").Tag(2),
		).PickerStyle(ui.PickerStyleSegmented).FillWidth(),
		benchH(8,
			ui.Button("Apply", p.apply).ButtonStyle(ui.ButtonStyleBorderedProminent),
			ui.Button("Defaults", p.defaults).ButtonStyle(ui.ButtonStyleBordered),
			ui.Spacer(),
		),
	}
	message := ui.Text("Defaults mirror benchstat: .config / .fullname / .file / * / α 0.05 / CI 95%.").
		Font(ui.FontCaption2).ForegroundStyleNamed("secondary").FillWidthAligned(ui.AlignLeading)
	if msg := p.optionErr.Get(); msg != "" {
		message = ui.Text(msg).Font(ui.FontCaption2).ForegroundStyle(ui.ColorRed).
			MultilineTextAlignment(ui.TextAlignmentLeading).LineLimit(0).FillWidthAligned(ui.AlignLeading)
	}
	fields = append(fields, message)

	layoutToggles := make([]ui.Viewable, 0, 4)
	for i := 0; i < 4; i++ {
		layoutToggles = append(layoutToggles, ui.Toggle(displayLabels[i], p.display[i].Binding()))
	}
	metricToggles := make([]ui.Viewable, 0, 6)
	for i := 4; i < len(p.display); i++ {
		metricToggles = append(metricToggles, ui.Toggle(displayLabels[i], p.display[i].Binding()))
	}
	metricToggles = append(metricToggles,
		benchH(8,
			ui.Stepper("Rows per metric", p.rowLimit.Binding(), 1, 100),
			ui.Spacer(),
			ui.Button("Show all", func() { p.rowLimit.Set(100) }).ButtonStyle(ui.ButtonStyleBordered),
		),
	)
	return ui.ScrollView(benchVLeading(10,
		benchRow(ui.Text("Benchstat Options").Font(ui.FontHeadline).FontWeight(ui.WeightSemibold), ui.Spacer()),
		ui.GroupBox("Analysis", benchVLeading(8, fields...).Padding(10).FillWidthAligned(ui.AlignLeading)).FillWidth(),
		ui.GroupBox("Layout", benchVLeading(6, layoutToggles...).Padding(10).FillWidthAligned(ui.AlignLeading)).FillWidth(),
		ui.GroupBox("Metrics", benchVLeading(6, metricToggles...).Padding(10).FillWidthAligned(ui.AlignLeading)).FillWidth(),
	).Padding(14).FillWidthAligned(ui.AlignLeading)).FrameSize(480, 540)
}

func (p *benchPresenter) render() ui.Viewable {
	p.version.Get()
	v := p.report.snapshot()
	status := p.progress.Get()
	prefs := p.displayPrefs()
	title := benchH(8,
		ui.Text("Benchview").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
		ui.Spacer(),
		ui.Button("Reload", p.reload).ButtonStyle(ui.ButtonStyleBordered),
		ui.Button("Options", func() { p.optionsOpen.Update(func(open bool) bool { return !open }) }).ButtonStyle(ui.ButtonStyleBordered),
	).FillWidth()
	tokens := []ui.Viewable{compactStatColor("inputs", fmt.Sprint(v.Inputs), ui.ColorGray)}
	if results := p.results.Get(); results > 0 {
		tokens = append(tokens, compactStatColor("live", fmt.Sprint(results), ui.ColorOrange))
	}
	tokens = append(tokens,
		compactStatColor("status", status.status, ui.ColorBlue),
		ui.Text(p.sources).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1),
		ui.Spacer(),
	)
	if status.err != "" {
		tokens = append(tokens, ui.Text(status.err).Font(ui.FontCaption2).ForegroundStyle(ui.ColorRed).LineLimit(1))
	} else if v.HasStreaming && p.stream != "" && p.stream != "none" {
		tokens = append(tokens, ui.Text(p.stream).Font(ui.FontCaption2).ForegroundStyleNamed("tertiary").LineLimit(1))
	}
	meta := benchH(8, tokens...).Padding(8).BackgroundColor(surfaceFillColor()).CornerRadius(10)
	var body []ui.Viewable
	if prefs.ShowSummaryCards || prefs.ShowChangeBar || prefs.ShowHighlights || len(v.Warnings) > 0 {
		body = append(body, overviewStrip(v, prefs))
	}
	switch {
	case v.Error != "":
		body = append(body, errorPanel(v.Error))
	case v.Options.Format == formatDashboard:
		body = append(body, dashboard(v, prefs)...)
	default:
		body = append(body, previewPanel(v))
	}
	// Only build options() when the popover is open so root render() does not
	// subscribe to draft TextField states while the popover is closed.
	var popoverContent ui.Viewable = ui.Empty()
	if p.optionsOpen.Get() {
		popoverContent = p.options()
	}
	return ui.ScrollView(benchVLeading(10, title, meta.Erased(), benchVLeading(10, body...).FillWidth()).Padding(16).FillWidth()).
		Popover(p.optionsOpen.Binding(), popoverContent)
}

func dashboard(v comparisonView, prefs displayPrefs) []ui.Viewable {
	if len(v.Tables) == 0 {
		headline := "No matching benchmark results."
		detail := "Check the input files or adjust the benchstat filter in Options."
		if v.HasStreaming {
			headline = "Waiting for benchmark samples."
			detail = "Streaming samples from stdin will appear here as they arrive."
		}
		return []ui.Viewable{ui.GroupBox("Comparison", benchVLeading(6,
			ui.Text(headline).Font(ui.FontCallout).FillWidthAligned(ui.AlignLeading),
			ui.Text(detail).Font(ui.FontCaption).ForegroundStyleNamed("secondary").FillWidthAligned(ui.AlignLeading),
		).Padding(16).FillWidthAligned(ui.AlignLeading)).FillWidth()}
	}
	out := make([]ui.Viewable, 0, len(v.Tables))
	for _, table := range v.Tables {
		display := table
		limit := prefs.RowLimit
		if limit <= 0 {
			limit = len(display.Rows)
		}
		display.Rows = display.Rows[:min(len(display.Rows), limit)]
		display.Domain = finiteTableDomain(display.Rows)
		items := []ui.Viewable{
			benchRow(ui.Text(metricSummaryTitle(table)).Font(ui.FontCallout).FontWeight(ui.WeightSemibold), ui.Spacer(), configChipRow(display.Configs)),
			benchRow(ui.Text(metricSubtitle(display)).Font(ui.FontCaption2).ForegroundStyleNamed("secondary").LineLimit(1), ui.Spacer()),
		}
		if prefs.ShowInsights && display.Insight != "" {
			items = append(items, benchRow(ui.Text(display.Insight).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1), ui.Spacer()))
		}
		if len(display.Rows) > 0 && (prefs.ShowAbsolute || (prefs.ShowDelta && display.HasComparisons)) {
			const maxChartRows = 10
			chartTable := display
			if len(chartTable.Rows) > maxChartRows {
				chartTable.Rows = chartTable.Rows[:maxChartRows]
				chartTable.Domain = finiteTableDomain(chartTable.Rows)
			}
			if prefs.ShowAbsolute {
				items = append(items, absolutePreview(chartTable))
			}
			if prefs.ShowDelta && chartTable.HasComparisons {
				items = append(items, deltaPreview(chartTable))
			}
			if len(chartTable.Rows) < len(display.Rows) {
				items = append(items, benchRow(
					ui.Textf("Charts show top %d of %d displayed rows", len(chartTable.Rows), len(display.Rows)).
						Font(ui.FontCaption2).ForegroundStyleNamed("secondary"),
					ui.Spacer(),
				))
			}
		}
		if len(display.Rows) < len(table.Rows) {
			items = append(items, benchRow(ui.Textf("Showing %d of %d rows", len(display.Rows), len(table.Rows)).Font(ui.FontCaption2).ForegroundStyleNamed("secondary"), ui.Spacer()))
		}
		if prefs.ShowRows {
			items = append(items, comparisonHeaderRow(display))
			for _, row := range display.Rows {
				items = append(items, ui.Divider(), comparisonRow(display, row, prefs))
			}
			if len(table.Rows) > 1 && display.Summary.Label != "" && len(display.Summary.Cells) > 0 {
				items = append(items, ui.Divider(), summaryRow(display))
			}
		}
		out = append(out, ui.GroupBox(tableGroupTitle(display), benchVLeading(6, items...).Padding(10).FillWidthAligned(ui.AlignLeading)).FillWidth())
	}
	return out
}

func isFiniteChartValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func finiteTableDomain(rows []rowView) metricDomain {
	var d metricDomain
	for _, row := range rows {
		for _, cell := range row.Cells {
			if cell.HasValue && cell.Stat.OK {
				for _, v := range []float64{cell.Stat.Min, cell.Stat.Mean, cell.Stat.Max} {
					if isFiniteChartValue(v) && v > d.MaxValue {
						d.MaxValue = v
					}
				}
			}
			if cell.HasDelta && isFiniteChartValue(cell.DeltaPct) {
				if abs := math.Abs(cell.DeltaPct); abs > d.MaxDelta {
					d.MaxDelta = abs
				}
			}
		}
	}
	return d
}

func uniqueChartCategories(rows []rowView) []string {
	raw := make([]string, len(rows))
	counts := make(map[string]int, len(rows))
	for i, row := range rows {
		label := chartRowLabel(row.Name)
		raw[i] = label
		counts[label]++
	}
	seen := make(map[string]int, len(rows))
	out := make([]string, len(rows))
	for i, label := range raw {
		if counts[label] == 1 {
			out[i] = label
			continue
		}
		_, detail := benchmarkLabelParts(rows[i].Name)
		candidate := label
		if detail != "" {
			candidate = label + " (" + detail + ")"
		}
		seen[candidate]++
		if seen[candidate] > 1 || candidate == label {
			candidate = fmt.Sprintf("%s #%d", candidate, seen[candidate])
		}
		out[i] = candidate
	}
	return out
}

func absolutePreview(table tableView) ui.View {
	series, categories, style, labels := absoluteMarks(table)
	maxValue := 0.0
	if isFiniteChartValue(table.Domain.MaxValue) && table.Domain.MaxValue > 0 {
		maxValue = table.Domain.MaxValue
	}
	for _, input := range series {
		for _, mark := range input.Whiskers {
			for _, v := range []float64{mark.Start, mark.Point, mark.End} {
				if isFiniteChartValue(v) && v > maxValue {
					maxValue = v
				}
			}
		}
	}
	if !isFiniteChartValue(maxValue) || maxValue <= 0 {
		maxValue = 1
	}
	whiskerOpacity, pointArea := 0.55, math.Pi*25
	opts := charts.ChartIntervalOptions{
		Annotations: labels, Accessibility: absoluteAccessibility(table), WhiskerOpacity: &whiskerOpacity,
		PointArea: &pointArea, HideWhiskersFromAccessibility: true, WhiskerColors: style.Colors, AutomaticPositionAxis: true,
	}
	if len(series) > 1 {
		pointOpacity := 0.95
		opts.PointOpacity = &pointOpacity
		opts.PointSymbol = absolutePointSymbol()
	}
	chart := charts.GroupedCategoryIntervalChartWithOptions(table.Metric, "Benchmark", "Input", series, style, opts).View().
		Apply(charts.YDomain(categories)).
		Apply(charts.YCategoryAxisLabels()).
		Apply(charts.XScale(&charts.NumericDomain{Lower: 0, Upper: maxValue * 1.08}, charts.ScaleAutomatic)).
		Apply(charts.XNumericAxis(compactAxisValue)).
		Apply(charts.XAxisLabel(table.Metric))
	spacing := 30.0
	if len(series) == 1 {
		spacing = 28
		chart = chart.Apply(charts.LegendHidden())
	} else {
		chart = chart.Apply(charts.TopLegend(4))
	}
	chart = benchmarkPlotStyle(chart)
	height := math.Min(360, math.Max(180, 90+spacing*float64(len(categories))))
	return chart.FrameHeight(height).FillWidth()
}

func formatCompactScaled(scaled float64, suffix string) string {
	if math.Abs(scaled) >= 100 {
		return strconv.FormatFloat(scaled, 'f', 0, 64) + suffix
	}
	return strconv.FormatFloat(scaled, 'f', 1, 64) + suffix
}

func compactAxisValue(value float64) string {
	if !isFiniteChartValue(value) || value == 0 {
		return "0"
	}
	magnitude := math.Abs(value)
	for _, scale := range [...]struct {
		unit   float64
		suffix string
	}{
		{1e12, "T"},
		{1e9, "B"},
		{1e6, "M"},
		{1e3, "K"},
	} {
		if magnitude >= scale.unit {
			return formatCompactScaled(value/scale.unit, scale.suffix)
		}
	}
	if magnitude >= 1 {
		return formatCompactScaled(value, "")
	}
	for _, scale := range [...]struct {
		unit   float64
		suffix string
	}{
		{1e-3, "m"},
		{1e-6, "µ"},
		{1e-9, "n"},
		{1e-12, "p"},
	} {
		if magnitude >= scale.unit {
			return formatCompactScaled(value/scale.unit, scale.suffix)
		}
	}
	return strconv.FormatFloat(value, 'g', 2, 64)
}

func percentAxisValue(value float64) string {
	// DeltaPct is already expressed in percentage points (e.g. -20.0 for -20%).
	if !isFiniteChartValue(value) || math.Abs(value) < 0.05 {
		return "0%"
	}
	if math.Abs(value) < 10 && math.Abs(value-math.Round(value)) >= 0.05 {
		return strconv.FormatFloat(value, 'f', 1, 64) + "%"
	}
	return strconv.FormatFloat(value, 'f', 0, 64) + "%"
}

func benchChartStyle(configs []string, start int) charts.ChartSeriesStyle {
	palette := [...]ui.Color{
		ui.ColorBlue, ui.ColorOrange, ui.ColorGreen,
		ui.ColorPink, ui.ColorIndigo, ui.ColorPurple,
	}
	symbols := [...]charts.ChartSymbol{charts.ChartSymbolCircle, charts.ChartSymbolDiamond, charts.ChartSymbolTriangle, charts.ChartSymbolSquare, charts.ChartSymbolPentagon, charts.ChartSymbolPlus}
	style := charts.ChartSeriesStyle{}
	for i, name := range configs {
		style.Colors = append(style.Colors, charts.ChartSeriesColor{Name: name, Color: palette[(start+i)%len(palette)]})
		if start == 0 {
			style.Symbols = append(style.Symbols, charts.ChartSeriesSymbol{Name: name, Symbol: symbols[i%len(symbols)]})
		}
	}
	return style
}

func absoluteMarks(table tableView) ([]charts.CategoryIntervalSeries, []string, charts.ChartSeriesStyle, []charts.ChartIntervalAnnotation) {
	series := make([]charts.CategoryIntervalSeries, len(table.Configs))
	for i, name := range table.Configs {
		series[i].Name = name
	}
	categories := uniqueChartCategories(table.Rows)
	var annotations []charts.ChartIntervalAnnotation
	for rowIndex, row := range table.Rows {
		category := categories[rowIndex]
		for i, cell := range row.Cells {
			if !cell.HasValue || !cell.Stat.OK || i >= len(series) {
				continue
			}
			stat := cell.Stat
			if !isFiniteChartValue(stat.Mean) {
				continue
			}
			lo, hi := stat.Min, stat.Max
			if !isFiniteChartValue(lo) || lo < 0 {
				lo = stat.Mean
			}
			if !isFiniteChartValue(hi) || hi < lo {
				hi = stat.Mean
			}
			if len(series) == 1 && shouldAnnotateSingleInput(table, rowIndex) {
				annotations = append(annotations, charts.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Whiskers), Target: charts.ChartAnnotationTargetWhiskerPoint,
					Text: cell.Value, Placement: charts.ChartAnnotationPlacementTrailing, OffsetX: 8, FitPlot: true,
				})
			}
			series[i].Whiskers = append(series[i].Whiskers, charts.CategoryWhisker{Category: category, Start: lo, End: hi, Point: stat.Mean})
		}
	}
	return series, categories, benchChartStyle(table.Configs, 0), annotations
}

func absoluteAccessibility(table tableView) []charts.ChartIntervalAccessibility {
	indices := make([]int, len(table.Configs))
	var specs []charts.ChartIntervalAccessibility
	for _, row := range table.Rows {
		for i, cell := range row.Cells {
			if i >= len(indices) || !cell.HasValue || !cell.Stat.OK || !isFiniteChartValue(cell.Stat.Mean) {
				continue
			}
			specs = append(specs, charts.ChartIntervalAccessibility{
				Series: i, Index: indices[i], Target: charts.ChartAnnotationTargetWhiskerPoint,
				Label: fmt.Sprintf("%s %s", row.Name, table.Configs[i]), Value: cell.Value,
			})
			indices[i]++
		}
	}
	return specs
}

func deltaAccessibility(table tableView) []charts.ChartIntervalAccessibility {
	indices := make([]int, len(table.Configs))
	var specs []charts.ChartIntervalAccessibility
	for _, row := range table.Rows {
		for i := 1; i < len(row.Cells) && i < len(indices); i++ {
			cell := row.Cells[i]
			if !cell.HasDelta || !isFiniteChartValue(cell.DeltaPct) {
				continue
			}
			specs = append(specs, charts.ChartIntervalAccessibility{
				Series: i - 1, Index: indices[i], Target: charts.ChartAnnotationTargetRange,
				Label: fmt.Sprintf("%s %s delta", row.Name, table.Configs[i]), Value: formatDeltaPercent(cell.DeltaPct),
			})
			indices[i]++
		}
	}
	return specs
}

func deltaSemanticMarks(table tableView) ([]charts.CategoryIntervalSeries, []string, charts.ChartSeriesStyle, []charts.ChartIntervalAnnotation, []charts.ChartIntervalAccessibility, float64) {
	names := [...]string{"Win", "Loss", "Steady"}
	colors := [...]ui.Color{ui.ColorGreen, ui.ColorOrange, ui.ColorGray}
	all := make([]charts.CategoryIntervalSeries, 3)
	for i := range all {
		all[i].Name = names[i]
	}
	maxAbs := 0.0
	if isFiniteChartValue(table.Domain.MaxDelta) && table.Domain.MaxDelta > 0 {
		maxAbs = table.Domain.MaxDelta
	}
	categories := uniqueChartCategories(table.Rows)
	type pendingAnn struct {
		bucket int
		ann    charts.ChartIntervalAnnotation
	}
	type pendingAcc struct {
		bucket int
		acc    charts.ChartIntervalAccessibility
	}
	var rawAnns []pendingAnn
	var rawAccs []pendingAcc
	for rowIndex, row := range table.Rows {
		if len(row.Cells) < 2 {
			continue
		}
		cell := row.Cells[1]
		if !cell.HasDelta || !isFiniteChartValue(cell.DeltaPct) {
			continue
		}
		maxAbs = math.Max(maxAbs, math.Abs(cell.DeltaPct))
		bucket := 2
		switch cell.Change {
		case 1:
			bucket = 0
		case -1:
			bucket = 1
		}
		start, end := 0.0, cell.DeltaPct
		placement, offset := charts.ChartAnnotationPlacementTrailing, 8.0
		if cell.DeltaPct < 0 {
			start, end = cell.DeltaPct, 0
			placement, offset = charts.ChartAnnotationPlacementLeading, -8
		}
		idx := len(all[bucket].Ranges)
		if shouldAnnotateDelta(table, cell) {
			rawAnns = append(rawAnns, pendingAnn{
				bucket: bucket,
				ann: charts.ChartIntervalAnnotation{
					Index: idx, Target: charts.ChartAnnotationTargetRange,
					Text: formatDeltaPercent(cell.DeltaPct), Placement: placement, OffsetX: offset, FitPlot: true,
				},
			})
		}
		rawAccs = append(rawAccs, pendingAcc{
			bucket: bucket,
			acc: charts.ChartIntervalAccessibility{
				Index: idx, Target: charts.ChartAnnotationTargetRange,
				Label: fmt.Sprintf("%s %s delta", row.Name, table.Configs[1]), Value: formatDeltaPercent(cell.DeltaPct),
			},
		})
		all[bucket].Ranges = append(all[bucket].Ranges, charts.CategoryRange{Category: categories[rowIndex], Start: start, End: end})
	}
	if !isFiniteChartValue(maxAbs) || maxAbs <= 0 {
		maxAbs = 1
	}
	// Compact to non-empty series so the legend only lists outcomes present in the chart.
	series := make([]charts.CategoryIntervalSeries, 0, 3)
	style := charts.ChartSeriesStyle{}
	remap := [3]int{-1, -1, -1}
	for i, s := range all {
		if len(s.Ranges) == 0 {
			continue
		}
		remap[i] = len(series)
		series = append(series, s)
		style.Colors = append(style.Colors, charts.ChartSeriesColor{Name: s.Name, Color: colors[i]})
	}
	annotations := make([]charts.ChartIntervalAnnotation, 0, len(rawAnns))
	for _, a := range rawAnns {
		if remap[a.bucket] >= 0 {
			a.ann.Series = remap[a.bucket]
			annotations = append(annotations, a.ann)
		}
	}
	accessibility := make([]charts.ChartIntervalAccessibility, 0, len(rawAccs))
	for _, a := range rawAccs {
		if remap[a.bucket] >= 0 {
			a.acc.Series = remap[a.bucket]
			accessibility = append(accessibility, a.acc)
		}
	}
	return series, categories, style, annotations, accessibility, maxAbs
}

func deltaPreview(table tableView) ui.View {
	var (
		series        []charts.CategoryIntervalSeries
		categories    []string
		style         charts.ChartSeriesStyle
		labels        []charts.ChartIntervalAnnotation
		accessibility []charts.ChartIntervalAccessibility
		maxAbs        float64
		autoPos       bool
		rowHeight     float64
	)
	if len(table.Configs) == 2 {
		series, categories, style, labels, accessibility, maxAbs = deltaSemanticMarks(table)
		autoPos = true
		rowHeight = 28
	} else {
		series, categories, labels, maxAbs = deltaMarks(table)
		style = benchChartStyle(table.Configs[1:], 1)
		accessibility = deltaAccessibility(table)
		// Pass explicit vertical axis positioning so 3+ input bars dodge cleanly without occluding.
		autoPos = false
		rowHeight = 38
	}
	if !isFiniteChartValue(maxAbs) || maxAbs <= 0 {
		maxAbs = 1
	}
	height := math.Min(380, math.Max(170, 90+rowHeight*float64(len(categories))))
	rangeOpacity := 0.9
	chart := charts.GroupedCategoryIntervalChartWithOptions("Delta", "Benchmark", "Input", series, style, charts.ChartIntervalOptions{
		Annotations: labels, Accessibility: accessibility, RangeOpacity: &rangeOpacity,
		RangeCornerRadius: 5, AutomaticPositionAxis: autoPos,
		Reference: &charts.ChartVerticalReference{
			Label: "Baseline", X: 0, Color: ui.ColorSecondary.Opacity(0.65),
			LineWidth: 1, Dash: []float64{3, 3}, AccessibilityHidden: true,
		},
	}).View().
		Apply(charts.YDomain(categories)).
		Apply(charts.YCategoryAxisLabels()).
		Apply(charts.XScale(&charts.NumericDomain{Lower: -maxAbs * 1.15, Upper: maxAbs * 1.15}, charts.ScaleAutomatic)).
		Apply(charts.XNumericAxis(percentAxisValue)).
		Apply(charts.XAxisLabel("delta %")).
		Apply(charts.TopLegend(4))
	return benchVLeading(6,
		benchRow(ui.Text("Delta vs baseline").Font(ui.FontCaption).FontWeight(ui.WeightSemibold).ForegroundStyleNamed("secondary"), ui.Spacer()),
		benchmarkPlotStyle(chart).FrameHeight(height).FillWidth(),
	)
}

func benchmarkPlotStyle(chart ui.View) ui.View {
	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		return plot.BackgroundColor(plotFillColor()).Border(plotBorderColor(), 1)
	}))
}

func deltaMarks(table tableView) ([]charts.CategoryIntervalSeries, []string, []charts.ChartIntervalAnnotation, float64) {
	series := make([]charts.CategoryIntervalSeries, max(0, len(table.Configs)-1))
	for i := range series {
		series[i].Name = table.Configs[i+1]
	}
	maxAbs := 0.0
	if isFiniteChartValue(table.Domain.MaxDelta) && table.Domain.MaxDelta > 0 {
		maxAbs = table.Domain.MaxDelta
	}
	categories := uniqueChartCategories(table.Rows)
	var annotations []charts.ChartIntervalAnnotation
	for rowIndex, row := range table.Rows {
		category := categories[rowIndex]
		var bestPos, bestNeg *charts.ChartIntervalAnnotation
		bestPosMag, bestNegMag := 0.0, 0.0
		for i := range series {
			if i+1 >= len(row.Cells) || !row.Cells[i+1].HasDelta {
				continue
			}
			cell := row.Cells[i+1]
			if !isFiniteChartValue(cell.DeltaPct) {
				continue
			}
			mag := math.Abs(cell.DeltaPct)
			maxAbs = math.Max(maxAbs, mag)
			start, end := 0.0, cell.DeltaPct
			placement, offset := charts.ChartAnnotationPlacementTrailing, 8.0
			if cell.DeltaPct < 0 {
				start, end = cell.DeltaPct, 0
				placement, offset = charts.ChartAnnotationPlacementLeading, -8
			}
			if shouldAnnotateDelta(table, cell) {
				ann := charts.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Ranges), Target: charts.ChartAnnotationTargetRange,
					Text: formatDeltaPercent(cell.DeltaPct), Placement: placement, OffsetX: offset, FitPlot: true,
				}
				if cell.DeltaPct < 0 {
					if bestNeg == nil || mag > bestNegMag {
						bestNeg = &ann
						bestNegMag = mag
					}
				} else {
					if bestPos == nil || mag > bestPosMag {
						bestPos = &ann
						bestPosMag = mag
					}
				}
			}
			series[i].Ranges = append(series[i].Ranges, charts.CategoryRange{Category: category, Start: start, End: end})
		}
		if bestNeg != nil {
			annotations = append(annotations, *bestNeg)
		}
		if bestPos != nil {
			annotations = append(annotations, *bestPos)
		}
	}
	if !isFiniteChartValue(maxAbs) || maxAbs == 0 {
		maxAbs = 1
	}
	return series, categories, annotations, maxAbs
}
