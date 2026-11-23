//go:build chartssectorpure && chartsfullstock

package main

import (
	"fmt"

	ui "github.com/tmc/swiftui/pure"
)

func benchstatCategories() []string {
	return []string{"router", "decoder", "kv-cache", "tokenize"}
}

func benchstatColors() []ui.ChartSeriesColor {
	return []ui.ChartSeriesColor{
		{Name: "old", Color: ui.ColorRGB(0.69, 0.73, 0.79)},
		{Name: "new", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
	}
}

func benchstatStockBars() ui.View {
	categories := benchstatCategories()
	rows := benchstatRuns()
	bars := make([]ui.CategoryGroupBar[int], 0, len(rows)*2)
	for _, row := range rows {
		bars = append(bars, ui.CategoryGroupBar[int]{Category: row.Name, Series: "old", Value: row.Old},
			ui.CategoryGroupBar[int]{Category: row.Name, Series: "new", Value: row.New})
	}
	chart := ui.GroupedCategoryBarChart("Benchmark", "ns/op", "Run", bars, 5).
		ChartXCategories(categories).
		ChartYIntegerScalePadding(0, 280, 6, 10).
		ChartXCategoryTicksAt(categories).
		ChartYUnroundedGridStrideLabels(40).
		ChartXAxisLabel("benchmark").
		ChartYAxisLabel("ns/op").
		ChartSeriesColors(benchstatColors()).
		ChartTopLegend(8)
	return showcasePlotChrome(chart, "grouped bars")
}

func benchstatStockDelta() ui.View {
	rows := benchstatRuns()
	points := make([]ui.CategoryScatterPoint, 0, len(rows))
	for _, row := range rows {
		delta := 100 * (float64(row.New-row.Old) / float64(row.Old))
		severity := "flat"
		if delta < -10 {
			severity = "win"
		}
		if delta > 5 {
			severity = "regress"
		}
		point := ui.CategoryScatterPoint{Category: row.Name, Series: severity, Value: delta}
		if row.Name == "tokenize" {
			point.Annotation = ui.Text(fmt.Sprintf("%.1f%% regression", delta)).Font(ui.FontCaption2).
				SecondaryForegroundStyle().Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
		}
		points = append(points, point)
	}
	chart := ui.CategoryScatterChart("Benchmark", "Delta", "Delta", points, 62, -1, &ui.ChartGate{
		Label: "Zero", Value: 0, Color: ui.ColorRGB(0.69, 0.73, 0.79), Width: 1.4, Dash: []float64{4, 4},
	}).
		ChartXCategories(benchstatCategories()).
		ChartYScale(&ui.Chart3DNumericDomain{Lower: -40, Upper: 20}, ui.Chart3DScaleSymmetricLog(3)).
		ChartXCategoryAxisLabels().
		ChartYNumberGridValues([]float64{-30, -15, 0, 10}).
		ChartYAxisLabel("delta %").
		ChartSeriesColors([]ui.ChartSeriesColor{
			{Name: "win", Color: ui.ColorRGB(0.23, 0.71, 0.37)},
			{Name: "flat", Color: ui.ColorRGB(0.92, 0.62, 0.21)},
			{Name: "regress", Color: ui.ColorRGB(0.86, 0.29, 0.28)},
		}).
		ChartLegendHidden()
	return showcasePlotChrome(chart, "delta strip on symmetric-log")
}

func benchstatStockUncertainty() ui.View {
	marker := ui.Circle().Overlay(ui.CircleStrokeBorder(1.2).ForegroundStyle(ui.ColorRGB(0.96, 0.98, 1.0)))
	data := benchstatIntervals()
	rows := make([]ui.CategoryUncertainty, len(data))
	for i, item := range data {
		row := ui.CategoryUncertainty{Category: item.Name, Series: item.Run, Lower: item.Low, Mean: item.Mean, Upper: item.High}
		if item.Name == "router" && item.Run == "new" {
			row.Annotation = ui.Text("-31.9% wall-time").Font(ui.FontCaption2).MonospacedDigit()
		}
		rows[i] = row
	}
	chart := ui.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, marker).
		ChartXCategories(benchstatCategories()).
		ChartYScale(&ui.Chart3DNumericDomain{Lower: 80, Upper: 280}, ui.Chart3DScaleType{}).
		ChartXCategoryTicks().
		ChartYFormattedGridStride(40, func(value float64) string { return fmt.Sprintf("%.0f ns/op", value) }).
		ChartXAxisLabel("benchmark").
		ChartYAxisLabel("mean with interval").
		ChartSeriesColors(benchstatColors()).
		ChartSeriesSymbols([]ui.ChartSeriesSymbol{
			{Name: "old", Symbol: ui.ChartSymbolCircle},
			{Name: "new", Symbol: ui.ChartSymbolDiamond},
		}).
		ChartTopLegend(8)
	return showcasePlotChrome(chart, "error bars + formatted axis")
}

func benchstatStockCard() ui.View {
	card := showcaseCard{benchstatTitle, benchstatSummary, benchstatFeatures, benchstatStockBars(), chartWidth, tallChart}
	return card.contents(true,
		benchstatStockUncertainty().FrameSize(chartWidth, tallChart),
		benchstatStockDelta().FrameSize(chartWidth, shortChart))
}
