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
		optionErr: ui.NewState(""), optionsOpen: ui.NewState(false), rowLimit: ui.NewState(5),
	}
	for i := range p.draft {
		p.draft[i] = ui.NewState("")
	}
	for i := range p.display {
		p.display[i] = ui.NewState(true)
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
		Width: benchviewWidth(len(report.inputs)), Height: 720, Render: p.render,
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
		if err != nil {
			state.status = fmt.Sprintf("reload error: %v", err)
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

func (p *benchPresenter) options() ui.View {
	fields := make([]ui.Viewable, 0, len(p.draft)+4)
	for i, label := range optionLabels {
		fields = append(fields, benchV(4,
			benchRow(ui.Text(label).Font(ui.FontCaption).ForegroundStyleNamed("secondary"), ui.Spacer()),
			ui.TextField(label, p.draft[i].Binding()).FillWidth(),
		))
	}
	fields = append(fields,
		ui.Picker("View", p.format.Binding(), ui.Text("Dashboard").Tag(0), ui.Text("Text").Tag(1), ui.Text("CSV").Tag(2)).PickerStyle(ui.PickerStyleSegmented).FillWidth(),
		benchH(8, benchButton("Apply", p.apply, ui.ColorRGBA(0.35, 0.65, 1, 0.18)),
			benchButton("Defaults", p.defaults, ui.ColorRGBA(1, 1, 1, 0.06)), ui.Spacer()),
	)
	message := ui.Text("Defaults mirror benchstat: .config / .fullname / .file / * / α 0.05 / CI 95%.").
		Font(ui.FontCaption2).ForegroundStyleNamed("secondary")
	if msg := p.optionErr.Get(); msg != "" {
		message = ui.Text(msg).Font(ui.FontCaption2).ForegroundStyle(ui.ColorRGB(0.9, 0.5, 0.2))
	}
	fields = append(fields, message.Erased())
	toggles := make([]ui.Viewable, 0, len(p.display)+1)
	for i, label := range displayLabels {
		toggles = append(toggles, ui.Toggle(label, p.display[i].Binding()))
	}
	toggles = append(toggles, ui.Stepper("Rows per metric", p.rowLimit.Binding(), 3, 12))
	prefs := p.displayPrefs()
	density := "Comfortable"
	if prefs.CompactRows {
		density = "Compact"
	}
	current := benchV(6,
		settingsLine("View", []string{"Dashboard", "Text", "CSV"}[clampIndex(p.format.Get(), 3)]),
		settingsLine("Summary", onOffLabel(prefs.ShowSummaryCards)),
		settingsLine("Change", onOffLabel(prefs.ShowChangeBar)),
		settingsLine("Highlights", onOffLabel(prefs.ShowHighlights)),
		settingsLine("Absolute", onOffLabel(prefs.ShowAbsolute)),
		settingsLine("Delta", onOffLabel(prefs.ShowDelta)),
		settingsLine("Rows", onOffLabel(prefs.ShowRows)),
		settingsLine("Density", density),
		settingsLine("Per metric", fmt.Sprintf("%d", prefs.RowLimit)),
	)
	return ui.ScrollView(benchV(10,
		benchRow(ui.Text("Benchstat").Font(ui.FontHeadline).FontWeight(ui.WeightSemibold), ui.Spacer()),
		ui.GroupBox("Analysis", benchV(8, fields...).Padding(10)),
		ui.GroupBox("Layout", benchV(6, toggles[:4]...).Padding(10)),
		ui.GroupBox("Metrics", benchV(6, toggles[4:]...).Padding(10)),
		ui.GroupBox("Current", current.Padding(10)),
	).Padding(14)).View.FrameSize(540, 560)
}

func benchButton(label string, action func(), color ui.Color) ui.View {
	return ui.Button(label, action).Padding(8).BackgroundColor(color).CornerRadius(999)
}

func (p *benchPresenter) render() ui.Viewable {
	p.version.Get()
	v := p.report.snapshot()
	status := p.progress.Get()
	prefs := p.displayPrefs()
	buttonBackground := ui.ColorRGBA(1, 1, 1, 0.06)
	title := benchRow(
		ui.Text("Benchview").Font(ui.FontTitle).FontWeight(ui.WeightBold), ui.Spacer(),
		benchButton("Reload", p.reload, buttonBackground),
		benchButton("Options", func() { p.optionsOpen.Update(func(open bool) bool { return !open }) }, buttonBackground),
	).FillWidth()
	tokens := []ui.Viewable{compactStat("inputs", fmt.Sprint(v.Inputs), 0.58, 0.62, 0.82)}
	if results := p.results.Get(); results > 0 {
		tokens = append(tokens, compactStat("live", fmt.Sprint(results), 0.95, 0.6, 0.2))
	}
	stream := p.stream
	if status.err != "" {
		stream = status.err
	}
	meta := benchH(8, append(tokens,
		compactStat("status", status.status, 0.35, 0.65, 1),
		ui.Text(p.sources).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1), ui.Spacer(),
		ui.Text(stream).Font(ui.FontCaption2).ForegroundStyleNamed("tertiary").LineLimit(1),
	)...).Padding(8).BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.03)).CornerRadius(10)
	var body []ui.Viewable
	if prefs.ShowSummaryCards || prefs.ShowChangeBar || prefs.ShowHighlights {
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
	return ui.ScrollView(benchV(14, title, meta.Erased(), benchV(12, body...).Erased()).Padding(20)).View.
		Popover(p.optionsOpen.Binding(), p.options())
}

