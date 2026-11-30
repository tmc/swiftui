//go:build darwin && arm64

package main

import (
	"fmt"
	"math"
	"strings"

	ui "github.com/tmc/swiftui"
)

func benchH(spacing float64, views ...ui.Viewable) ui.View {
	return ui.HStack(views...).Spacing(spacing).View
}

func benchV(spacing float64, views ...ui.Viewable) ui.View {
	return ui.VStack(views...).Spacing(spacing).View
}

func benchVLeading(spacing float64, views ...ui.Viewable) ui.View {
	return ui.VStack(views...).Alignment(ui.HorizontalLeading).Spacing(spacing).View
}

func benchRow(views ...ui.Viewable) ui.View { return ui.HStack(views...).View }
func benchZ(views ...ui.Viewable) ui.View   { return ui.ZStack(views...).View }

func surfaceFillColor() ui.Color { return ui.ColorPrimary.Opacity(0.04) }
func cellFillColor() ui.Color    { return ui.ColorPrimary.Opacity(0.035) }
func plotFillColor() ui.Color    { return ui.ColorPrimary.Opacity(0.03) }
func plotBorderColor() ui.Color  { return ui.ColorPrimary.Opacity(0.14) }
func trackFillColor() ui.Color   { return ui.ColorPrimary.Opacity(0.08) }

// semanticChangeColor returns an adaptive system color with legible contrast
// in both Light and Dark appearances.
func semanticChangeColor(change int) ui.Color {
	switch change {
	case 1:
		return ui.ColorGreen
	case -1:
		return ui.ColorRed
	default:
		return ui.ColorSecondary
	}
}

func changeTintColor(change int, alpha float64) ui.Color {
	switch change {
	case 1:
		return ui.ColorGreen.Opacity(alpha)
	case -1:
		return ui.ColorOrange.Opacity(alpha)
	default:
		return ui.ColorPrimary.Opacity(alpha)
	}
}

func tableValueColumnWidth(n int) float64 {
	switch {
	case n >= 6:
		return 96
	case n == 5:
		return 112
	case n == 4:
		return 132
	case n == 3:
		return 156
	default:
		return 184
	}
}

func isHigherBetterUnit(metric string) bool {
	u := strings.ToLower(strings.TrimSpace(metric))
	if u == "" {
		return false
	}
	if strings.HasSuffix(u, "/s") || strings.HasSuffix(u, "/sec") {
		return true
	}
	for _, token := range []string{"qps", "throughput", "bandwidth", "ops/s", "tok/s", "req/s"} {
		if strings.Contains(u, token) {
			return true
		}
	}
	return false
}

func summaryChangeFromDelta(metric, delta string) int {
	sign := 0
	switch {
	case strings.HasPrefix(delta, "+"):
		sign = 1
	case strings.HasPrefix(delta, "-"):
		sign = -1
	default:
		return 0
	}
	if isHigherBetterUnit(metric) {
		return sign
	}
	return -sign
}

func overviewStrip(view comparisonView, prefs displayPrefs) ui.View {
	lines := make([]ui.Viewable, 0, 6)
	tokens := make([]ui.Viewable, 0, 8)
	if prefs.ShowSummaryCards {
		tokens = append(tokens, compactStatColor("rows", fmt.Sprintf("%d", view.Rows), ui.ColorGray))
		if view.HasStreaming {
			tokens = append(tokens, compactStatColor("stream", fmt.Sprintf("%d", view.LiveResults), ui.ColorOrange))
		}
	}
	if prefs.ShowChangeBar && view.Compared > 0 {
		tokens = append(tokens,
			compactStatColor("compared", fmt.Sprintf("%d", view.Compared), ui.ColorBlue),
			compactStatColor("wins", fmt.Sprintf("%d", view.Improved), ui.ColorGreen),
			compactStatColor("losses", fmt.Sprintf("%d", view.Regressed), ui.ColorOrange),
			compactStatColor("flat", fmt.Sprintf("%d", view.Unchanged), ui.ColorGray),
		)
	}
	if len(view.Warnings) > 0 {
		tokens = append(tokens, compactStatColor("warnings", fmt.Sprintf("%d", len(view.Warnings)), ui.ColorOrange))
	}
	if len(tokens) > 0 {
		lines = append(lines, benchH(6, append(tokens, ui.Spacer())...))
	}
	lines = append(lines,
		benchRow(
			ui.Text(modeSummary(view)+" • "+analysisOptionSummary(view.Options)).
				Font(ui.FontCaption2).
				ForegroundStyleNamed("secondary").
				LineLimit(1),
			ui.Spacer(),
		),
	)
	if prefs.ShowChangeBar {
		if view.Compared == 0 {
			lines = append(lines,
				benchRow(
					ui.Text("Deltas appear when benchstat can compare populated columns against the first baseline column.").
						Font(ui.FontCaption2).
						ForegroundStyleNamed("tertiary"),
					ui.Spacer(),
				),
			)
		} else {
			lines = append(lines, stackedChangeBar(view.Improved, view.Regressed, view.Unchanged))
		}
	}
	if len(view.Warnings) > 0 {
		lines = append(lines, warningsBanner(view.Warnings))
	}
	if prefs.ShowHighlights && len(view.Highlights) > 0 {
		for _, highlight := range view.Highlights {
			lines = append(lines, highlightLine(highlight))
		}
	}
	return benchVLeading(6, lines...).
		Padding(10).
		BackgroundColor(surfaceFillColor()).
		CornerRadius(10).
		FillWidth()
}

