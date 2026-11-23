//go:build darwin && arm64 && !legacy

package main

import ui "github.com/tmc/swiftui/pure"

func trainingThroughputCard() showcaseCard {
	return showcaseCard{trainingThroughputTitle, trainingThroughputSummary, trainingThroughputFeatures, trainingThroughputStockChart(), 760, 240}
}

func trainingThroughputStockChart() ui.View {
	data := trainingThroughputData()
	rows := make([]ui.CategoryBarLineRow, len(data))
	stages := make([]string, len(data))
	for i, row := range data {
		stages[i] = row.Stage
		rows[i] = ui.CategoryBarLineRow{Category: row.Stage, Bar: row.Throughput, LineValue: row.LossX100}
	}
	amber := ui.ColorRGB(0.92, 0.62, 0.21)
	note := ui.Text("deploy gate: loss x100 <= 65").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	chart := ui.CategoryBarLineChart("Stage", "Level", rows, ui.CategoryBarLineStyle{
		BarColor: ui.ColorRGB(0.13, 0.63, 0.57), LineColor: amber, BarRadius: 6,
		LineTension: 0.2, LineWidth: 2.4,
		PointSize: 54, PointYOffset: -1, PointZIndex: 3,
		PointShadow: ui.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.22), Radius: 6, Y: 3},
	}, &ui.ChartGate{
		Label: "Gate", Value: 65, Width: 1.5, ZIndex: 4, Color: ui.ColorRGB(0.86, 0.29, 0.28),
		Dash: []float64{5, 4}, Annotation: note,
	})
	return showcasePlotChrome(chart.
		ChartXCategories(stages).
		ChartYScale(&ui.Chart3DNumericDomain{Lower: 0, Upper: 165}, ui.Chart3DScaleLinear).
		ChartXCategoryTicks().
		ChartYDashedGridStride(25).
		ChartXAxisLabel("optimizer step (x10)").
		ChartYAxisLabel("throughput k tok/s and loss x100").
		ChartSeriesColors([]ui.ChartSeriesColor{{Name: "loss", Color: amber}}).
		ChartLegendHidden(), "bar + line + rule composition")
}