func dashboard(v comparisonView, prefs displayPrefs) []ui.Viewable {
	if len(v.Tables) == 0 {
		return []ui.Viewable{ui.GroupBox("Comparison", benchV(8,
			ui.Text("Waiting for benchmark samples.").Font(ui.FontCallout),
			ui.Text("Provide one or more files, and use `-` or a pipe to stream stdin into the view.").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		).Padding(16)).FillWidth()}
	}
	out := make([]ui.Viewable, 0, len(v.Tables))
	for _, table := range v.Tables {
		display := table
		display.Rows = display.Rows[:min(len(display.Rows), prefs.RowLimit)]
		items := []ui.Viewable{
			benchRow(ui.Text(metricSummaryTitle(display)).Font(ui.FontCallout).FontWeight(ui.WeightSemibold), ui.Spacer(), configChipRow(display.Configs)),
			benchRow(ui.Text(metricSubtitle(display)).Font(ui.FontCaption2).ForegroundStyleNamed("secondary").LineLimit(1), ui.Spacer()),
		}
		if prefs.ShowInsights {
			items = append(items, benchRow(ui.Text(display.Insight).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1), ui.Spacer()))
		}
		if shouldShowCharts(display) {
			if prefs.ShowAbsolute {
				items = append(items, absolutePreview(display))
			}
			if prefs.ShowDelta && display.HasComparisons {
				items = append(items, deltaPreview(display))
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
			if display.Summary.Label != "" && len(display.Summary.Cells) > 0 {
				items = append(items, ui.Divider(), summaryRow(display))
			}
		}
		out = append(out, ui.GroupBox(tableGroupTitle(display), benchV(6, items...).Padding(10)).FillWidth())
	}
	return out
}

func absolutePreview(table tableView) ui.View {
	series, categories, style, labels := absoluteMarks(table)
	maxValue := table.Domain.MaxValue
	if len(series) == 1 && maxValue <= 0 {
		maxValue = 1
	}
	if len(series) != 1 {
		for _, input := range series {
			for _, mark := range input.Whiskers {
				maxValue = math.Max(maxValue, mark.End)
			}
		}
		if maxValue <= 0 {
			maxValue = 1
		}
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
	chart = benchmarkPlotStyle(chart, 0.03)
	height := math.Min(320, math.Max(180, 90+spacing*float64(len(categories))))
	return chart.FrameHeight(height).FillWidth()
}

func compactAxisValue(value float64) string {
	magnitude := math.Abs(value)
	for _, scale := range [...]struct {
		unit   float64
		suffix string
	}{{1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "K"}} {
		if magnitude >= scale.unit {
			return strconv.FormatFloat(value/scale.unit, 'f', 1, 64) + scale.suffix
		}
	}
	return strconv.FormatFloat(value, 'f', 1, 64)
}

func percentAxisValue(value float64) string {
	// The legacy PercentFormat multiplies the raw axis value by 100.
	return strconv.FormatFloat(value*100, 'f', 0, 64) + "%"
}

func benchChartStyle(configs []string, start int) charts.ChartSeriesStyle {
	palette := [...][3]float64{
		{0.35, 0.65, 1}, {0.95, 0.6, 0.2}, {0.3, 0.8, 0.4},
		{0.88, 0.42, 0.52}, {0.62, 0.66, 0.9}, {0.5, 0.78, 0.78},
	}
	symbols := [...]charts.ChartSymbol{charts.ChartSymbolCircle, charts.ChartSymbolDiamond, charts.ChartSymbolTriangle, charts.ChartSymbolSquare, charts.ChartSymbolPentagon, charts.ChartSymbolPlus}
	style := charts.ChartSeriesStyle{}
	for i, name := range configs {
		rgb := palette[(start+i)%len(palette)]
		style.Colors = append(style.Colors, charts.ChartSeriesColor{Name: name, Color: ui.ColorRGB(rgb[0], rgb[1], rgb[2])})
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
	categories := make([]string, 0, len(table.Rows))
	var annotations []charts.ChartIntervalAnnotation
	for rowIndex, row := range table.Rows {
		category := chartRowLabel(row.Name)
		categories = append(categories, category)
		for i, cell := range row.Cells {
			if !cell.HasValue || !cell.Stat.OK || i >= len(series) {
				continue
			}
			if len(series) == 1 && shouldAnnotateSingleInput(table, rowIndex) {
				annotations = append(annotations, charts.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Whiskers), Target: charts.ChartAnnotationTargetWhiskerPoint,
					Text: cell.Value, Placement: charts.ChartAnnotationPlacementTrailing, OffsetX: 8, FitPlot: true,
				})
			}
			stat := cell.Stat
			series[i].Whiskers = append(series[i].Whiskers, charts.CategoryWhisker{Category: category, Start: stat.Min, End: stat.Max, Point: stat.Mean})
		}
	}
	return series, categories, benchChartStyle(table.Configs, 0), annotations
}

