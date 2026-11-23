//go:build chartssectorpure

package main

import ui "github.com/tmc/swiftui/pure"

func latencyDistributionCard() showcaseCard {
	return showcaseCard{
		"Latency Distribution Summary",
		"Pre-bucketed bars model a histogram-like latency distribution while native reference lines call out p50, p95, and p99 cut points.",
		"BarMark, RuleMark, string buckets, square-root scale, AxisValueLabels, Annotation.",
		latencyDistributionStockChart(), chartWidth, tallChart,
	}
}

func latencyDistributionStockChart() ui.View {
	return showcasePlotChrome(latencyDistributionPlot(), "square-root histogram view")
}

func latencyDistributionPlot() ui.View {
	bars := []ui.CategoryBar{
		{Category: "0-25", Value: 880},
		{Category: "25-50", Value: 610},
		{Category: "50-75", Value: 390},
		{Category: "75-100", Value: 260},
		{Category: "100-150", Value: 170},
		{Category: "150-200", Value: 94},
		{Category: "200-300", Value: 46},
		{Category: "300+", Value: 18},
	}
	categories := make([]string, len(bars))
	for i, bar := range bars {
		categories[i] = bar.Category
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