func analysisOptionSummary(opts analysisOptions) string {
	parts := []string{
		"filter " + opts.Filter,
		"table " + opts.Table,
		"row " + opts.Row,
		"col " + opts.Col,
		"α " + trimFloat(opts.Alpha),
		"CI " + formatConfidence(opts.Confidence),
	}
	if opts.Ignore != "" {
		parts = append(parts, "ignore "+opts.Ignore)
	}
	if opts.Format != formatDashboard {
		parts = append(parts, "view "+strings.ToUpper(opts.Format))
	}
	return strings.Join(parts, " • ")
}

func warningsBanner(warnings []string) ui.View {
	const maxShown = 4
	items := make([]ui.Viewable, 0, min(len(warnings), maxShown)+2)
	items = append(items,
		ui.Text("Warnings").
			Font(ui.FontCaption2).
			FontWeight(ui.WeightSemibold).
			ForegroundStyle(ui.ColorOrange),
	)
	for i, w := range warnings {
		if i >= maxShown {
			items = append(items,
				ui.Textf("+%d more warnings", len(warnings)-maxShown).
					Font(ui.FontCaption2).
					ForegroundStyleNamed("secondary"),
			)
			break
		}
		items = append(items,
			ui.Text("• "+w).
				Font(ui.FontCaption2).
				ForegroundStyleNamed("secondary").
				MultilineTextAlignment(ui.TextAlignmentLeading).
				LineLimit(2),
		)
	}
	return benchVLeading(2, items...).
		Padding(8).
		FillWidthAligned(ui.AlignLeading).
		BackgroundColor(ui.ColorOrange.Opacity(0.10)).
		CornerRadius(8)
}

func comparisonHeaderRow(table tableView) ui.View {
	views := []ui.Viewable{headerText("Benchmark", 0)}
	width := tableValueColumnWidth(len(table.Configs))
	for _, config := range table.Configs {
		views = append(views, headerText(config, width))
	}
	return benchH(12, views...).Padding(6)
}

func comparisonRow(table tableView, row rowView, prefs displayPrefs) ui.View {
	views := []ui.Viewable{
		benchmarkCell(table, row, prefs),
	}
	width := tableValueColumnWidth(len(table.Configs))
	for _, cell := range row.Cells {
		views = append(views, metricCellView(cell, width))
	}
	padding := 8.0
	if prefs.CompactRows {
		padding = 5
	}
	return benchH(12, views...).
		Padding(padding).
		BackgroundColor(changeTintColor(row.Change, rowTint(table, row))).
		CornerRadius(10)
}

func summaryRow(table tableView) ui.View {
	views := []ui.Viewable{
		ui.Text(table.Summary.Label).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			ForegroundStyleNamed("secondary").
			FillWidthAligned(ui.AlignLeading),
	}
	width := tableValueColumnWidth(len(table.Configs))
	for _, cell := range table.Summary.Cells {
		views = append(views, summaryCellViewBox(cell, table.Metric, width))
	}
	return benchH(12, views...).
		Padding(8).
		BackgroundColor(surfaceFillColor()).
		CornerRadius(10)
}

