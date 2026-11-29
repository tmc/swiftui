//go:build darwin && arm64

package main

import ui "github.com/tmc/swiftui"

func highlightsCards() [4]showcaseCard {
	return [4]showcaseCard{trainingLossCard(), trainingThroughputCard(), tokenShareCard(), regionalErrorsCard()}
}

func highlightsScreen() ui.View {
	cards := highlightsCards()
	return showcaseScreen(highlightsTitle, highlightsSummary, highlightsBadges(),
		highlightsSection(highlightsFeatured, highlightsFeaturedSummary, cards[0].contents(true), cards[1].contents(false), cards[2].contents(false)),
		highlightsSection(highlightsFoundation, highlightsFoundationSummary, cards[3].contents(false), composableSectorCard().contents(false), showcaseCoverageBand(highlightsCoverage, highlightsCoverageLines()...)))
}

func showcaseScreen(title, summary string, badges []string, sections ...ui.Viewable) ui.View {
	strokeColor := ui.ColorRGBA(0.50, 0.54, 0.62, 0.24)
	header := ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontTitle2).FontWeight(ui.WeightBold), ui.Spacer()),
		ui.HStack(ui.Text(summary).Font(ui.FontCallout).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer()),
		highlightsCapabilities(badges),
		ui.HStack(
			highlightsStat("Marks", "native composition"),
			highlightsStat("Scales", "typed and formatted"),
			highlightsStat("Use Cases", "ML + benchmarking + SRE"),
		).Spacing(10),
	).Spacing(12).Padding(18).
		BackgroundStyle(ui.BackgroundControl).
		ClipRoundedRect(18).
		Overlay(ui.RoundedRectangle(18).Stroke(strokeColor, 1)).
		Shadow(ui.ColorRGBA(0, 0, 0, 0.10), 12, 0, 4)

	children := append([]ui.Viewable{header}, sections...)
	return ui.ScrollView(ui.VStack(children...).Spacing(20).Padding(20)).BackgroundStyle(ui.BackgroundWindow)
}

func highlightsSection(title, summary string, cards ...ui.Viewable) ui.View {
	header := ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontTitle3).FontWeight(ui.WeightSemibold), ui.Spacer()),
		ui.HStack(ui.Text(summary).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer()),
	).Spacing(4)
	return ui.VStack(append([]ui.Viewable{header}, cards...)...).Spacing(12).View
}

func highlightsCapabilities(badges []string) ui.View {
	var rows []ui.Viewable
	for len(badges) > 0 {
		n := min(4, len(badges))
		items := make([]ui.Viewable, 0, n+1)
		for _, badge := range badges[:n] {
			items = append(items, ui.Text(badge).Font(ui.FontCaption2).FontWeight(ui.WeightSemibold).
				ForegroundStyle(ui.ColorRGB(0.20, 0.50, 0.96)).Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.20, 0.50, 0.96, 0.14), 8).
				Overlay(ui.RoundedRectangle(8).Stroke(ui.ColorRGBA(0.20, 0.50, 0.96, 0.28), 1)))
		}
		badges = badges[n:]
		items = append(items, ui.Spacer())
		rows = append(rows, ui.HStack(items...).Spacing(8))
	}
	return ui.VStack(rows...).Spacing(8).View
}

func highlightsStat(title, value string) ui.View {
	return ui.VStack(
		ui.HStack(ui.Text(title).Font(ui.FontCaption2).FontWeight(ui.WeightMedium).ForegroundStyleNamed("secondary"), ui.Spacer()),
		ui.HStack(ui.Text(value).Font(ui.FontCallout).FontWeight(ui.WeightSemibold).LineLimit(0), ui.Spacer()),
	).Spacing(4).Padding(12).FillWidth().
		BackgroundStyle(ui.BackgroundThinMaterial).
		ClipRoundedRect(12).
		Overlay(ui.RoundedRectangle(12).Stroke(ui.ColorRGBA(0.50, 0.54, 0.62, 0.20), 1))
}

func showcaseCoverageBand(title string, lines ...string) ui.View {
	items := []ui.Viewable{
		ui.HStack(ui.Text(title).Font(ui.FontHeadline).FontWeight(ui.WeightSemibold), ui.Spacer()),
	}
	for _, text := range lines {
		items = append(items, ui.HStack(
			ui.ImageSystem("checkmark.circle.fill").ForegroundStyle(ui.ColorRGB(0.20, 0.72, 0.38)),
			ui.Text(text).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(0),
			ui.Spacer(),
		).Spacing(8))
	}
	return ui.VStack(items...).Spacing(10).Padding(16).
		BackgroundStyle(ui.BackgroundControl).
		ClipRoundedRect(16).
		Overlay(ui.RoundedRectangle(16).Stroke(ui.ColorRGBA(0.50, 0.54, 0.62, 0.22), 1))
}
