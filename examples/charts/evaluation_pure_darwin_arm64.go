//go:build darwin && arm64 && !legacy

package main

import ui "github.com/tmc/swiftui/pure"

func evaluationStockCard() showcaseCard {
	return showcaseCard{evaluationCardTitle, evaluationCardSummary, evaluationCardFeatures, evaluationStockChart(), chartWidth, tallChart}
}

func evaluationStockChart() ui.View {
	categories := []string{"MMLU", "GSM8K", "HumanEval", "DROP", "GPQA"}
	data := evaluationData()
	bars := make([]ui.CategoryGroupBar[float64], len(data))
	for i, item := range data {
		row := ui.CategoryGroupBar[float64]{Category: item.Task, Series: item.Model, Value: item.Score}
		if item.Task == "GPQA" && item.Model == "Nova-2" {
			row.Annotation = ui.Text("best frontier model").Font(ui.FontCaption2).
				SecondaryForegroundStyle().Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
		}
		bars[i] = row
	}
	chart := ui.GroupedCategoryBarChart("Task", "Score", "Model", bars, 5).
		ChartXCategories(categories).
		ChartYScalePadding(ui.Chart3DNumericDomain{Lower: 40, Upper: 96}, 8, 8).
		ChartXCategoryLabels(categories).
		ChartYGridStrideLabels(10).
		ChartXAxisLabel("evaluation task").
		ChartYAxisLabel("score %").
		ChartCategoricalSeriesColors([]ui.ChartSeriesColor{
			{Name: "Nova-2", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "Atlas-XL", Color: ui.ColorRGB(0.55, 0.40, 0.86)},
			{Name: "Base", Color: ui.ColorRGB(0.69, 0.73, 0.79)},
		}).
		ChartTopLegend(8)
	return showcasePlotChrome(chart, "style scale + grouped comparison")
}