func headerText(label string, width float64) ui.View {
	view := ui.Text(label).
		Font(ui.FontCaption).
		FontWeight(ui.WeightSemibold).
		ForegroundStyleNamed("secondary").
		LineLimit(1)
	if width > 0 {
		return view.Frame(ui.FrameOptions{Width: width, Alignment: ui.AlignLeading})
	}
	return view.FillWidthAligned(ui.AlignLeading)
}

func monoText(value string, width float64) ui.View {
	return ui.Text(value).
		Font(ui.FontCaption).
		ForegroundStyleNamed("secondary").
		MonospacedDigit().
		LineLimit(1).
		Frame(ui.FrameOptions{Width: width - 12, Alignment: ui.AlignLeading}).
		Padding(6).
		BackgroundColor(cellFillColor()).
		CornerRadius(6).
		FrameWidth(width)
}

func compactStatColor(label, value string, tint ui.Color) ui.View {
	return benchH(4,
		ui.Text(label).
			Font(ui.FontCaption2).
			ForegroundStyleNamed("secondary"),
		ui.Text(value).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			MonospacedDigit().
			LineLimit(1),
	).Padding(5).
		BackgroundColor(tint.Opacity(0.14)).
		CornerRadius(999)
}

func highlightLine(highlight highlightView) ui.View {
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
			ForegroundStyle(semanticChangeColor(highlight.Change)),
		ui.Text(label).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			LineLimit(1),
		ui.Text(highlight.Detail).
			Font(ui.FontCaption).
			MonospacedDigit().
			LineLimit(1),
		ui.Text(detail).
			Font(ui.FontCaption2).
			ForegroundStyleNamed("secondary").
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
		if row.SpreadPct > 0 && !math.IsInf(row.SpreadPct, 0) && !math.IsNaN(row.SpreadPct) {
			parts = append(parts, fmt.Sprintf("%s spread", formatPercent(row.SpreadPct)))
		}
		if row.Warning != "" {
			parts = append(parts, row.Warning)
		}
		if len(parts) > 0 {
			title = benchVLeading(2,
				title,
				benchRow(
					ui.Text(strings.Join(parts, " • ")).
						Font(ui.FontCaption2).
						ForegroundStyleNamed("secondary").
						LineLimit(1),
					ui.Spacer(),
				),
			)
		}
	}
	views := []ui.Viewable{title.FillWidth()}
	if table.HasComparisons {
		views = append(views, outcomePill(row.Change))
	}
	return benchH(10, views...).FillWidth()
}

func outcomePill(change int) ui.View {
	label := "steady"
	tint := ui.ColorGray
	switch change {
	case 1:
		label = "win"
		tint = ui.ColorGreen
	case -1:
		label = "loss"
		tint = ui.ColorOrange
	}
	return ui.Text(label).
		Font(ui.FontCaption2).
		FontWeight(ui.WeightSemibold).
		LineLimit(1).
		Padding(5).
		BackgroundColor(tint.Opacity(0.18)).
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
	tint := ui.ColorBlue
	if label == "stdin" {
		tint = ui.ColorOrange
	}
	return ui.Text(label).
		Font(ui.FontCaption2).
		FontWeight(ui.WeightSemibold).
		LineLimit(1).
		Padding(5).
		BackgroundColor(tint.Opacity(0.16)).
		CornerRadius(999)
}

func stackedChangeBar(improved, regressed, unchanged int) ui.View {
	total := improved + regressed + unchanged
	return ui.GeometryReader(func(proxy ui.GeometryProxy) ui.Viewable {
		width := proxy.Size().Width
		if width <= 0 {
			width = 320
		}
		if total == 0 {
			return ui.RoundedRectangle(999).
				ForegroundStyle(trackFillColor()).
				FrameSize(width, 10)
		}
		segments := make([]ui.Viewable, 0, 3)
		for _, segment := range []struct {
			count int
			color ui.Color
		}{
			{count: improved, color: ui.ColorGreen.Opacity(0.9)},
			{count: unchanged, color: ui.ColorGray.Opacity(0.55)},
			{count: regressed, color: ui.ColorOrange.Opacity(0.9)},
		} {
			if segment.count == 0 {
				continue
			}
			segments = append(segments,
				segment.color.View().
					FrameSize(width*float64(segment.count)/float64(total), 10),
			)
		}
		return benchH(0, segments...).
			BackgroundColor(trackFillColor()).
			CornerRadius(999)
	}).FrameHeight(10).FillWidth()
}

