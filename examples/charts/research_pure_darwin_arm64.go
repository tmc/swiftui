//go:build chartssectorpure

package main

import (
	"fmt"

	ui "github.com/tmc/swiftui/pure"
)

func showcaseStockShell() ui.View {
	selection := ui.NewState(0)
	tabs := []ui.Viewable{ui.Text(highlightsTitle).Tag(0), ui.Text(researchTitle).Tag(1), ui.Text("Ops").Tag(2)}
	bar := ui.HStack(ui.SegmentedPicker("Section", selection.Binding(), tabs...).MaxFrame(360, 0), ui.Spacer()).
		Padding(16).BackgroundRoundedRect(ui.ColorRGBA(0.10, 0.13, 0.18, 0.94), 18).
		Border(ui.ColorRGBA(0.82, 0.86, 0.92, 0.08), 1)
	root := ui.DynamicView(selection, func(selected int) ui.View {
		switch selected {
		case 1:
			return researchStockScreen()
		case 2:
			return operationsStockScreen()
		default:
			return highlightsStockScreen()
		}
	})
	return ui.VStack(bar, root.MaxFrame(-1, -1)).Spacing(0).Padding(14).BackgroundStyle("windowBackground")
}

func researchStockScreen() ui.View {
	badges := []string{"evaluation", "matrix"}
	cards := []ui.Viewable{evaluationStockCard().contents(false), matrixStockCard().contents(false, matrixStockLegend()), trainingThroughputCard().contents(false)}
	if fullShowcase {
		badges = researchBadges()
		cards = append(cards, showcaseCoverageBand(screenCoverageTitle, researchCoverageLines()...))
	}
	sections := append(showcaseBenchmarkSections(), highlightsSection(evaluationTitle, evaluationSummary, cards...))
	return showcaseScreen(researchTitle, researchSummary, badges, sections...)
}

func operationsStockScreen() ui.View {
	badges := []string{"latency", "counts", "power scale"}
	cards := []ui.Viewable{regionalErrorsCard().contents(false), latencyDistributionCard().contents(false), backlogCard().contents(false), latencyEnvelopeCard().contents(false)}
	if fullShowcase {
		badges = operationsBadges()
		cards = append(cards, showcaseCoverageBand(screenCoverageTitle, operationsCoverageLines()...))
	}
	return showcaseScreen(operationsTitle, operationsSummary, badges,
		highlightsSection(operationsLatencyTitle, operationsLatencySummary, latencyPercentileStockCard().contents(true)),
		highlightsSection(operationsCountsTitle, operationsCountsSummary, cards...))
}

func matrixStockCard() showcaseCard {
	return showcaseCard{matrixTitle, matrixSummary, matrixFeatures, matrixStockChart(), chartWidth, 260}
}

func matrixStockLegend() ui.View {
	line := func(text string) ui.Viewable {
		return ui.HStack(ui.Text(text).Font(ui.FontCaption2).SecondaryForegroundStyle().LineLimit(0), ui.Spacer())
	}
	return ui.VStack(line(matrixModelLegend), line(matrixTaskLegend)).Spacing(6).View
}

func matrixStockChart() ui.View {
	data, best := scoreMatrixData()
	cells := make([]ui.ChartMatrixCell, len(data))
	for i, cell := range data {
		r, g, b := scoreColorComponents(cell.Score)
		cells[i] = ui.ChartMatrixCell{X: cell.X, Y: cell.Y, Color: ui.ColorRGB(r, g, b)}
	}
	note := ui.Text(fmt.Sprintf("%s leads %.1f", best.Model, best.Score)).Font(ui.FontCaption2).
		SecondaryForegroundStyle().Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	point := ui.ChartMatrixHighlight{
		X: best.X, Y: best.Y, Color: ui.ColorRGB(0.98, 0.99, 1.0), Size: 116, ZIndex: 5, Annotation: note,
		Shadow: ui.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.26), Radius: 8, Y: 2},
	}
	chart := ui.ChartNumericMatrix("Model", "Task", cells, 0.42, 0.93, 6, point).
		ChartXScalePadding(ui.Chart3DNumericDomain{Lower: 0.5, Upper: 4.5}, 14, 14).
		ChartYScalePadding(ui.Chart3DNumericDomain{Lower: 0.5, Upper: 5.5}, 14, 14).
		ChartXNumberValues([]float64{1, 2, 3, 4}).
		ChartYNumberValues([]float64{1, 2, 3, 4, 5}).
		ChartXAxisLabel("model index").
		ChartYAxisLabel("task index", ui.AxisLabelSpacing(4))
	return showcasePlotChrome(chart, "rectangle grid")
}
