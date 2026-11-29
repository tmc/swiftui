//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func backlogCard() showcaseCard {
	return showcaseCard{backlogTitle, backlogSummary, backlogFeatures, backlogChart(), chartWidth, tallChart}
}

func backlogChart() ui.View {
	data := backlogData()
	points := make([]charts.ChartPoint, len(data))
	for i, sample := range data {
		points[i] = charts.ChartPoint{X: sample.Load, Y: sample.Backlog}
	}
	note := showcasePill("pager queue threshold").Offset(142, 0)
	chart := charts.StyledLinePointChart("Load", "Backlog", points, charts.LinePointStyle{
		Color: ui.ColorRGB(0.55, 0.40, 0.86), Tension: 0.22, LineWidth: 2.6,
		Point: charts.ChartPointSymbol{Shape: charts.ChartSymbolAsterisk, Size: 76},
	}, &charts.ChartGate{
		Label: "Risk", Value: 160, Width: 1.5, Color: ui.ColorRGB(0.86, 0.29, 0.28),
		Dash: []float64{3, 4}, Annotation: note,
	}).View()
	return showcasePlotChromeLeading(chart.
		Apply(charts.XIntegerScalePadding(1, 8, 10, 12)).
		Apply(charts.YPowerScalePadding(charts.NumericDomain{Lower: 0, Upper: 320}, 0.65, 8, 8)).
		Apply(charts.XAutomaticTickLabels(8)).
		Apply(charts.YMinimumStrideGrid(5, 40)).
		Apply(charts.XAxisLabel("load factor")).
		Apply(charts.YAxisLabel("queued requests", charts.AxisLabelSpacing(4))), "power-law compression")
}
