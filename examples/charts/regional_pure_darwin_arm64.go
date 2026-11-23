//go:build darwin && arm64 && !legacy

package main

import (
	"fmt"

	ui "github.com/tmc/swiftui/pure"
)

func regionalErrorsCard() showcaseCard {
	return showcaseCard{regionalErrorsTitle, regionalErrorsSummary, regionalErrorsFeatures, regionalErrorsStockChart(), chartWidth, tallChart}
}

func regionalErrorsStockChart() ui.View {
	data := regionalErrorData()
	palette := []ui.Color{
		ui.ColorRGB(0.86, 0.29, 0.28),
		ui.ColorRGB(0.87, 0.46, 0.21),
		ui.ColorRGB(0.92, 0.62, 0.21),
		ui.ColorRGB(0.11, 0.70, 0.84),
	}
	bars := make([]ui.StyledCategoryBar, len(data))
	colors := make([]ui.ChartSeriesColor, len(data))
	regions := make([]string, len(data))
	for i, row := range data {
		bar := ui.StyledCategoryBar{Category: row.Region, Value: row.Errors}
		if i == 0 {
			bar.Annotation = ui.Text(fmt.Sprintf("%d errors", row.Errors)).Font(ui.FontCaption2).
				SecondaryForegroundStyle().Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
		}
		bars[i] = bar
		colors[i] = ui.ChartSeriesColor{Name: row.Region, Color: palette[i]}
		regions[i] = row.Region
	}
	chart := ui.StyledCategoryBarChart("Region", "Errors", bars, 7).
		ChartXCategories(regions).
		ChartYIntegerScalePadding(0, 220, 0, 12).
		ChartXCategoryValues(regions).
		ChartYIntegerValues([]int{0, 50, 100, 150, 200}).
		ChartXAxisLabel("region").
		ChartYAxisLabel("errors / 5 min", ui.AxisLabelSpacing(4)).
		ChartSeriesColors(colors).
		ChartLegendHidden()
	return showcasePlotChrome(chart, "explicit category axis")
}
