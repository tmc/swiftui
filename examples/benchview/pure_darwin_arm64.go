//go:build benchviewpure

package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	ui "github.com/tmc/swiftui/pure"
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
	if err := p.report.reload(); err != nil {
		p.progress.Set(streamProgress{status: fmt.Sprintf("reload error: %v", err)})
		return
	}
	p.progress.Set(streamProgress{status: "Reloaded"})
	p.refresh()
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

func (p *benchPresenter) options(v comparisonView) ui.View {
	fields := make([]ui.Viewable, 0, len(p.draft))
	for i, label := range optionLabels {
		fields = append(fields, ui.TextField(label, p.draft[i].Binding()))
	}
	toggles := make([]ui.Viewable, 0, len(p.display)+1)
	for i, label := range displayLabels {
		toggles = append(toggles, ui.Toggle(label, p.display[i].Binding()))
	}
	toggles = append(toggles, ui.Stepper(uiRowLimit(p.rowLimit.Get()), p.rowLimit.Binding(), 3, 12))
	content := []ui.Viewable{
		ui.Section("Analysis", fields...),
		ui.Picker("Format", p.format.Binding(), ui.Text("Dashboard").Tag(0), ui.Text("Text").Tag(1), ui.Text("CSV").Tag(2)),
		ui.HStack(ui.Button("Apply", p.apply), ui.Button("Defaults", p.defaults)),
	}
	if msg := p.optionErr.Get(); msg != "" {
		content = append(content, ui.Text(msg))
	}
	content = append(content, ui.Section("Display", toggles...), ui.Section("Current",
		ui.Text(fmt.Sprintf("Filter: %s, Table: %s, Row: %s, Col: %s", v.Options.Filter, v.Options.Table, v.Options.Row, v.Options.Col)),
		ui.Text(fmt.Sprintf("Ignore: %s, Alpha: %s, Confidence: %s", v.Options.Ignore, trimFloat(v.Options.Alpha), formatConfidence(v.Options.Confidence))),
		ui.Text(v.Options.Format)))
	return ui.ScrollView(ui.Form(content...).Padding(16)).View.FrameSize(540, 560)
}

func uiRowLimit(n int) string { return fmt.Sprintf("Rows per metric: %d", n) }

func (p *benchPresenter) render() ui.Viewable {
	p.version.Get()
	v := p.report.snapshot()
	status := p.progress.Get()
	options := ui.Button("Options", func() { p.optionsOpen.Set(true) }).Popover(p.optionsOpen.Binding(), p.options(v))
	title := ui.HStack(ui.Text("Benchview").Font(ui.FontTitle2), ui.Spacer(), ui.Button("Reload", p.reload), options)
	body := []ui.Viewable{title, ui.Text(p.sources), ui.Text(modeSummary(v)), ui.Text(status.status)}
	if v.HasStreaming {
		body = append(body, ui.Textf("%s • %d results", p.stream, p.results.Get()))
	}
	if status.err != "" {
		body = append(body, ui.Text(status.err))
	}
	for _, warning := range v.Warnings {
		body = append(body, ui.Text(warning).SecondaryForeground())
	}
	if v.Error != "" {
		body = append(body, ui.Text(v.Error))
	} else if v.Options.Format != formatDashboard {
		body = append(body, ui.Text("Benchstat Preview").Font(ui.FontHeadline), ui.Text(v.Preview).Monospaced(true))
	} else {
		body = append(body, p.dashboard(v)...)
	}
	return ui.ScrollView(ui.VStack(body...).Alignment(ui.HorizontalLeading).Spacing(12).Padding(20))
}

