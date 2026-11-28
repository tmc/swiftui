//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func trainingThroughputCard() showcaseCard {
	return showcaseCard{trainingThroughputTitle, trainingThroughputSummary, trainingThroughputFeatures, trainingThroughputStockChart(), 760, 240}
}

func trainingThroughputStockChart() ui.View {
	data := trainingThroughputData()
	rows := make([]charts.CategoryBarLineRow, len(data))
	stages := make([]string, len(data))
	for i, row := range data {
		stages[i] = row.Stage
		rows[i] = charts.CategoryBarLineRow{Category: row.Stage, Bar: row.Throughput, LineValue: row.LossX100}
	}
	amber := ui.ColorRGB(0.92, 0.62, 0.21)
	note := ui.Text("deploy gate: loss x100 <= 65").Font(ui.FontCaption2).ForegroundStyleNamed("secondary").Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	chart := charts.CategoryBarLineChart("Stage", "Level", rows, charts.CategoryBarLineStyle{
		BarColor: ui.ColorRGB(0.13, 0.63, 0.57), LineColor: amber, BarRadius: 6,
		LineTension: 0.2, LineWidth: 2.4,
		PointSize: 54, PointYOffset: -1, PointZIndex: 3,
		PointShadow: charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.22), Radius: 6, Y: 3},
	}, &charts.ChartGate{
		Label: "Gate", Value: 65, Width: 1.5, ZIndex: 4, Color: ui.ColorRGB(0.86, 0.29, 0.28),
		Dash: []float64{5, 4}, Annotation: note,
	}).View()
	return showcasePlotChrome(chart.
		Apply(charts.XCategories(stages)).
		Apply(charts.YScale(&charts.NumericDomain{Lower: 0, Upper: 165}, charts.ScaleLinear)).
		Apply(charts.XCategoryTicks()).
		Apply(charts.YDashedGridStride(25)).
		Apply(charts.XAxisLabel("optimizer step (x10)")).
		Apply(charts.YAxisLabel("throughput k tok/s and loss x100")).
		Apply(charts.SeriesColors([]charts.ChartSeriesColor{{Name: "loss", Color: amber}})).
		Apply(charts.LegendHidden()), "bar + line + rule composition")
}
