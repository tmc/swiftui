//go:build darwin

package main

import (
	"fmt"
	"io"
	"math"
	"strings"
	"sync/atomic"

	"github.com/tmc/swiftui"
	swcharts "github.com/tmc/swiftui/charts"
)

func runBackend(report *reportSession, stdin io.Reader) error {
	inputs := report.inputs
	streamIndex := findStreamInput(inputs)
	windowWidth := benchviewWidth(len(inputs))

	updateTick := swiftui.NewIntState(0)
	var updateTicks atomic.Int64
	status := swiftui.NewStringState(initialStatus(inputs))
	liveCount := swiftui.NewIntState(0)
	inputCount := swiftui.NewIntState(len(inputs))
	sourceSummary := swiftui.NewStringState(summarizeInputs(inputs))
	streamSummary := swiftui.NewStringState(streamLabel(inputs))
	optionError := swiftui.NewStringState("")
	filterQuery := swiftui.NewStringState(defaultAnalysisOptions().Filter)
	tableProjection := swiftui.NewStringState(defaultAnalysisOptions().Table)
	rowProjection := swiftui.NewStringState(defaultAnalysisOptions().Row)
	colProjection := swiftui.NewStringState(defaultAnalysisOptions().Col)
	ignoreProjection := swiftui.NewStringState(defaultAnalysisOptions().Ignore)
	alphaInput := swiftui.NewStringState(trimFloat(defaultAnalysisOptions().Alpha))
	confidenceInput := swiftui.NewStringState(trimFloat(defaultAnalysisOptions().Confidence))
	formatMode := swiftui.NewIntState(formatIndex(defaultAnalysisOptions().Format))
	showSummaryCards := swiftui.NewIntState(1)
	showChangeBar := swiftui.NewIntState(1)
	showHighlights := swiftui.NewIntState(1)
	showAbsolute := swiftui.NewIntState(1)
	showDelta := swiftui.NewIntState(1)
	showRows := swiftui.NewIntState(1)
	showInsights := swiftui.NewIntState(1)
	compactRows := swiftui.NewIntState(1)
	rowLimit := swiftui.NewIntState(5)
	showDisplayControls := swiftui.NewIntState(0)
	rebuild := func(opts analysisOptions) {
		report.apply(opts)
		updateTick.Set(int(updateTicks.Add(1)))
	}
	applyOptions := func() {
		opts, err := parseAnalysisOptions(
			filterQuery.Get(),
			tableProjection.Get(),
			rowProjection.Get(),
			colProjection.Get(),
			ignoreProjection.Get(),
			alphaInput.Get(),
			confidenceInput.Get(),
			formatFromIndex(formatMode.Get()),
		)
		if err != nil {
			optionError.Set(err.Error())
			return
		}
		optionError.Set("")
		rebuild(opts)
	}
	resetOptions := func() {
		opts := defaultAnalysisOptions()
		filterQuery.Set(opts.Filter)
		tableProjection.Set(opts.Table)
		rowProjection.Set(opts.Row)
		colProjection.Set(opts.Col)
		ignoreProjection.Set(opts.Ignore)
		alphaInput.Set(trimFloat(opts.Alpha))
		confidenceInput.Set(trimFloat(opts.Confidence))
		formatMode.Set(formatIndex(opts.Format))
		optionError.Set("")
		rebuild(opts)
	}

	if streamIndex >= 0 {
		liveCount.Set(countBenchmarkLines(inputs[streamIndex].Data))
	}

	reloadFiles := func() {
		if err := report.reload(); err != nil {
			status.Set(fmt.Sprintf("reload error: %v", err))
			return
		}
		status.Set("Reloaded")
		updateTick.Set(int(updateTicks.Add(1)))
	}

	if streamIndex >= 0 {
		go func() {
			tick := updateTick.Get()
			report.stream(stdin, liveCount.Set, func(streamStatus string, err error) {
				status.Set(streamStatus)
				tick++
				updateTick.Set(tick)
				if err != nil {
					streamSummary.Set(err.Error())
				}
			})
		}()
	}

	bumpDisplay := func() {
		updateTick.Set(int(updateTicks.Add(1)))
	}
	return swiftui.Run(swiftui.App{Windows: []swiftui.WindowConfig{{
		Title:  "Benchview",
		Width:  windowWidth,
		Height: 720,
		Root: benchDashboardTab(
			report.snapshot,
			updateTick,
			inputCount,
			sourceSummary,
			status,
			liveCount,
			streamSummary,
			showSummaryCards,
			showChangeBar,
			showHighlights,
			showAbsolute,
			showDelta,
			showRows,
			showInsights,
			compactRows,
			rowLimit,
			showDisplayControls,
			optionError,
			filterQuery,
			tableProjection,
			rowProjection,
			colProjection,
			ignoreProjection,
			alphaInput,
			confidenceInput,
			formatMode,
			bumpDisplay,
			reloadFiles,
			applyOptions,
			resetOptions,
		),
	}}})
}

func benchDashboardTab(
	snapshot func() comparisonView,
	updateTick *swiftui.IntState,
	inputCount *swiftui.IntState,
	sourceSummary *swiftui.StringState,
	status *swiftui.StringState,
	liveCount *swiftui.IntState,
	streamSummary *swiftui.StringState,
	showSummaryCards, showChangeBar, showHighlights, showAbsolute, showDelta, showRows, showInsights, compactRows, rowLimit *swiftui.IntState,
	showDisplayControls *swiftui.IntState,
	optionError *swiftui.StringState,
	filterQuery, tableProjection, rowProjection, colProjection, ignoreProjection, alphaInput, confidenceInput *swiftui.StringState,
	formatMode *swiftui.IntState,
	onChange func(),
	onReload func(),
	onApplyOptions func(),
	onResetOptions func(),
) swiftui.View {
	content := swiftui.ScrollView(
		swiftui.VStackSpaced(14,
			swiftui.HStack(
				swiftui.VStackSpaced(4,
					swiftui.HStack(
						swiftui.Text("Benchview").
							Font(swiftui.FontTitle).
							FontWeight(swiftui.WeightBold),
						swiftui.Spacer(),
						swiftui.Button("Reload", func() {
							onReload()
						}).
							Padding(8).
							Background(swiftui.RGBA(1, 1, 1, 0.06)).
							CornerRadius(999),
						swiftui.Button("Options", func() {
							if showDisplayControls.Get() == 0 {
								showDisplayControls.Set(1)
							} else {
								showDisplayControls.Set(0)
							}
						}).
							Padding(8).
							Background(swiftui.RGBA(1, 1, 1, 0.06)).
							CornerRadius(999),
					),
				).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
			),
			metaStrip(updateTick, inputCount, sourceSummary, status, liveCount, streamSummary),

			swiftui.DynamicView(updateTick, func(_ int) swiftui.View {
				view := snapshot()
				prefs := currentDisplayPrefs(
					showSummaryCards,
					showChangeBar,
					showHighlights,
					showAbsolute,
					showDelta,
					showRows,
					showInsights,
					compactRows,
					rowLimit,
				)
				return renderDashboard(view, prefs)
			}),
		).Padding(20),
	)
	return content.Popover(showDisplayControls, optionsPopover(
		updateTick,
		optionError,
		filterQuery,
		tableProjection,
		rowProjection,
		colProjection,
		ignoreProjection,
		alphaInput,
		confidenceInput,
		formatMode,
		showSummaryCards,
		showChangeBar,
		showHighlights,
		showAbsolute,
		showDelta,
		showRows,
		showInsights,
		compactRows,
		rowLimit,
		onApplyOptions,
		onResetOptions,
		onChange,
	))
}