func (p *benchPresenter) dashboard(v comparisonView) []ui.Viewable {
	var out []ui.Viewable
	if p.display[0].Get() {
		out = append(out, ui.Textf("%d inputs • %d benchmarks • %d comparisons", v.Inputs, v.Rows, v.Compared))
	}
	if p.display[1].Get() {
		out = append(out, ui.Textf("Improved %d • Regressed %d • Unchanged %d", v.Improved, v.Regressed, v.Unchanged))
	}
	if p.display[2].Get() {
		for _, item := range v.Highlights {
			out = append(out, ui.Textf("%s • %s • %s • %s • %s", item.Title, item.Metric, item.Benchmark, item.Config, item.Detail))
		}
	}
	if len(v.Tables) == 0 {
		return append(out, ui.Text("Waiting for benchmark results"))
	}
	for _, table := range v.Tables {
		rows := table.Rows[:min(len(table.Rows), p.rowLimit.Get())]
		items := []ui.Viewable{ui.Text(metricSummaryTitle(table)).Font(ui.FontHeadline), ui.Text(metricSubtitle(table))}
		if p.display[3].Get() && table.Insight != "" {
			items = append(items, ui.Text(table.Insight))
		}
		if table.WarningCount != 0 {
			items = append(items, ui.Text(table.WarningPreview))
		}
		chartTable := table
		chartTable.Rows = rows
		if shouldShowCharts(chartTable) && p.display[4].Get() {
			items = append(items, absolutePreview(chartTable))
		}
		if table.HasComparisons && shouldShowCharts(chartTable) && p.display[5].Get() {
			items = append(items, deltaPreview(chartTable))
		}
		if len(rows) < len(table.Rows) {
			items = append(items, ui.Textf("Showing %d of %d rows", len(rows), len(table.Rows)))
		}
		if p.display[6].Get() {
			items = append(items, resultTable(table, rows, p.display[7].Get()))
		}
		out = append(out, ui.GroupBox(tableGroupTitle(table), ui.VStack(items...).Alignment(ui.HorizontalLeading).Spacing(8)))
	}
	return out
}

func resultTable(table tableView, rows []rowView, compact bool) ui.View {
	columns := []ui.TableColumnSpec{ui.TableColumn(ui.Text("Benchmark"), func(i int) ui.View {
		if i == len(rows) {
			return ui.Text(table.Summary.Label)
		}
		return ui.Text(rows[i].Name)
	})}
	for j, name := range table.Configs {
		columns = append(columns, ui.TableColumn(ui.Text(name), func(i int) ui.View {
			if i == len(rows) {
				if j >= len(table.Summary.Cells) {
					return ui.Empty()
				}
				cell := table.Summary.Cells[j]
				return ui.Text(strings.TrimSpace(cell.Value + " " + cell.Delta + " " + cell.Warning))
			}
			if j >= len(rows[i].Cells) {
				return ui.Empty()
			}
			cell := rows[i].Cells[j]
			pieces := []string{cell.Value, cell.Delta}
			if !compact {
				pieces = append(pieces, cell.Range, cell.Note, cell.Warning)
			}
			return ui.Text(strings.TrimSpace(strings.Join(pieces, " "))).MonospacedDigit()
		}))
	}
	n := len(rows)
	if table.Summary.Label != "" && len(table.Summary.Cells) > 0 {
		n++
	}
	return ui.Table(n, columns...)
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
	opts := ui.ChartIntervalOptions{
		Annotations: labels, WhiskerOpacity: &whiskerOpacity, PointArea: &pointArea, HideWhiskersFromAccessibility: true,
	}
	if len(series) > 1 {
		pointOpacity := 0.95
		opts.PointOpacity = &pointOpacity
	}
	chart := ui.GroupedCategoryIntervalChartWithOptions(table.Metric, "Benchmark", "Input", series, style, opts).
		ChartYDomain(categories).
		ChartXScale(&ui.Chart3DNumericDomain{Lower: 0, Upper: maxValue * 1.08}, ui.Chart3DScaleAutomatic).
		ChartXNumericAxis(compactAxisValue)
	spacing := 30.0
	if len(series) == 1 {
		spacing = 28
	}
	height := math.Min(320, math.Max(180, 90+spacing*float64(len(categories))))
	return ui.VStack(
		ui.Text("Absolute"),
		chart.Frame(nil, &height, ui.AlignCenter),
	).Alignment(ui.HorizontalLeading).View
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

func benchChartStyle(configs []string, start int) ui.ChartSeriesStyle {
	palette := [...][3]float64{
		{0.35, 0.65, 1}, {0.95, 0.6, 0.2}, {0.3, 0.8, 0.4},
		{0.88, 0.42, 0.52}, {0.62, 0.66, 0.9}, {0.5, 0.78, 0.78},
	}
	symbols := [...]ui.ChartSymbol{ui.ChartSymbolCircle, ui.ChartSymbolDiamond, ui.ChartSymbolTriangle, ui.ChartSymbolSquare, ui.ChartSymbolPentagon, ui.ChartSymbolPlus}
	style := ui.ChartSeriesStyle{}
	for i, name := range configs {
		rgb := palette[(start+i)%len(palette)]
		style.Colors = append(style.Colors, ui.ChartSeriesColor{Name: name, Color: ui.ColorRGB(rgb[0], rgb[1], rgb[2])})
		if start == 0 {
			style.Symbols = append(style.Symbols, ui.ChartSeriesSymbol{Name: name, Symbol: symbols[i%len(symbols)]})
		}
	}
	return style
}

func absoluteMarks(table tableView) ([]ui.CategoryIntervalSeries, []string, ui.ChartSeriesStyle, []ui.ChartIntervalAnnotation) {
	series := make([]ui.CategoryIntervalSeries, len(table.Configs))
	for i, name := range table.Configs {
		series[i].Name = name
	}
	categories := make([]string, 0, len(table.Rows))
	var annotations []ui.ChartIntervalAnnotation
	for rowIndex, row := range table.Rows {
		category := chartRowLabel(row.Name)
		categories = append(categories, category)
		for i, cell := range row.Cells {
			if !cell.HasValue || !cell.Stat.OK || i >= len(series) {
				continue
			}
			if len(series) == 1 && shouldAnnotateSingleInput(table, rowIndex) {
				annotations = append(annotations, ui.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Whiskers), Target: ui.ChartAnnotationWhiskerPoint,
					Text: cell.Value, Placement: ui.ChartAnnotationTrailing, OffsetX: 8, FitPlot: true,
				})
			}
			stat := cell.Stat
			series[i].Whiskers = append(series[i].Whiskers, ui.CategoryWhisker{Category: category, Start: stat.Min, End: stat.Max, Point: stat.Mean})
		}
	}
	return series, categories, benchChartStyle(table.Configs, 0), annotations
}

