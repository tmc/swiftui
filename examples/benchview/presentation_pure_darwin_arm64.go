//go:build !benchviewlegacy

package main

import (
	"fmt"
	"strings"

	ui "github.com/tmc/swiftui/pure"
)

func benchH(spacing float64, views ...ui.Viewable) ui.View {
	return ui.HStack(views...).Spacing(spacing).View
}

func benchV(spacing float64, views ...ui.Viewable) ui.View {
	return ui.VStack(views...).Spacing(spacing).View
}

func benchRow(views ...ui.Viewable) ui.View { return ui.HStack(views...).View }
func benchZ(views ...ui.Viewable) ui.View   { return ui.ZStack(views...).View }

func overviewStrip(view comparisonView, prefs displayPrefs) ui.View {
	lines := make([]ui.Viewable, 0, 4)
	tokens := make([]ui.Viewable, 0, 8)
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
		lines = append(lines, benchH(8, append(tokens, ui.Spacer())...))
	}
	lines = append(lines, analysisOptionStrip(view.Options, len(view.Warnings)))
	lines = append(lines,
		benchRow(
			ui.Text(modeSummary(view)).
				Font(ui.FontCaption).
				SecondaryForegroundStyle(),
			ui.Spacer(),
		),
	)
	if prefs.ShowChangeBar {
		if view.Compared == 0 {
			lines = append(lines,
				benchRow(
					ui.Text("Deltas appear when benchstat can compare populated columns against the first baseline column.").
						Font(ui.FontCaption2).
						TertiaryForegroundStyle(),
					ui.Spacer(),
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
	return benchV(6, lines...).
		Padding(10).
		BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.03)).
		CornerRadius(10).
		MaxFrame(-1, 0)
}

func analysisOptionStrip(opts analysisOptions, warnings int) ui.View {
	tokens := []ui.Viewable{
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
	return benchH(8, append(tokens, ui.Spacer())...)
}

func comparisonHeaderRow(table tableView) ui.View {
	views := []ui.Viewable{headerText("Benchmark", 0)}
	width := valueColumnWidth(len(table.Configs))
	for _, config := range table.Configs {
		views = append(views, headerText(config, width))
	}
	return benchH(12, views...)
}

func comparisonRow(table tableView, row rowView, prefs displayPrefs) ui.View {
	r, g, b := changeColor(row.Change)
	views := []ui.Viewable{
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
	return benchH(12, views...).
		Padding(padding).
		BackgroundColor(ui.ColorRGBA(r, g, b, rowTint(table, row))).
		CornerRadius(10)
}

func summaryRow(table tableView) ui.View {
	views := []ui.Viewable{
		ui.Text(table.Summary.Label).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			SecondaryForegroundStyle().
			MaxFrame(-1, 0),
	}
	width := valueColumnWidth(len(table.Configs))
	for _, cell := range table.Summary.Cells {
		views = append(views, summaryCellViewBox(cell, width))
	}
	return benchH(12, views...).
		Padding(8).
		BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.03)).
		CornerRadius(10)
}

func headerText(label string, width float64) ui.View {
	view := ui.Text(label).
		Font(ui.FontCaption).
		FontWeight(ui.WeightSemibold).
		SecondaryForegroundStyle()
	if width > 0 {
		return view.Frame(&width, nil, ui.AlignCenter)
	}
	return view.MaxFrame(-1, 0)
}

func monoText(value string, width float64) ui.View {
	return benchZ(
		ui.RoundedRectangle(8).
			ForegroundStyle(ui.ColorRGBA(1, 1, 1, 0.04)).
			FrameSize(width, 30),
		ui.Text(value).
			Font(ui.FontCaption).
			MonospacedDigit().
			Frame(new(width-12), nil, ui.AlignCenter),
	)
}

func compactStat(label, value string, r, g, b float64) ui.View {
	return benchH(5,
		ui.Text(label).
			Font(ui.FontCaption2).
			SecondaryForegroundStyle(),
		ui.Text(value).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			MonospacedDigit().
			LineLimit(1),
	).Padding(6).
		BackgroundColor(ui.ColorRGBA(r, g, b, 0.14)).
		CornerRadius(999)
}

func highlightLine(highlight highlightView) ui.View {
	r, g, b := changeColor(highlight.Change)
	label, detail := benchmarkLabelParts(highlight.Benchmark)
	if detail == "" {
		detail = highlight.Metric
	} else {
		detail = detail + " • " + highlight.Metric
	}
	return benchH(8,
		ui.Text(highlight.Title).
			Font(ui.FontCaption2).
			FontWeight(ui.WeightSemibold).
			ForegroundStyle(ui.ColorRGBA(r, g, b, 1.0)),
		ui.Text(label).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			LineLimit(1),
		ui.Text(highlight.Detail).
			Font(ui.FontCaption).
			MonospacedDigit(),
		ui.Text(detail).
			Font(ui.FontCaption2).
			SecondaryForegroundStyle().
			LineLimit(1),
		ui.Spacer(),
	)
}

func benchmarkCell(table tableView, row rowView, prefs displayPrefs) ui.View {
	titleLabel, detailLabel := benchmarkLabelParts(row.Name)
	title := benchRow(
		ui.Text(titleLabel).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			LineLimit(1),
		ui.Spacer(),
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
			title = benchV(2,
				title,
				benchRow(
					ui.Text(strings.Join(parts, " • ")).
						Font(ui.FontCaption2).
						SecondaryForegroundStyle().
						LineLimit(1),
					ui.Spacer(),
				),
			)
		}
	}
	views := []ui.Viewable{title.MaxFrame(-1, 0)}
	if table.HasComparisons {
		views = append(views, outcomePill(row.Change))
	}
	return benchH(10, views...).MaxFrame(-1, 0)
}

