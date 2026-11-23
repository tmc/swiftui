//go:build darwin && arm64 && !legacy

package main

import ui "github.com/tmc/swiftui/pure"

func latencyDistributionCard() showcaseCard {
	return showcaseCard{
		latencyDistributionTitle,
		latencyDistributionSummary,
		latencyDistributionFeatures,
		latencyDistributionStockChart(), chartWidth, tallChart,
	}
}

func latencyDistributionStockChart() ui.View {
	return showcasePlotChrome(latencyDistributionPlot(), "square-root histogram view")
}

func latencyDistributionPlot() ui.View {
	rows := latencyDistributionData()
	bars := make([]ui.CategoryBar, len(rows))
	categories := make([]string, len(rows))
	for i, row := range rows {
		bars[i] = ui.CategoryBar{Category: row.Label, Value: row.Count}
		categories[i] = row.Label
	}
	rule := func(category, label string, color ui.Color) ui.CategoryRuleStyle {
		return ui.CategoryRuleStyle{
			CategoryRule: ui.CategoryRule{Label: "Percentile", Category: category},
			Color:        color, Width: 1.5, Dash: []float64{4, 3},
			Annotation: ui.Text(label).Font(ui.FontCaption2).MonospacedDigit(),
		}
	}
	return ui.CategoryDistributionChart("Bucket", "Count", bars, ui.ColorRGBA(0.23, 0.46, 0.94, 0.88), 5, []ui.CategoryRuleStyle{
		rule("50-75", "p50", ui.ColorRGB(0.23, 0.71, 0.37)),
		rule("100-150", "p95", ui.ColorRGB(0.92, 0.62, 0.21)),
		rule("200-300", "p99", ui.ColorRGB(0.86, 0.29, 0.28)),
	}).ChartXCategories(categories).
		ChartYIntegerScale(ui.Chart3DIntegerDomain{Lower: 0, Upper: 950}, ui.Chart3DScaleSquareRoot).
		ChartXCategoryTicksAt(categories).
		ChartYGridAxis(5).
		ChartXAxisLabel("latency bucket (ms)").
		ChartYAxisLabel("request count")
}
