//go:build darwin && arm64 && !legacy

package main

import ui "github.com/tmc/swiftui/pure"

func backlogCard() showcaseCard {
	return showcaseCard{backlogTitle, backlogSummary, backlogFeatures, backlogStockChart(), chartWidth, tallChart}
}

func backlogStockChart() ui.View {
	data := backlogData()
	points := make([]ui.ChartPoint, len(data))
	for i, sample := range data {
		points[i] = ui.ChartPoint{X: sample.Load, Y: sample.Backlog}
	}
	note := ui.Text("pager queue threshold").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	chart := ui.StyledLinePointChart("Load", "Backlog", points, ui.LinePointStyle{
		Color: ui.ColorRGB(0.55, 0.40, 0.86), Tension: 0.22, LineWidth: 2.6,
		Point: ui.ChartPointSymbol{Shape: ui.ChartSymbolAsterisk, Size: 76},
	}, &ui.ChartGate{
		Label: "Risk", Value: 160, Width: 1.5, Color: ui.ColorRGB(0.86, 0.29, 0.28),
		Dash: []float64{3, 4}, Annotation: note,
	})
	return showcasePlotChrome(chart.
		ChartXIntegerScalePadding(1, 8, 10, 12).
		ChartYPowerScalePadding(ui.Chart3DNumericDomain{Lower: 0, Upper: 260}, 0.65, 8, 8).
		ChartXAutomaticTickLabels(8).
		ChartYMinimumStrideGrid(5, 40).
		ChartXAxisLabel("load factor").
		ChartYAxisLabel("queued requests"), "power-law compression")
}