func renderDashboard(view comparisonView, prefs displayPrefs) swiftui.View {
	sections := make([]swiftui.Viewable, 0, 4)
	if prefs.ShowSummaryCards || prefs.ShowChangeBar || prefs.ShowHighlights {
		sections = append(sections, overviewStrip(view, prefs))
	}
	if view.Error != "" {
		sections = append(sections, errorPanel(view.Error))
	} else if view.Options.Format == formatDashboard {
		sections = append(sections, renderTables(view, prefs))
	} else {
		sections = append(sections, previewPanel(view))
	}
	return swiftui.VStackSpaced(12, sections...)
}

func overviewStrip(view comparisonView, prefs displayPrefs) swiftui.View {
	lines := make([]swiftui.Viewable, 0, 4)
	tokens := make([]swiftui.Viewable, 0, 8)
	if prefs.ShowSummaryCards {
		tokens = append(tokens, compactStat("rows", fmt.Sprintf("%d", view.Rows), 0.58, 0.62, 0.82))
		if view.HasStreaming {
			tokens = append(tokens, compactStat("stream", fmt.Sprintf("%d", view.LiveResults), 0.95, 0.6, 0.2))
		}
	}
	if prefs.ShowChangeBar && view.Compared > 0 {
		tokens = append(tokens,
			compactStat("compared", fmt.Sprintf("%d", view.Compared), 0.35, 0.65, 1.0),
			compactStat("wins", fmt.Sprintf("%d", view.Improved), 0.3, 0.8, 0.4),
			compactStat("losses", fmt.Sprintf("%d", view.Regressed), 0.9, 0.5, 0.2),
			compactStat("flat", fmt.Sprintf("%d", view.Unchanged), 0.58, 0.62, 0.82),
		)
	}
	if len(tokens) > 0 {
		lines = append(lines, swiftui.HStackSpaced(8, append(tokens, swiftui.Spacer())...))
	}
	lines = append(lines, analysisOptionStrip(view.Options, len(view.Warnings)))
	lines = append(lines,
		swiftui.HStack(
			swiftui.Text(modeSummary(view)).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
	)
	if prefs.ShowChangeBar {
		if view.Compared == 0 {
			lines = append(lines,
				swiftui.HStack(
					swiftui.Text("Deltas appear when benchstat can compare populated columns against the first baseline column.").
						Font(swiftui.FontCaption2).
						ForegroundStyleNamed("tertiary"),
					swiftui.Spacer(),
				),
			)
		} else {
			lines = append(lines, stackedChangeBar(view.Improved, view.Regressed, view.Unchanged, 560))
		}
	}
	if prefs.ShowHighlights && len(view.Highlights) > 0 {
		for _, highlight := range view.Highlights {
			lines = append(lines, highlightLine(highlight))
		}
	}
	return swiftui.VStackSpaced(6, lines...).
		Padding(10).
		Background(swiftui.RGBA(1, 1, 1, 0.03)).
		CornerRadius(10).
		MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func metaStrip(
	updateTick *swiftui.IntState,
	inputCount *swiftui.IntState,
	sourceSummary *swiftui.StringState,
	status *swiftui.StringState,
	liveCount *swiftui.IntState,
	streamSummary *swiftui.StringState,
) swiftui.View {
	return swiftui.DynamicView(updateTick, func(_ int) swiftui.View {
		tokens := []swiftui.Viewable{
			compactStat("inputs", fmt.Sprintf("%d", inputCount.Get()), 0.58, 0.62, 0.82),
		}
		if liveCount.Get() > 0 {
			tokens = append(tokens, compactStat("live", fmt.Sprintf("%d", liveCount.Get()), 0.95, 0.6, 0.2))
		}
		tokens = append(tokens, compactStat("status", status.Get(), 0.35, 0.65, 1.0))
		return swiftui.HStackSpaced(8,
			append(tokens,
				swiftui.Text(sourceSummary.Get()).
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary").
					LineLimit(1).
					AsView(),
				swiftui.Spacer(),
				swiftui.Text(streamSummary.Get()).
					Font(swiftui.FontCaption2).
					ForegroundStyleNamed("tertiary").
					LineLimit(1).
					AsView(),
			)...,
		).Padding(8).
			Background(swiftui.RGBA(1, 1, 1, 0.03)).
			CornerRadius(10)
	})
}

func analysisOptionStrip(opts analysisOptions, warnings int) swiftui.View {
	tokens := []swiftui.Viewable{
		compactStat("filter", opts.Filter, 0.42, 0.58, 0.94),
		compactStat("table", opts.Table, 0.62, 0.62, 0.82),
		compactStat("row", opts.Row, 0.62, 0.62, 0.82),
		compactStat("col", opts.Col, 0.62, 0.62, 0.82),
		compactStat("α", trimFloat(opts.Alpha), 0.35, 0.65, 1.0),
		compactStat("ci", formatConfidence(opts.Confidence), 0.35, 0.65, 1.0),
	}
	if opts.Ignore != "" {
		tokens = append(tokens, compactStat("ignore", opts.Ignore, 0.62, 0.62, 0.82))
	}
	if opts.Format != formatDashboard {
		tokens = append(tokens, compactStat("view", strings.ToUpper(opts.Format), 0.95, 0.6, 0.2))
	}
	if warnings > 0 {
		tokens = append(tokens, compactStat("warnings", fmt.Sprintf("%d", warnings), 0.9, 0.5, 0.2))
	}
	return swiftui.HStackSpaced(8, append(tokens, swiftui.Spacer())...)
}

func summaryStrip(view comparisonView) swiftui.View {
	tokens := []swiftui.Viewable{
		compactStat("rows", fmt.Sprintf("%d", view.Rows), 0.58, 0.62, 0.82),
	}
	if view.Compared > 0 {
		tokens = append(tokens,
			compactStat("compared", fmt.Sprintf("%d", view.Compared), 0.35, 0.65, 1.0),
			compactStat("wins", fmt.Sprintf("%d", view.Improved), 0.3, 0.8, 0.4),
			compactStat("losses", fmt.Sprintf("%d", view.Regressed), 0.9, 0.5, 0.2),
			compactStat("flat", fmt.Sprintf("%d", view.Unchanged), 0.58, 0.62, 0.82),
		)
	}
	if view.HasStreaming {
		tokens = append(tokens, compactStat("stream", fmt.Sprintf("%d", view.LiveResults), 0.95, 0.6, 0.2))
	}
	return swiftui.GroupBox("Summary",
		swiftui.VStackSpaced(6,
			swiftui.HStackSpaced(8, append(tokens, swiftui.Spacer())...),
			swiftui.HStack(
				swiftui.Text(modeSummary(view)).
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Spacer(),
			),
		).Padding(10),
	).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func currentDisplayPrefs(
	showSummaryCards, showChangeBar, showHighlights, showAbsolute, showDelta, showRows, showInsights, compactRows, rowLimit *swiftui.IntState,
) displayPrefs {
	return displayPrefs{
		ShowSummaryCards: showSummaryCards.Get() != 0,
		ShowChangeBar:    showChangeBar.Get() != 0,
		ShowHighlights:   showHighlights.Get() != 0,
		ShowAbsolute:     showAbsolute.Get() != 0,
		ShowDelta:        showDelta.Get() != 0,
		ShowRows:         showRows.Get() != 0,
		ShowInsights:     showInsights.Get() != 0,
		CompactRows:      compactRows.Get() != 0,
		RowLimit:         rowLimit.Get(),
	}
}

func changeOverview(view comparisonView) swiftui.View {
	if view.Compared == 0 {
		return swiftui.GroupBox("Change",
			swiftui.VStackSpaced(6,
				swiftui.Text("Comparison deltas appear when benchstat has populated columns beyond the baseline.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
			).Padding(10),
		).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}
	return swiftui.GroupBox("Change",
		swiftui.VStackSpaced(6,
			swiftui.HStack(
				swiftui.Text(fmt.Sprintf("%d compared rows", view.Compared)).
					Font(swiftui.FontCaption).
					FontWeight(swiftui.WeightSemibold).
					ForegroundStyleNamed("secondary"),
				swiftui.Spacer(),
				changeCountPill("Wins", view.Improved, 0.3, 0.8, 0.4),
				changeCountPill("Losses", view.Regressed, 0.9, 0.5, 0.2),
				changeCountPill("Flat", view.Unchanged, 0.58, 0.62, 0.82),
			),
			stackedChangeBar(view.Improved, view.Regressed, view.Unchanged, 560),
		).Padding(10),
	).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func highlightOverview(view comparisonView) swiftui.View {
	if len(view.Highlights) == 0 {
		return swiftui.GroupBox("Highlights",
			swiftui.VStackSpaced(6,
				swiftui.HStack(
					swiftui.Text(modeSummary(view)).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).Padding(10),
		).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}
	lines := make([]swiftui.Viewable, 0, len(view.Highlights)+1)
	lines = append(lines,
		swiftui.HStack(
			swiftui.Text(modeSummary(view)).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
	)
	for _, highlight := range view.Highlights {
		lines = append(lines, highlightLine(highlight))
	}
	return swiftui.GroupBox("Highlights",
		swiftui.VStackSpaced(5, lines...).Padding(10),
	).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func renderTables(view comparisonView, prefs displayPrefs) swiftui.View {
	if len(view.Tables) == 0 {
		return swiftui.GroupBox("Comparison",
			swiftui.VStackSpaced(8,
				swiftui.Text("Waiting for benchmark samples.").
					Font(swiftui.FontCallout),
				swiftui.Text("Provide one or more files, and use `-` or a pipe to stream stdin into the view.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
			).Padding(16),
		).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}

	groups := make([]swiftui.Viewable, 0, len(view.Tables))
	for _, table := range view.Tables {
		table := table
		displayTable := table
		if prefs.RowLimit > 0 && len(displayTable.Rows) > prefs.RowLimit {
			displayTable.Rows = append([]rowView(nil), displayTable.Rows[:prefs.RowLimit]...)
		}
		rows := make([]swiftui.Viewable, 0, len(displayTable.Rows)+4)
		rows = append(rows, metricSummary(displayTable, prefs))
		if len(displayTable.Rows) != len(table.Rows) {
			rows = append(rows,
				swiftui.HStack(
					swiftui.Text(fmt.Sprintf("Showing %d of %d rows", len(displayTable.Rows), len(table.Rows))).
						Font(swiftui.FontCaption2).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			)
		}
		if prefs.ShowRows {
			rows = append(rows, comparisonHeaderRow(displayTable))
			for _, row := range displayTable.Rows {
				rows = append(rows, swiftui.Divider())
				rows = append(rows, comparisonRow(displayTable, row, prefs))
			}
			if displayTable.Summary.Label != "" && len(displayTable.Summary.Cells) > 0 {
				rows = append(rows, swiftui.Divider())
				rows = append(rows, summaryRow(displayTable))
			}
		}
		groups = append(groups, swiftui.GroupBox(tableGroupTitle(displayTable),
			swiftui.VStackSpaced(6, rows...).Padding(10),
		).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset))
	}
	return swiftui.VStackSpaced(12, groups...)
}

func metricSummary(table tableView, prefs displayPrefs) swiftui.View {
	views := []swiftui.Viewable{
		swiftui.HStack(
			swiftui.Text(metricSummaryTitle(table)).
				Font(swiftui.FontCallout).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Spacer(),
			configChipRow(table.Configs),
		),
		swiftui.HStack(
			swiftui.Text(metricSubtitle(table)).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("secondary").
				LineLimit(1),
			swiftui.Spacer(),
		),
	}
	if prefs.ShowInsights {
		views = append(views,
			swiftui.HStack(
				swiftui.Text(table.Insight).
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary").
					LineLimit(1),
				swiftui.Spacer(),
			),
		)
	}
	if prefs.ShowAbsolute && shouldShowCharts(table) {
		if chart := benchmarkMetricChart(table); chart.Pointer() != 0 {
			views = append(views, chart)
		}
	}
	if prefs.ShowDelta && shouldShowCharts(table) {
		if chart := benchmarkDeltaChart(table); chart.Pointer() != 0 {
			views = append(views, chart)
		}
	}
	return swiftui.VStackSpaced(5, views...)
}

func comparisonHeaderRow(table tableView) swiftui.View {
	views := []swiftui.Viewable{headerText("Benchmark", 0)}
	width := valueColumnWidth(len(table.Configs))
	for _, config := range table.Configs {
		views = append(views, headerText(config, width))
	}
	return swiftui.HStackSpaced(12, views...)
}

func comparisonRow(table tableView, row rowView, prefs displayPrefs) swiftui.View {
	r, g, b := changeColor(row.Change)
	views := []swiftui.Viewable{
		benchmarkCell(table, row, prefs),
	}
	width := valueColumnWidth(len(table.Configs))
	for _, cell := range row.Cells {
		views = append(views, metricCellView(cell, width))
	}
	padding := 10.0
	if prefs.CompactRows {
		padding = 5
	}
	return swiftui.HStackSpaced(12, views...).
		Padding(padding).
		Background(swiftui.RGBA(r, g, b, rowTint(table, row))).
		CornerRadius(10)
}

func summaryRow(table tableView) swiftui.View {
	views := []swiftui.Viewable{
		swiftui.Text(table.Summary.Label).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			ForegroundStyleNamed("secondary").
			MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
	}
	width := valueColumnWidth(len(table.Configs))
	for _, cell := range table.Summary.Cells {
		views = append(views, summaryCellViewBox(cell, width))
	}
	return swiftui.HStackSpaced(12, views...).
		Padding(8).
		Background(swiftui.RGBA(1, 1, 1, 0.03)).
		CornerRadius(10)
}

func optionsPopover(
	updateTick *swiftui.IntState,
	optionError, filterQuery, tableProjection, rowProjection, colProjection, ignoreProjection, alphaInput, confidenceInput *swiftui.StringState,
	formatMode, showSummaryCards, showChangeBar, showHighlights, showAbsolute, showDelta, showRows, showInsights, compactRows, rowLimit *swiftui.IntState,
	onApplyOptions func(),
	onResetOptions func(),
	onChange func(),
) swiftui.View {
	return swiftui.ScrollView(
		swiftui.VStackSpaced(10,
			swiftui.HStack(
				swiftui.Text("Benchstat").
					Font(swiftui.FontHeadline).
					FontWeight(swiftui.WeightSemibold),
				swiftui.Spacer(),
			),
			swiftui.GroupBox("Analysis",
				swiftui.VStackSpaced(8,
					labeledField("Filter", filterQuery),
					labeledField("Table", tableProjection),
					labeledField("Row", rowProjection),
					labeledField("Col", colProjection),
					labeledField("Ignore", ignoreProjection),
					labeledField("Alpha", alphaInput),
					labeledField("Confidence", confidenceInput),
					swiftui.PickerSegmented("View", formatMode, segmentedOptions("Dashboard", "Text", "CSV"), func() {}).
						MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
					swiftui.HStackSpaced(8,
						swiftui.Button("Apply", onApplyOptions).
							Padding(8).
							Background(swiftui.RGBA(0.35, 0.65, 1.0, 0.18)).
							CornerRadius(999),
						swiftui.Button("Defaults", onResetOptions).
							Padding(8).
							Background(swiftui.RGBA(1, 1, 1, 0.06)).
							CornerRadius(999),
						swiftui.Spacer(),
					),
					swiftui.DynamicView(updateTick, func(_ int) swiftui.View {
						message := optionError.Get()
						if message == "" {
							return swiftui.Text("Defaults mirror benchstat: .config / .fullname / .file / * / α 0.05 / CI 95%.").
								Font(swiftui.FontCaption2).
								ForegroundStyleNamed("secondary").
								AsView()
						}
						return swiftui.Text(message).
							Font(swiftui.FontCaption2).
							ForegroundStyle(swiftui.RGBA(0.9, 0.5, 0.2, 1.0)).
							AsView()
					}),
				).Padding(10),
			),
			swiftui.GroupBox("Layout",
				swiftui.VStackSpaced(6,
					swiftui.Toggle("Summary", showSummaryCards, onChange),
					swiftui.Toggle("Change", showChangeBar, onChange),
					swiftui.Toggle("Highlights", showHighlights, onChange),
					swiftui.Toggle("Insights", showInsights, onChange),
				).Padding(10),
			),
			swiftui.GroupBox("Metrics",
				swiftui.VStackSpaced(6,
					swiftui.Toggle("Absolute", showAbsolute, onChange),
					swiftui.Toggle("Delta", showDelta, onChange),
					swiftui.Toggle("Rows", showRows, onChange),
					swiftui.Toggle("Compact", compactRows, onChange),
					swiftui.Stepper("Rows per metric", rowLimit, 3, 12, onChange),
				).Padding(10),
			),
			swiftui.GroupBox("Current",
				swiftui.DynamicView(updateTick, func(_ int) swiftui.View {
					prefs := currentDisplayPrefs(
						showSummaryCards,
						showChangeBar,
						showHighlights,
						showAbsolute,
						showDelta,
						showRows,
						showInsights,
						compactRows,
						rowLimit,
					)
					return swiftui.VStackSpaced(6,
						settingsLine("View", []string{"Dashboard", "Text", "CSV"}[clampIndex(formatMode.Get(), 3)]),
						settingsLine("Summary", onOffLabel(prefs.ShowSummaryCards)),
						settingsLine("Change", onOffLabel(prefs.ShowChangeBar)),
						settingsLine("Highlights", onOffLabel(prefs.ShowHighlights)),
						settingsLine("Absolute", onOffLabel(prefs.ShowAbsolute)),
						settingsLine("Delta", onOffLabel(prefs.ShowDelta)),
						settingsLine("Rows", onOffLabel(prefs.ShowRows)),
						settingsLine("Density", map[bool]string{true: "Compact", false: "Comfortable"}[prefs.CompactRows]),
						settingsLine("Per metric", fmt.Sprintf("%d", prefs.RowLimit)),
					).Padding(10)
				}),
			),
		).Padding(14),
	)
}

func labeledField(label string, state *swiftui.StringState) swiftui.View {
	return swiftui.VStackSpaced(4,
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.TextField(label, state, func() {}).
			MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
	)
}

func headerText(label string, width float64) swiftui.View {
	view := swiftui.Text(label).
		Font(swiftui.FontCaption).
		FontWeight(swiftui.WeightSemibold).
		ForegroundStyleNamed("secondary")
	if width > 0 {
		return view.Frame(width, 0).AsView()
	}
	return view.MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset).AsView()
}

func monoText(value string, width float64) swiftui.View {
	return swiftui.ZStack(
		swiftui.RoundedRectangle(8).
			Fill(swiftui.RGBA(1, 1, 1, 0.04)).
			Frame(width, 30).
			AsView(),
		swiftui.Text(value).
			Font(swiftui.FontCaption).
			MonospacedDigit().
			Frame(width-12, 0).
			AsView(),
	)
}

func compactStat(label, value string, r, g, b float64) swiftui.View {
	return swiftui.HStackSpaced(5,
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			ForegroundStyleNamed("secondary"),
		swiftui.Text(value).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			MonospacedDigit().
			LineLimit(1),
	).Padding(6).
		Background(swiftui.RGBA(r, g, b, 0.14)).
		CornerRadius(999)
}

func highlightLine(highlight highlightView) swiftui.View {
	r, g, b := changeColor(highlight.Change)
	label, detail := benchmarkLabelParts(highlight.Benchmark)
	if detail == "" {
		detail = highlight.Metric
	} else {
		detail = detail + " • " + highlight.Metric
	}
	return swiftui.HStackSpaced(8,
		swiftui.Text(highlight.Title).
			Font(swiftui.FontCaption2).
			FontWeight(swiftui.WeightSemibold).
			ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)),
		swiftui.Text(label).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			LineLimit(1),
		swiftui.Text(highlight.Detail).
			Font(swiftui.FontCaption).
			MonospacedDigit(),
		swiftui.Text(detail).
			Font(swiftui.FontCaption2).
			ForegroundStyleNamed("secondary").
			LineLimit(1),
		swiftui.Spacer(),
	)
}

func stringCard(icon, label, value, note string, r, g, b float64) swiftui.View {
	return swiftui.VStackSpaced(6,
		swiftui.HStack(
			swiftui.Image(icon).
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)).
				ImageScale(swiftui.ImageScaleSmall),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(value).
				Font(swiftui.FontTitle3).
				FontWeight(swiftui.WeightBold).
				LineLimit(1),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(note).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("tertiary"),
			swiftui.Spacer(),
		),
	).Padding(12).
		BackgroundStyle("regularMaterial").
		CornerRadius(12).
		MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func intCard(icon, label string, state *swiftui.IntState, note string, r, g, b float64) swiftui.View {
	return swiftui.VStackSpaced(6,
		swiftui.HStack(
			swiftui.Image(icon).
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)).
				ImageScale(swiftui.ImageScaleSmall),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.TextFrom(state).
				Font(swiftui.FontTitle3).
				FontWeight(swiftui.WeightBold).
				MonospacedDigit(),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(note).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("tertiary"),
			swiftui.Spacer(),
		),
	).Padding(12).
		BackgroundStyle("regularMaterial").
		CornerRadius(12).
		MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func stateStringCard(icon, label string, state *swiftui.StringState, note string, r, g, b float64) swiftui.View {
	return swiftui.VStackSpaced(6,
		swiftui.HStack(
			swiftui.Image(icon).
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)).
				ImageScale(swiftui.ImageScaleSmall),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.TextFromString(state).
				Font(swiftui.FontCallout).
				FontWeight(swiftui.WeightSemibold).
				LineLimit(1),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(note).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("tertiary"),
			swiftui.Spacer(),
		),
	).Padding(12).
		BackgroundStyle("regularMaterial").
		CornerRadius(12).
		MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func changeColor(change int) (float64, float64, float64) {
	switch change {
	case 1:
		return 0.3, 0.8, 0.4
	case -1:
		return 0.9, 0.5, 0.2
	default:
		return 0.62, 0.66, 0.74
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

func benchmarkMetricChart(table tableView) swiftui.View {
	if len(table.Rows) == 0 {
		return swiftui.ViewFromPointer(0)
	}
	if len(table.Configs) == 1 {
		return benchmarkSingleInputChart(table)
	}
	marks := make([]swcharts.Mark, 0, len(table.Rows)*len(table.Configs)*2)
	styles := make([]swcharts.StyleScaleEntry, 0, len(table.Configs))
	symbols := make([]swcharts.SymbolScaleEntry, 0, len(table.Configs))
	benchmarkOrder := make([]string, 0, len(table.Rows))
	maxValue := 0.0
	hasData := false
	for i, config := range table.Configs {
		styles = append(styles, swcharts.StyleScale(config, chartColor(i)))
		symbols = append(symbols, swcharts.SymbolScale(config, chartSymbol(i)))
	}
	for _, row := range table.Rows {
		label := chartRowLabel(row.Name)
		benchmarkOrder = append(benchmarkOrder, label)
		for i, config := range table.Configs {
			if i >= len(row.Cells) || !row.Cells[i].HasValue || !row.Cells[i].Stat.OK {
				continue
			}
			stat := row.Cells[i].Stat
			hasData = true
			maxValue = math.Max(maxValue, stat.Max)
			marks = append(marks,
				swcharts.ErrorBarMark(
					swcharts.XFloatRange("Spread", stat.Min, stat.Max),
					swcharts.YString("Benchmark", label),
					swcharts.HeightFixed(10),
				).
					PositionBy("Input", config).
					ForegroundStyleBy("Input", config).
					ExcludeFromLegend().
					Opacity(0.55).
					AccessibilityHidden(true),
				swcharts.PointMark(
					swcharts.XFloat("Mean", stat.Mean),
					swcharts.YString("Benchmark", label),
				).
					PositionBy("Input", config).
					ForegroundStyleBy("Input", config).
					SymbolBy("Input", config).
					SymbolDiameter(10).
					SymbolStroke(swiftui.RGBA(0.12, 0.12, 0.14, 0.9), 1).
					Opacity(0.95).
					AccessibilityLabel(fmt.Sprintf("%s %s", row.Name, config)).
					AccessibilityValue(row.Cells[i].Value),
			)
		}
	}
	if !hasData {
		return swiftui.ViewFromPointer(0)
	}
	if table.Domain.MaxValue > maxValue {
		maxValue = table.Domain.MaxValue
	}
	if maxValue <= 0 {
		maxValue = 1
	}
	height := 90.0 + float64(len(table.Rows))*30.0
	if height < 180 {
		height = 180
	}
	if height > 320 {
		height = 320
	}
	chart := swcharts.Chart(marks...).
		ChartForegroundStyleScale(styles...).
		ChartSymbolScale(symbols...).
		ChartLegend(metricLegend(table)).
		ChartXScaleDomain(swcharts.NumberDomain(0, maxValue*1.08)).
		ChartYScaleDomain(swcharts.CategoryDomain(benchmarkOrder...)).
		ChartXAxis(swcharts.AxisMarks(
			swcharts.AxisGridLines(),
			swcharts.AxisValueLabels(swcharts.CompactFormat(1)),
		)).
		ChartYAxis(swcharts.AxisMarks(
			swcharts.AxisLabels(),
		)).
		ChartXAxisLabel(table.Metric).
		ChartPlotStyle(
			swcharts.PlotBackgroundColor(swiftui.RGBA(1, 1, 1, 0.03)),
			swcharts.PlotBorder(swiftui.RGBA(1, 1, 1, 0.08), 1),
		)
	if chart.Pointer() == 0 {
		return swiftui.ViewFromPointer(0)
	}
	return chart.Frame(-1, height)
}

func benchmarkSingleInputChart(table tableView) swiftui.View {
	config := table.Configs[0]
	color := chartColor(0)
	marks := make([]swcharts.Mark, 0, len(table.Rows)*2)
	benchmarkOrder := make([]string, 0, len(table.Rows))
	maxValue := table.Domain.MaxValue
	if maxValue <= 0 {
		maxValue = 1
	}
	for i, row := range table.Rows {
		label := chartRowLabel(row.Name)
		benchmarkOrder = append(benchmarkOrder, label)
		if len(row.Cells) == 0 || !row.Cells[0].HasValue || !row.Cells[0].Stat.OK {
			continue
		}
		stat := row.Cells[0].Stat
		marks = append(marks,
			swcharts.ErrorBarMark(
				swcharts.XFloatRange("Spread", stat.Min, stat.Max),
				swcharts.YString("Benchmark", label),
				swcharts.HeightFixed(10),
			).
				ForegroundStyle(color).
				Opacity(0.55).
				AccessibilityHidden(true),
		)
		point := swcharts.PointMark(
			swcharts.XFloat("Mean", stat.Mean),
			swcharts.YString("Benchmark", label),
		).
			ForegroundStyle(color).
			Symbol(swcharts.SymbolCircle).
			SymbolDiameter(10).
			AccessibilityLabel(fmt.Sprintf("%s %s", row.Name, config)).
			AccessibilityValue(row.Cells[0].Value)
		if shouldAnnotateSingleInput(table, i) {
			point = point.TextAnnotation(row.Cells[0].Value, swcharts.AnnotationTrailing).
				AnnotationOffset(8, 0).
				AnnotationOverflow(swcharts.AnnotationOverflowFitPlot, swcharts.AnnotationOverflowFitPlot)
		}
		marks = append(marks, point)
	}
	height := 90.0 + float64(len(table.Rows))*28.0
	if height < 180 {
		height = 180
	}
	if height > 320 {
		height = 320
	}
	chart := swcharts.Chart(marks...).
		ChartLegend(swcharts.LegendHidden).
		ChartXScaleDomain(swcharts.NumberDomain(0, maxValue*1.08)).
		ChartYScaleDomain(swcharts.CategoryDomain(benchmarkOrder...)).
		ChartXAxis(swcharts.AxisMarks(
			swcharts.AxisGridLines(),
			swcharts.AxisValueLabels(swcharts.CompactFormat(1)),
		)).
		ChartYAxis(swcharts.AxisMarks(
			swcharts.AxisLabels(),
		)).
		ChartXAxisLabel(table.Metric).
		ChartPlotStyle(
			swcharts.PlotBackgroundColor(swiftui.RGBA(1, 1, 1, 0.03)),
			swcharts.PlotBorder(swiftui.RGBA(1, 1, 1, 0.08), 1),
		)
	if chart.Pointer() == 0 {
		return swiftui.ViewFromPointer(0)
	}
	return chart.Frame(-1, height)
}

func benchmarkDeltaChart(table tableView) swiftui.View {
	if !table.HasComparisons || len(table.Rows) == 0 {
		return swiftui.ViewFromPointer(0)
	}
	marks := make([]swcharts.Mark, 0, len(table.Rows)*len(table.Configs))
	styles := make([]swcharts.StyleScaleEntry, 0, max(0, len(table.Configs)-1))
	benchmarkOrder := make([]string, 0, len(table.Rows))
	maxAbs := 0.0
	for i := 1; i < len(table.Configs); i++ {
		styles = append(styles, swcharts.StyleScale(table.Configs[i], chartColor(i)))
	}
	for _, row := range table.Rows {
		label := chartRowLabel(row.Name)
		benchmarkOrder = append(benchmarkOrder, label)
		for i := 1; i < len(row.Cells); i++ {
			cell := row.Cells[i]
			if !cell.HasDelta {
				continue
			}
			maxAbs = math.Max(maxAbs, math.Abs(cell.DeltaPct))
			start, end := 0.0, cell.DeltaPct
			if cell.DeltaPct < 0 {
				start, end = cell.DeltaPct, 0
			}
			mark := swcharts.RangeBarMark(
				swcharts.XFloatRange("Delta", start, end),
				swcharts.YString("Benchmark", label),
			).
				PositionBy("Input", table.Configs[i]).
				ForegroundStyleBy("Input", table.Configs[i]).
				Opacity(0.9).
				CornerRadius(5).
				AccessibilityLabel(fmt.Sprintf("%s %s delta", row.Name, table.Configs[i])).
				AccessibilityValue(formatDeltaPercent(cell.DeltaPct))
			if shouldAnnotateDelta(table, cell) {
				position := swcharts.AnnotationTrailing
				offset := 8.0
				if cell.DeltaPct < 0 {
					position = swcharts.AnnotationLeading
					offset = -8
				}
				mark = mark.TextAnnotation(formatDeltaPercent(cell.DeltaPct), position).
					AnnotationOffset(offset, 0).
					AnnotationOverflow(swcharts.AnnotationOverflowFitPlot, swcharts.AnnotationOverflowFitPlot)
			}
			marks = append(marks, mark)
		}
	}
	if table.Domain.MaxDelta > maxAbs {
		maxAbs = table.Domain.MaxDelta
	}
	if maxAbs == 0 {
		maxAbs = 0.01
	}
	marks = append(marks,
		swcharts.ReferenceLineX(swcharts.NumberValue("Baseline", 0), "baseline").
			ForegroundStyle(swiftui.RGBA(1, 1, 1, 0.35)).
			LineStyle(swcharts.Stroke(1, 3, 3)).
			AccessibilityHidden(true),
	)
	height := 90.0 + float64(len(table.Rows))*26.0
	if height < 170 {
		height = 170
	}
	if height > 300 {
		height = 300
	}
	chart := swcharts.Chart(marks...).
		ChartForegroundStyleScale(styles...).
		ChartLegend(metricLegend(table)).
		ChartXScaleDomain(swcharts.NumberDomain(-maxAbs*1.15, maxAbs*1.15)).
		ChartYScaleDomain(swcharts.CategoryDomain(benchmarkOrder...)).
		ChartXAxis(swcharts.AxisMarks(
			swcharts.AxisGridLines(),
			swcharts.AxisValueLabels(swcharts.PercentFormat(0)),
		)).
		ChartYAxis(swcharts.AxisMarks(
			swcharts.AxisLabels(),
		)).
		ChartXAxisLabel("delta %").
		ChartPlotStyle(
			swcharts.PlotBackgroundColor(swiftui.RGBA(1, 1, 1, 0.02)),
			swcharts.PlotBorder(swiftui.RGBA(1, 1, 1, 0.08), 1),
		)
	if chart.Pointer() == 0 {
		return swiftui.ViewFromPointer(0)
	}
	return swiftui.VStackSpaced(6,
		swiftui.HStack(
			swiftui.Text("Delta vs baseline").
				Font(swiftui.FontCaption).
				FontWeight(swiftui.WeightSemibold).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		chart.Frame(-1, height),
	)
}

func chartColor(i int) swiftui.Color {
	palette := []swiftui.Color{
		swiftui.RGB(0.35, 0.65, 1.0),
		swiftui.RGB(0.95, 0.6, 0.2),
		swiftui.RGB(0.3, 0.8, 0.4),
		swiftui.RGB(0.88, 0.42, 0.52),
		swiftui.RGB(0.62, 0.66, 0.9),
		swiftui.RGB(0.5, 0.78, 0.78),
	}
	return palette[i%len(palette)]
}

func chartSymbol(i int) swcharts.SymbolKind {
	symbols := []swcharts.SymbolKind{
		swcharts.SymbolCircle,
		swcharts.SymbolDiamond,
		swcharts.SymbolTriangle,
		swcharts.SymbolSquare,
		swcharts.SymbolPentagon,
		swcharts.SymbolPlus,
	}
	return symbols[i%len(symbols)]
}

func benchmarkCell(table tableView, row rowView, prefs displayPrefs) swiftui.View {
	titleLabel, detailLabel := benchmarkLabelParts(row.Name)
	title := swiftui.HStack(
		swiftui.Text(titleLabel).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			LineLimit(1),
		swiftui.Spacer(),
	)
	if !prefs.CompactRows {
		parts := make([]string, 0, 3)
		if detailLabel != "" {
			parts = append(parts, detailLabel)
		}
		if row.SpreadPct > 0 {
			parts = append(parts, fmt.Sprintf("%s spread", formatPercent(row.SpreadPct)))
		}
		if row.Warning != "" {
			parts = append(parts, row.Warning)
		}
		if len(parts) > 0 {
			title = swiftui.VStackSpaced(2,
				title,
				swiftui.HStack(
					swiftui.Text(strings.Join(parts, " • ")).
						Font(swiftui.FontCaption2).
						ForegroundStyleNamed("secondary").
						LineLimit(1),
					swiftui.Spacer(),
				),
			)
		}
	}
	views := []swiftui.Viewable{title.MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)}
	if table.HasComparisons {
		views = append(views, outcomePill(row.Change))
	}
	return swiftui.HStackSpaced(10, views...).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func settingsLine(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).
			ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold),
	)
}

func onOffLabel(v bool) string {
	if v {
		return "On"
	}
	return "Off"
}

func outcomePill(change int) swiftui.View {
	label := "steady"
	r, g, b := 0.58, 0.62, 0.82
	switch change {
	case 1:
		label = "win"
		r, g, b = 0.3, 0.8, 0.4
	case -1:
		label = "loss"
		r, g, b = 0.9, 0.5, 0.2
	}
	return swiftui.HStack(
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			FontWeight(swiftui.WeightSemibold),
	).Padding(6).
		Background(swiftui.RGBA(r, g, b, 0.18)).
		CornerRadius(999)
}

func configChipRow(configs []string) swiftui.View {
	chips := make([]swiftui.Viewable, 0, len(configs))
	for _, config := range configs {
		chips = append(chips, configChip(config))
	}
	return swiftui.HStackSpaced(6, chips...)
}

func configChip(label string) swiftui.View {
	r, g, b := 0.35, 0.65, 1.0
	if label == "stdin" {
		r, g, b = 0.95, 0.6, 0.2
	}
	return swiftui.HStack(
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			FontWeight(swiftui.WeightSemibold).
			LineLimit(1),
	).Padding(5).
		Background(swiftui.RGBA(r, g, b, 0.18)).
		CornerRadius(999)
}

func changeCountPill(label string, count int, r, g, b float64) swiftui.View {
	return swiftui.HStackSpaced(4,
		swiftui.Text(fmt.Sprintf("%d", count)).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightBold).
			MonospacedDigit(),
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			ForegroundStyleNamed("secondary"),
	).Padding(6).
		Background(swiftui.RGBA(r, g, b, 0.14)).
		CornerRadius(999)
}

func stackedChangeBar(improved, regressed, unchanged int, width float64) swiftui.View {
	total := improved + regressed + unchanged
	if total == 0 {
		return swiftui.RoundedRectangle(999).
			Fill(swiftui.RGBA(1, 1, 1, 0.06)).
			Frame(width, 10).
			AsView()
	}
	segments := make([]swiftui.Viewable, 0, 3)
	for _, segment := range []struct {
		count int
		r     float64
		g     float64
		b     float64
	}{
		{count: improved, r: 0.3, g: 0.8, b: 0.4},
		{count: unchanged, r: 0.58, g: 0.62, b: 0.82},
		{count: regressed, r: 0.9, g: 0.5, b: 0.2},
	} {
		if segment.count == 0 {
			continue
		}
		segments = append(segments,
			swiftui.Rectangle().
				Fill(swiftui.RGBA(segment.r, segment.g, segment.b, 0.9)).
				Frame(width*float64(segment.count)/float64(total), 10).
				AsView(),
		)
	}
	return swiftui.HStackSpaced(0, segments...).
		Background(swiftui.RGBA(1, 1, 1, 0.04)).
		CornerRadius(999)
}

func highlightCard(highlight highlightView) swiftui.View {
	r, g, b := changeColor(highlight.Change)
	detail := highlight.Detail
	if highlight.Config != "" {
		detail = highlight.Config + " • " + detail
	}
	return swiftui.VStackSpaced(6,
		swiftui.HStack(
			swiftui.Text(highlight.Title).
				Font(swiftui.FontCaption).
				FontWeight(swiftui.WeightSemibold).
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(highlight.Benchmark).
				Font(swiftui.FontCallout).
				FontWeight(swiftui.WeightSemibold).
				LineLimit(1),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(highlight.Metric).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(detail).
				Font(swiftui.FontCaption2).
				MonospacedDigit(),
			swiftui.Spacer(),
		),
	).Padding(10).
		Background(swiftui.RGBA(r, g, b, 0.12)).
		CornerRadius(12).
		MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func metricLegend(table tableView) swcharts.LegendConfig {
	if len(table.Configs) <= 1 {
		return swcharts.LegendHidden
	}
	return swcharts.LegendCompact(swcharts.LegendPositionTop, swcharts.LegendAlignmentLeading)
}

func shouldAnnotateSingleInput(table tableView, index int) bool {
	if len(table.Rows) <= 4 {
		return true
	}
	return index < 3
}

func metricCellView(cell valueCellView, width float64) swiftui.View {
	if !cell.HasValue {
		return monoText("n/a", width)
	}
	top := []swiftui.Viewable{
		swiftui.Text(cell.Value).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			MonospacedDigit().
			AsView(),
	}
	if cell.HasDelta {
		r, g, b := changeColor(cell.Change)
		top = append(top,
			swiftui.Text(cell.Delta).
				Font(swiftui.FontCaption2).
				FontWeight(swiftui.WeightSemibold).
				MonospacedDigit().
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)).
				AsView(),
		)
	}
	meta := []string{cell.Range}
	if cell.HasDelta && cell.Note != "" {
		meta = append(meta, cell.Note)
	}
	if cell.Warning != "" {
		meta = append(meta, cell.Warning)
	}
	return swiftui.VStackSpaced(1,
		swiftui.HStackSpaced(6, append(top, swiftui.Spacer())...),
		swiftui.HStack(
			swiftui.Text(strings.Join(meta, " • ")).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("secondary").
				LineLimit(1),
			swiftui.Spacer(),
		),
	).
		Padding(6).
		Background(swiftui.RGBA(1, 1, 1, 0.025)).
		CornerRadius(6).
		Frame(width, 0)
}

func summaryCellViewBox(cell summaryCellView, width float64) swiftui.View {
	if !cell.HasValue && !cell.HasDelta {
		return monoText(" ", width)
	}
	top := []swiftui.Viewable{}
	if cell.HasValue {
		top = append(top,
			swiftui.Text(cell.Value).
				Font(swiftui.FontCaption).
				FontWeight(swiftui.WeightSemibold).
				MonospacedDigit().
				AsView(),
		)
	}
	meta := make([]string, 0, 2)
	if cell.HasDelta {
		r, g, b := changeColor(changeFromDeltaLabel(cell.Delta))
		top = append(top,
			swiftui.Text(cell.Delta).
				Font(swiftui.FontCaption2).
				FontWeight(swiftui.WeightSemibold).
				MonospacedDigit().
				ForegroundStyle(swiftui.RGBA(r, g, b, 1.0)).
				AsView(),
		)
	}
	if cell.Warning != "" {
		meta = append(meta, cell.Warning)
	}
	views := []swiftui.Viewable{
		swiftui.HStackSpaced(6, append(top, swiftui.Spacer())...),
	}
	if len(meta) > 0 {
		views = append(views,
			swiftui.HStack(
				swiftui.Text(strings.Join(meta, " • ")).
					Font(swiftui.FontCaption2).
					ForegroundStyleNamed("secondary").
					LineLimit(1),
				swiftui.Spacer(),
			),
		)
	}
	return swiftui.VStackSpaced(1, views...).
		Padding(6).
		Background(swiftui.RGBA(1, 1, 1, 0.025)).
		CornerRadius(6).
		Frame(width, 0)
}

func previewPanel(view comparisonView) swiftui.View {
	title := "Benchstat Preview"
	if view.Options.Format == formatCSV {
		title = "CSV Preview"
	} else if view.Options.Format == formatText {
		title = "Text Preview"
	}
	preview := view.Preview
	if preview == "" {
		preview = "No output."
	}
	return swiftui.GroupBox(title,
		swiftui.VStackSpaced(8,
			swiftui.HStack(
				swiftui.Text("The preview follows the current benchstat filter and projection settings.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Spacer(),
			),
			swiftui.Text(preview).
				Font(swiftui.FontCaption).
				LineLimit(0),
		).Padding(12),
	).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func errorPanel(message string) swiftui.View {
	return swiftui.GroupBox("Analysis Error",
		swiftui.VStackSpaced(8,
			swiftui.Text(message).
				Font(swiftui.FontCallout).
				ForegroundStyle(swiftui.RGBA(0.9, 0.5, 0.2, 1.0)),
			swiftui.Text("Adjust the benchstat options and apply again.").
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
		).Padding(12),
	).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
}

func segmentedOptions(labels ...string) swiftui.View {
	children := make([]swiftui.Viewable, 0, len(labels))
	for i, label := range labels {
		children = append(children, swiftui.Text(label).AsView().Tag(int32(i)))
	}
	return swiftui.VStack(children...)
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

func valueColumnWidth(n int) float64 {
	switch {
	case n >= 6:
		return 80
	case n >= 4:
		return 92
	default:
		return 108
	}
}
