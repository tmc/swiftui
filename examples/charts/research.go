//go:build darwin && arm64

package main

import (
	"fmt"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func showcaseShell(initialTab int) ui.View {
	selection := ui.NewState(initialTab)
	tabs := []ui.Viewable{
		ui.Text(highlightsTitle).Tag(0),
		ui.Text(researchTitle).Tag(1),
		ui.Text("Ops").Tag(2),
		ui.Text("3D").Tag(3),
		ui.Text(galleryTitle).Tag(4),
	}
	bar := ui.HStack(ui.Picker("Section", selection.Binding(), tabs...).PickerStyle(ui.PickerStyleSegmented).MaxFrame(520, 0), ui.Spacer()).
		Padding(16).BackgroundRoundedRect(ui.ColorRGBA(0.10, 0.13, 0.18, 0.94), 18).
		Border(ui.ColorRGBA(0.82, 0.86, 0.92, 0.08), 1)
	root := ui.DynamicView(selection, func(selected int) ui.View {
		switch selected {
		case 1:
			return researchScreen()
		case 2:
			return operationsScreen()
		case 3:
			return charts3DScreen()
		case 4:
			return galleryScreen()
		default:
			return highlightsScreen()
		}
	})
	return ui.VStack(bar, root.FillSize()).Spacing(0).Padding(14).BackgroundStyle(ui.BackgroundWindow)
}

func researchScreen() ui.View {
	badges := researchBadges()
	cards := []ui.Viewable{evaluationCard().contents(false), matrixCard().contents(false, matrixLegend()), trainingThroughputCard().contents(false)}
	cards = append(cards, showcaseCoverageBand(screenCoverageTitle, researchCoverageLines()...))
	return showcaseScreen(researchTitle, researchSummary, badges,
		highlightsSection(benchmarkingTitle, benchmarkingSummary, benchstatCard()),
		highlightsSection(evaluationTitle, evaluationSummary, cards...))
}

func operationsScreen() ui.View {
	badges := operationsBadges()
	cards := []ui.Viewable{regionalErrorsCard().contents(false), latencyDistributionCard().contents(false), backlogCard().contents(false), latencyEnvelopeCard().contents(false)}
	cards = append(cards, showcaseCoverageBand(screenCoverageTitle, operationsCoverageLines()...))
	return showcaseScreen(operationsTitle, operationsSummary, badges,
		highlightsSection(operationsLatencyTitle, operationsLatencySummary, latencyPercentileCard().contents(true)),
		highlightsSection(operationsCountsTitle, operationsCountsSummary, cards...))
}

func matrixCard() showcaseCard {
	return showcaseCard{matrixTitle, matrixSummary, matrixFeatures, matrixChart(), chartWidth, 260}
}

func matrixLegend() ui.View {
	line := func(text string) ui.Viewable {
		return ui.HStack(ui.Text(text).Font(ui.FontCaption2).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer())
	}
	return ui.VStack(line(matrixModelLegend), line(matrixTaskLegend)).Spacing(6).View
}

func matrixChart() ui.View {
	data, best := scoreMatrixData()
	cells := make([]charts.ChartMatrixCell, len(data))
	for i, cell := range data {
		r, g, b := scoreColorComponents(cell.Score)
		cells[i] = charts.ChartMatrixCell{X: cell.X, Y: cell.Y, Color: ui.ColorRGB(r, g, b)}
	}
	note := showcasePill(fmt.Sprintf("%s leads %.1f", best.Model, best.Score))
	point := charts.ChartMatrixHighlight{
		X: best.X, Y: best.Y, Color: ui.ColorRGB(0.98, 0.99, 1.0), Size: 116, ZIndex: 5, Annotation: note,
		Shadow: charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.26), Radius: 8, Y: 2},
	}
	chart := charts.ChartNumericMatrix("Model", "Task", cells, 0.42, 0.93, 6, point).View().
		Apply(charts.XScalePadding(charts.NumericDomain{Lower: 0.5, Upper: 4.5}, 14, 14)).
		Apply(charts.YScalePadding(charts.NumericDomain{Lower: 0.5, Upper: 6.3}, 14, 14)).
		Apply(charts.XNumberValues([]float64{1, 2, 3, 4})).
		Apply(charts.YNumberValues([]float64{1, 2, 3, 4, 5})).
		Apply(charts.XAxisLabel("model index")).
		Apply(charts.YAxisLabel("task index", charts.AxisLabelSpacing(4)))
	return showcasePlotChrome(chart, "rectangle grid")
}