func absoluteAccessibility(table tableView) []charts.ChartIntervalAccessibility {
	indices := make([]int, len(table.Configs))
	var specs []charts.ChartIntervalAccessibility
	for _, row := range table.Rows {
		for i, cell := range row.Cells {
			if i >= len(indices) || !cell.HasValue || !cell.Stat.OK {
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
			if !cell.HasDelta {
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

func deltaPreview(table tableView) ui.View {
	series, categories, labels, maxAbs := deltaMarks(table)
	height := math.Min(300, math.Max(170, 90+26*float64(len(categories))))
	rangeOpacity := 0.9
	chart := charts.GroupedCategoryIntervalChartWithOptions("Delta", "Benchmark", "Input", series, benchChartStyle(table.Configs[1:], 1), charts.ChartIntervalOptions{
		Annotations: labels, Accessibility: deltaAccessibility(table), RangeOpacity: &rangeOpacity,
		RangeCornerRadius: 5, AutomaticPositionAxis: true,
		Reference: &charts.ChartVerticalReference{
			Label: "Baseline", X: 0, Color: ui.ColorRGBA(1, 1, 1, 0.35),
			LineWidth: 1, Dash: []float64{3, 3}, AccessibilityHidden: true,
		},
	}).View().
		Apply(charts.YDomain(categories)).
		Apply(charts.YCategoryAxisLabels()).
		Apply(charts.XScale(&charts.NumericDomain{Lower: -maxAbs * 1.15, Upper: maxAbs * 1.15}, charts.ScaleAutomatic)).
		Apply(charts.XNumericAxis(percentAxisValue)).
		Apply(charts.XAxisLabel("delta %")).
		Apply(charts.TopLegend(4))
	return benchV(6,
		benchRow(ui.Text("Delta vs baseline").Font(ui.FontCaption).FontWeight(ui.WeightSemibold).ForegroundStyleNamed("secondary"), ui.Spacer()),
		benchmarkPlotStyle(chart, 0.02).FrameHeight(height).FillWidth(),
	)
}

func benchmarkPlotStyle(chart ui.View, opacity float64) ui.View {
	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		return plot.BackgroundColor(ui.ColorRGBA(1, 1, 1, opacity)).Border(ui.ColorRGBA(1, 1, 1, 0.08), 1)
	}))
}

func deltaMarks(table tableView) ([]charts.CategoryIntervalSeries, []string, []charts.ChartIntervalAnnotation, float64) {
	series := make([]charts.CategoryIntervalSeries, max(0, len(table.Configs)-1))
	for i := range series {
		series[i].Name = table.Configs[i+1]
	}
	maxAbs := table.Domain.MaxDelta
	categories := make([]string, 0, len(table.Rows))
	var annotations []charts.ChartIntervalAnnotation
	for _, row := range table.Rows {
		category := chartRowLabel(row.Name)
		categories = append(categories, category)
		for i := range series {
			if i+1 >= len(row.Cells) || !row.Cells[i+1].HasDelta {
				continue
			}
			cell := row.Cells[i+1]
			maxAbs = math.Max(maxAbs, math.Abs(cell.DeltaPct))
			start, end := 0.0, cell.DeltaPct
			placement, offset := charts.ChartAnnotationPlacementTrailing, 8.0
			if cell.DeltaPct < 0 {
				start, end = cell.DeltaPct, 0
				placement, offset = charts.ChartAnnotationPlacementLeading, -8
			}
			if shouldAnnotateDelta(table, cell) {
				annotations = append(annotations, charts.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Ranges), Target: charts.ChartAnnotationTargetRange,
					Text: formatDeltaPercent(cell.DeltaPct), Placement: placement, OffsetX: offset, FitPlot: true,
				})
			}
			series[i].Ranges = append(series[i].Ranges, charts.CategoryRange{Category: category, Start: start, End: end})
		}
	}
	if maxAbs == 0 {
		maxAbs = 0.01
	}
	return series, categories, annotations, maxAbs
}
