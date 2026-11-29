//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func evaluationCard() showcaseCard {
	return showcaseCard{evaluationCardTitle, evaluationCardSummary, evaluationCardFeatures, evaluationChart(), chartWidth, tallChart}
}

func evaluationChart() ui.View {
	categories := []string{"MMLU", "GSM8K", "HumanEval", "DROP", "GPQA"}
	data := evaluationData()
	bars := make([]charts.CategoryGroupBar[float64], len(data))
	for i, item := range data {
		row := charts.CategoryGroupBar[float64]{Category: item.Task, Series: item.Model, Value: item.Score}
		if item.Task == "GPQA" && item.Model == "Nova-2" {
			row.Annotation = showcasePill("best frontier").Offset(-18, 0)
		}
		bars[i] = row
	}
	chart := charts.GroupedCategoryBarChart("Task", "Score", "Model", bars, 5).View().
		Apply(charts.XCategories(categories)).
		Apply(charts.YScalePadding(charts.NumericDomain{Lower: 0, Upper: 112}, 0, 8)).
		Apply(charts.XCategoryLabels(categories)).
		Apply(charts.YNumberGridLabels([]float64{0, 20, 40, 60, 80, 100})).
		Apply(charts.XAxisLabel("evaluation task")).
		Apply(charts.YAxisLabel("score %", charts.AxisLabelSpacing(4))).
		Apply(charts.CategoricalSeriesColors([]charts.ChartSeriesColor{
			{Name: "Nova-2", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "Atlas-XL", Color: ui.ColorRGB(0.55, 0.40, 0.86)},
			{Name: "Base", Color: ui.ColorRGB(0.69, 0.73, 0.79)},
		})).
		Apply(charts.TopLegend(8))
	return showcasePlotChrome(chart, "style scale + grouped comparison")
}
