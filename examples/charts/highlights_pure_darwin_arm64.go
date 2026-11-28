//go:build darwin && arm64

package main

import ui "github.com/tmc/swiftui"

func highlightsStockCards() [4]showcaseCard {
	return [4]showcaseCard{trainingLossCard(), trainingThroughputCard(), tokenShareCard(), regionalErrorsCard()}
}

func highlightsStockScreen() ui.View {
	cards := highlightsStockCards()
	return showcaseScreen(highlightsTitle, highlightsSummary, highlightsBadges(),
		highlightsSection(highlightsFeatured, highlightsFeaturedSummary, cards[0].contents(true), cards[1].contents(false), cards[2].contents(false)),
		highlightsSection(highlightsFoundation, highlightsFoundationSummary, cards[3].contents(false), showcaseCoverageBand(highlightsCoverage, highlightsCoverageLines()...)))
}

func showcaseScreen(title, summary string, badges []string, sections ...ui.Viewable) ui.View {
	header := ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontTitle2).FontWeight(ui.WeightBold), ui.Spacer()),
		ui.HStack(ui.Text(summary).Font(ui.FontCallout).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer()),
		highlightsCapabilities(badges),
		ui.HStack(
			highlightsStat("Marks", "native composition"),
			highlightsStat("Scales", "typed and formatted"),
			highlightsStat("Use Cases", "ML + benchmarking + SRE"),
		).Spacing(10),
	).Spacing(10).Padding(16).
		BackgroundRoundedRect(ui.ColorRGBA(0.10, 0.13, 0.18, 0.92), 20).
		Border(ui.ColorRGBA(0.30, 0.34, 0.40, 0.25), 1).
		Shadow(ui.ColorRGBA(0, 0, 0, 0.18), 16, 0, 8)

	children := append([]ui.Viewable{header}, sections...)
	return ui.ScrollView(ui.VStack(children...).Spacing(18).Padding(20)).BackgroundStyle(ui.BackgroundWindow)
}

func highlightsSection(title, summary string, cards ...ui.Viewable) ui.View {
	header := ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontHeadline).FontWeight(ui.WeightSemibold), ui.Spacer()),
		ui.HStack(ui.Text(summary).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer()),
	).Spacing(4)
	return ui.VStack(append([]ui.Viewable{header}, cards...)...).Spacing(12).View
}

func highlightsCapabilities(badges []string) ui.View {
	var rows []ui.Viewable
	for len(badges) > 0 {
		n := min(3, len(badges))
		items := make([]ui.Viewable, 0, n+1)
		for _, badge := range badges[:n] {
			items = append(items, ui.Text(badge).Font(ui.FontCaption2).FontWeight(ui.WeightSemibold).
				ForegroundStyle(ui.ColorRGB(0.93, 0.95, 0.98)).Padding(7).
				BackgroundRoundedRect(ui.ColorRGBA(0.16, 0.20, 0.26, 0.92), 10))
		}
		badges = badges[n:]
		items = append(items, ui.Spacer())
		rows = append(rows, ui.HStack(items...).Spacing(8))
	}
	return ui.VStack(rows...).Spacing(8).View
}

func highlightsStat(title, value string) ui.View {
	return ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontCaption2).ForegroundStyleNamed("tertiary"), ui.Spacer()),
		ui.HStack(ui.Text(value).Font(ui.FontCallout).FontWeight(ui.WeightSemibold).LineLimit(0), ui.Spacer()),
	).Spacing(4).Padding(10).FillWidth().
		BackgroundRoundedRect(ui.ColorRGBA(0.12, 0.16, 0.22, 0.92), 12).
		Border(ui.ColorRGBA(0.82, 0.86, 0.92, 0.08), 1)
}

func showcaseCoverageBand(title string, lines ...string) ui.View {
	items := []ui.Viewable{
		ui.HStack(ui.Text(title).Font(ui.FontHeadline).FontWeight(ui.WeightSemibold), ui.Spacer()),
	}
	for _, text := range lines {
		items = append(items, ui.HStack(
			ui.ImageSystem("checkmark.circle.fill").ForegroundStyle(ui.ColorRGB(0.23, 0.71, 0.37)),
			ui.Text(text).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(0),
			ui.Spacer(),
		))
	}
	return ui.VStack(items...).Spacing(10).Padding(14).
		BackgroundRoundedRect(ui.ColorRGBA(0.08, 0.10, 0.14, 0.94), 18).
		Border(ui.ColorRGBA(0.82, 0.86, 0.92, 0.10), 1)
}