func settingsLine(label, value string) ui.View {
	return benchRow(
		ui.Text(label).
			SecondaryForegroundStyle(),
		ui.Spacer(),
		ui.Text(value).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold),
	)
}

func outcomePill(change int) ui.View {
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
	return benchRow(
		ui.Text(label).
			Font(ui.FontCaption2).
			FontWeight(ui.WeightSemibold),
	).Padding(6).
		BackgroundColor(ui.ColorRGBA(r, g, b, 0.18)).
		CornerRadius(999)
}

func configChipRow(configs []string) ui.View {
	chips := make([]ui.Viewable, 0, len(configs))
	for _, config := range configs {
		chips = append(chips, configChip(config))
	}
	return benchH(6, chips...)
}

func configChip(label string) ui.View {
	r, g, b := 0.35, 0.65, 1.0
	if label == "stdin" {
		r, g, b = 0.95, 0.6, 0.2
	}
	return benchRow(
		ui.Text(label).
			Font(ui.FontCaption2).
			FontWeight(ui.WeightSemibold).
			LineLimit(1),
	).Padding(5).
		BackgroundColor(ui.ColorRGBA(r, g, b, 0.18)).
		CornerRadius(999)
}

func stackedChangeBar(improved, regressed, unchanged int, width float64) ui.View {
	total := improved + regressed + unchanged
	if total == 0 {
		return ui.RoundedRectangle(999).
			ForegroundStyle(ui.ColorRGBA(1, 1, 1, 0.06)).
			FrameSize(width, 10)
	}
	segments := make([]ui.Viewable, 0, 3)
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
			ui.ColorRGBA(segment.r, segment.g, segment.b, 0.9).View().
				FrameSize(width*float64(segment.count)/float64(total), 10),
		)
	}
	return benchH(0, segments...).
		BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.04)).
		CornerRadius(999)
}

func metricCellView(cell valueCellView, width float64) ui.View {
	if !cell.HasValue {
		return monoText("n/a", width)
	}
	top := []ui.Viewable{
		ui.Text(cell.Value).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			MonospacedDigit(),
	}
	if cell.HasDelta {
		r, g, b := changeColor(cell.Change)
		top = append(top,
			ui.Text(cell.Delta).
				Font(ui.FontCaption2).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit().
				ForegroundStyle(ui.ColorRGBA(r, g, b, 1.0)),
		)
	}
	meta := []string{cell.Range}
	if cell.HasDelta && cell.Note != "" {
		meta = append(meta, cell.Note)
	}
	if cell.Warning != "" {
		meta = append(meta, cell.Warning)
	}
	return benchV(1,
		benchH(6, append(top, ui.Spacer())...),
		benchRow(
			ui.Text(strings.Join(meta, " • ")).
				Font(ui.FontCaption2).
				SecondaryForegroundStyle().
				LineLimit(1),
			ui.Spacer(),
		),
	).
		Padding(6).
		BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.025)).
		CornerRadius(6).
		Frame(&width, nil, ui.AlignCenter)
}

func summaryCellViewBox(cell summaryCellView, width float64) ui.View {
	if !cell.HasValue && !cell.HasDelta {
		return monoText(" ", width)
	}
	top := []ui.Viewable{}
	if cell.HasValue {
		top = append(top,
			ui.Text(cell.Value).
				Font(ui.FontCaption).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit(),
		)
	}
	meta := make([]string, 0, 2)
	if cell.HasDelta {
		r, g, b := changeColor(changeFromDeltaLabel(cell.Delta))
		top = append(top,
			ui.Text(cell.Delta).
				Font(ui.FontCaption2).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit().
				ForegroundStyle(ui.ColorRGBA(r, g, b, 1.0)),
		)
	}
	if cell.Warning != "" {
		meta = append(meta, cell.Warning)
	}
	views := []ui.Viewable{
		benchH(6, append(top, ui.Spacer())...),
	}
	if len(meta) > 0 {
		views = append(views,
			benchRow(
				ui.Text(strings.Join(meta, " • ")).
					Font(ui.FontCaption2).
					SecondaryForegroundStyle().
					LineLimit(1),
				ui.Spacer(),
			),
		)
	}
	return benchV(1, views...).
		Padding(6).
		BackgroundColor(ui.ColorRGBA(1, 1, 1, 0.025)).
		CornerRadius(6).
		Frame(&width, nil, ui.AlignCenter)
}

func previewPanel(view comparisonView) ui.View {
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
	return ui.GroupBox(title,
		benchV(8,
			benchRow(
				ui.Text("The preview follows the current benchstat filter and projection settings.").
					Font(ui.FontCaption).
					SecondaryForegroundStyle(),
				ui.Spacer(),
			),
			ui.Text(preview).
				Font(ui.FontCaption).
				LineLimit(0),
		).Padding(12),
	).MaxFrame(-1, 0)
}

func errorPanel(message string) ui.View {
	return ui.GroupBox("Analysis Error",
		benchV(8,
			ui.Text(message).
				Font(ui.FontCallout).
				ForegroundStyle(ui.ColorRGBA(0.9, 0.5, 0.2, 1.0)),
			ui.Text("Adjust the benchstat options and apply again.").
				Font(ui.FontCaption).
				SecondaryForegroundStyle(),
		).Padding(12),
	).MaxFrame(-1, 0)
}