func deltaPreview(table tableView) ui.View {
	series, categories, labels, maxAbs := deltaMarks(table)
	height := math.Min(300, math.Max(170, 90+26*float64(len(categories))))
	rangeOpacity := 0.9
	chart := ui.GroupedCategoryIntervalChartWithOptions("Delta", "Benchmark", "Input", series, benchChartStyle(table.Configs[1:], 1), ui.ChartIntervalOptions{
		Annotations: labels, RangeOpacity: &rangeOpacity,
		Reference: &ui.ChartVerticalReference{
			Label: "Baseline", X: 0, Color: ui.ColorRGBA(1, 1, 1, 0.35),
			LineWidth: 1, Dash: []float64{3, 3}, AccessibilityHidden: true,
		},
	}).
		ChartYDomain(categories).
		ChartXScale(&ui.Chart3DNumericDomain{Lower: -maxAbs * 1.15, Upper: maxAbs * 1.15}, ui.Chart3DScaleAutomatic).
		ChartXNumericAxis(percentAxisValue)
	return ui.VStack(
		ui.Text("Delta vs baseline (%)"),
		chart.Frame(nil, &height, ui.AlignCenter),
	).Alignment(ui.HorizontalLeading).View
}

func deltaMarks(table tableView) ([]ui.CategoryIntervalSeries, []string, []ui.ChartIntervalAnnotation, float64) {
	series := make([]ui.CategoryIntervalSeries, max(0, len(table.Configs)-1))
	for i := range series {
		series[i].Name = table.Configs[i+1]
	}
	maxAbs := table.Domain.MaxDelta
	categories := make([]string, 0, len(table.Rows))
	var annotations []ui.ChartIntervalAnnotation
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
			placement, offset := ui.ChartAnnotationTrailing, 8.0
			if cell.DeltaPct < 0 {
				start, end = cell.DeltaPct, 0
				placement, offset = ui.ChartAnnotationLeading, -8
			}
			if shouldAnnotateDelta(table, cell) {
				annotations = append(annotations, ui.ChartIntervalAnnotation{
					Series: i, Index: len(series[i].Ranges), Target: ui.ChartAnnotationRange,
					Text: formatDeltaPercent(cell.DeltaPct), Placement: placement, OffsetX: offset, FitPlot: true,
				})
			}
			series[i].Ranges = append(series[i].Ranges, ui.CategoryRange{Category: category, Start: start, End: end})
		}
	}
	if maxAbs == 0 {
		maxAbs = 0.01
	}
	return series, categories, annotations, maxAbs
}