func metricCellView(cell valueCellView, width float64) ui.View {
	if !cell.HasValue {
		return monoText("n/a", width)
	}
	top := []ui.Viewable{
		ui.Text(cell.Value).
			Font(ui.FontCaption).
			FontWeight(ui.WeightSemibold).
			MonospacedDigit().
			LineLimit(1),
	}
	if cell.HasDelta {
		top = append(top,
			ui.Text(cell.Delta).
				Font(ui.FontCaption2).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit().
				LineLimit(1).
				ForegroundStyle(semanticChangeColor(cell.Change)),
		)
	}
	meta := []string{cell.Range}
	if cell.HasDelta && cell.Note != "" {
		meta = append(meta, cell.Note)
	}
	if cell.Warning != "" {
		meta = append(meta, cell.Warning)
	}
	return benchVLeading(2,
		benchH(6, append(top, ui.Spacer())...),
		benchRow(
			ui.Text(strings.Join(meta, " • ")).
				Font(ui.FontCaption2).
				ForegroundStyleNamed("secondary").
				LineLimit(1),
			ui.Spacer(),
		),
	).
		Padding(6).
		BackgroundColor(cellFillColor()).
		CornerRadius(6).
		FrameWidth(width)
}

func summaryCellViewBox(cell summaryCellView, metric string, width float64) ui.View {
	if !cell.HasValue && !cell.HasDelta {
		return monoText(" ", width)
	}
	top := []ui.Viewable{}
	if cell.HasValue {
		top = append(top,
			ui.Text(cell.Value).
				Font(ui.FontCaption).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit().
				LineLimit(1),
		)
	}
	meta := make([]string, 0, 2)
	if cell.HasDelta {
		change := summaryChangeFromDelta(metric, cell.Delta)
		top = append(top,
			ui.Text(cell.Delta).
				Font(ui.FontCaption2).
				FontWeight(ui.WeightSemibold).
				MonospacedDigit().
				LineLimit(1).
				ForegroundStyle(semanticChangeColor(change)),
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
					ForegroundStyleNamed("secondary").
					LineLimit(1),
				ui.Spacer(),
			),
		)
	}
	return benchVLeading(2, views...).
		Padding(6).
		BackgroundColor(cellFillColor()).
		CornerRadius(6).
		FrameWidth(width)
}

func previewPanel(view comparisonView) ui.View {
	title := "Benchstat Preview"
	switch view.Options.Format {
	case formatCSV:
		title = "CSV Preview"
	case formatText:
		title = "Text Preview"
	}
	preview := view.Preview
	if preview == "" {
		preview = "No output."
	}
	return ui.GroupBox(title,
		benchVLeading(8,
			benchRow(
				ui.Text("The preview follows the current benchstat filter and projection settings.").
					Font(ui.FontCaption).
					ForegroundStyleNamed("secondary"),
				ui.Spacer(),
				ui.CopyButton("Copy", preview).ButtonStyle(ui.ButtonStyleBordered),
			),
			ui.Text(preview).
				Font(ui.FontSystemDesign(11, ui.WeightRegular, ui.FontDesignMonospaced)).
				MultilineTextAlignment(ui.TextAlignmentLeading).
				LineLimit(0).
				FillWidthAligned(ui.AlignLeading),
		).Padding(12).FillWidthAligned(ui.AlignLeading),
	).FillWidth()
}

func errorPanel(message string) ui.View {
	return ui.GroupBox("Analysis Error",
		benchVLeading(8,
			ui.Text(message).
				Font(ui.FontSystemDesign(12, ui.WeightRegular, ui.FontDesignMonospaced)).
				ForegroundStyle(ui.ColorRed).
				MultilineTextAlignment(ui.TextAlignmentLeading).
				LineLimit(0).
				FillWidthAligned(ui.AlignLeading),
			ui.Text("Adjust the benchstat options and apply again.").
				Font(ui.FontCaption).
				ForegroundStyleNamed("secondary").
				FillWidthAligned(ui.AlignLeading),
		).Padding(12).FillWidthAligned(ui.AlignLeading),
	).FillWidth()
}
