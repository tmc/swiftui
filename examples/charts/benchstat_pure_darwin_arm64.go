//go:build darwin && arm64

package main

import (
	"fmt"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func benchstatCategories() []string {
	return []string{"router", "decoder", "kv-cache", "tokenize"}
}

func benchstatColors() []charts.ChartSeriesColor {
	return []charts.ChartSeriesColor{
		{Name: "old", Color: ui.ColorRGB(0.69, 0.73, 0.79)},
		{Name: "new", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
	}
}

func benchstatStockBars() ui.View {
	categories := benchstatCategories()
	rows := benchstatRuns()
	bars := make([]charts.CategoryGroupBar[int], 0, len(rows)*2)
	for _, row := range rows {
		bars = append(bars, charts.CategoryGroupBar[int]{Category: row.Name, Series: "old", Value: row.Old},
			charts.CategoryGroupBar[int]{Category: row.Name, Series: "new", Value: row.New})
	}
	chart := charts.GroupedCategoryBarChart("Benchmark", "ns/op", "Run", bars, 5).View().
		Apply(charts.XCategories(categories)).
		Apply(charts.YIntegerScalePadding(0, 280, 6, 10)).
		Apply(charts.XCategoryTicksAt(categories)).
		Apply(charts.YUnroundedGridStrideLabels(40)).
		Apply(charts.XAxisLabel("benchmark")).
		Apply(charts.YAxisLabel("ns/op")).
		Apply(charts.SeriesColors(benchstatColors())).
		Apply(charts.TopLegend(8))
	return showcasePlotChrome(chart, "grouped bars")
}

func benchstatStockDelta() ui.View {
	rows := benchstatRuns()
	points := make([]charts.CategoryScatterPoint, 0, len(rows))
	for _, row := range rows {
		delta := 100 * (float64(row.New-row.Old) / float64(row.Old))
		severity := "flat"
		if delta < -10 {
			severity = "win"
		}
		if delta > 5 {
			severity = "regress"
		}
		point := charts.CategoryScatterPoint{Category: row.Name, Series: severity, Value: delta}
		if row.Name == "tokenize" {
			point.Annotation = ui.Text(fmt.Sprintf("%.1f%% regression", delta)).Font(ui.FontCaption2).
				ForegroundStyleNamed("secondary").Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
		}
		points = append(points, point)
	}
	chart := charts.CategoryScatterChart("Benchmark", "Delta", "Delta", points, 62, -1, &charts.ChartGate{
		Label: "Zero", Value: 0, Color: ui.ColorRGB(0.69, 0.73, 0.79), Width: 1.4, Dash: []float64{4, 4},
	}).View().
		Apply(charts.XCategories(benchstatCategories())).
		Apply(charts.YScale(&charts.NumericDomain{Lower: -40, Upper: 20}, charts.ScaleSymmetricLog(3))).
		Apply(charts.XCategoryAxisLabels()).
		Apply(charts.YNumberGridValues([]float64{-30, -15, 0, 10})).
		Apply(charts.YAxisLabel("delta %")).
		Apply(charts.SeriesColors([]charts.ChartSeriesColor{
			{Name: "win", Color: ui.ColorRGB(0.23, 0.71, 0.37)},
			{Name: "flat", Color: ui.ColorRGB(0.92, 0.62, 0.21)},
			{Name: "regress", Color: ui.ColorRGB(0.86, 0.29, 0.28)},
		})).
		Apply(charts.LegendHidden())
	return showcasePlotChrome(chart, "delta strip on symmetric-log")
}

func benchstatStockUncertainty() ui.View {
	marker := ui.Circle().Overlay(ui.Circle().StrokeBorder(1.2).ForegroundStyle(ui.ColorRGB(0.96, 0.98, 1.0)))
	data := benchstatIntervals()
	rows := make([]charts.CategoryUncertainty, len(data))
	for i, item := range data {
		row := charts.CategoryUncertainty{Category: item.Name, Series: item.Run, Lower: item.Low, Mean: item.Mean, Upper: item.High}
		if item.Name == "router" && item.Run == "new" {
			row.Annotation = ui.Text("-31.9% wall-time").Font(ui.FontCaption2).MonospacedDigit()
		}
		rows[i] = row
	}
	chart := charts.CategoryUncertaintyChart("Benchmark", "ns/op", "Run", rows, 0.34, 76, marker).View().
		Apply(charts.XCategories(benchstatCategories())).
		Apply(charts.YScale(&charts.NumericDomain{Lower: 80, Upper: 280}, charts.ScaleType{})).
		Apply(charts.XCategoryTicks()).
		Apply(charts.YFormattedGridStride(40, func(value float64) string { return fmt.Sprintf("%.0f ns/op", value) })).
		Apply(charts.XAxisLabel("benchmark")).
		Apply(charts.YAxisLabel("mean with interval")).
		Apply(charts.SeriesColors(benchstatColors())).
		Apply(charts.SeriesSymbols([]charts.ChartSeriesSymbol{
			{Name: "old", Symbol: charts.ChartSymbolCircle},
			{Name: "new", Symbol: charts.ChartSymbolDiamond},
		})).
		Apply(charts.TopLegend(8))
	return showcasePlotChrome(chart, "error bars + formatted axis")
}

func benchstatStockCard() ui.View {
	card := showcaseCard{benchstatTitle, benchstatSummary, benchstatFeatures, benchstatStockBars(), chartWidth, tallChart}
	return card.contents(true,
		benchstatStockUncertainty().FrameSize(chartWidth, tallChart),
		benchstatStockDelta().FrameSize(chartWidth, shortChart))
}
