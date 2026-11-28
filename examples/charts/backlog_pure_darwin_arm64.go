//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func backlogCard() showcaseCard {
	return showcaseCard{backlogTitle, backlogSummary, backlogFeatures, backlogStockChart(), chartWidth, tallChart}
}

func backlogStockChart() ui.View {
	data := backlogData()
	points := make([]charts.ChartPoint, len(data))
	for i, sample := range data {
		points[i] = charts.ChartPoint{X: sample.Load, Y: sample.Backlog}
	}
	note := ui.Text("pager queue threshold").Font(ui.FontCaption2).ForegroundStyleNamed("secondary").Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	chart := charts.StyledLinePointChart("Load", "Backlog", points, charts.LinePointStyle{
		Color: ui.ColorRGB(0.55, 0.40, 0.86), Tension: 0.22, LineWidth: 2.6,
		Point: charts.ChartPointSymbol{Shape: charts.ChartSymbolAsterisk, Size: 76},
	}, &charts.ChartGate{
		Label: "Risk", Value: 160, Width: 1.5, Color: ui.ColorRGB(0.86, 0.29, 0.28),
		Dash: []float64{3, 4}, Annotation: note,
	}).View()
	return showcasePlotChrome(chart.
		Apply(charts.XIntegerScalePadding(1, 8, 10, 12)).
		Apply(charts.YPowerScalePadding(charts.NumericDomain{Lower: 0, Upper: 260}, 0.65, 8, 8)).
		Apply(charts.XAutomaticTickLabels(8)).
		Apply(charts.YMinimumStrideGrid(5, 40)).
		Apply(charts.XAxisLabel("load factor")).
		Apply(charts.YAxisLabel("queued requests")), "power-law compression")
}
