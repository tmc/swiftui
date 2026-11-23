//go:build darwin && arm64 && !legacy

package main

import (
	"time"

	ui "github.com/tmc/swiftui/pure"
)

const (
	trainingLossWidth  = 760
	trainingLossHeight = 240
)

func trainingLossStockChart(initialOffset time.Duration) ui.View {
	start, data := trainingLossData()
	marks := make([]ui.DateChartMark, 0, len(data)*3+1)
	cyan := ui.ColorRGBA(0.11, 0.70, 0.84, 0.22)
	opacity := 0.85
	for _, row := range data {
		marks = append(marks,
			ui.DateChartMark{
				Kind: ui.DateAreaMark, At: row.At, YLabel: "Train", Value: row.Train, Color: &cyan,
				Interpolation: ui.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true,
				Opacity: &opacity, Blur: 0.45,
			},
			ui.DateChartMark{
				Kind: ui.DateLineMark, At: row.At, YLabel: "Loss", Value: row.Train, Series: "train",
				Interpolation: ui.DateInterpolationMonotone, StrokeWidth: 2.8,
			},
			ui.DateChartMark{
				Kind: ui.DateLineMark, At: row.At, YLabel: "Loss", Value: row.Valid, Series: "valid",
				Interpolation: ui.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3},
			},
		)
	}
	last := data[len(data)-1]
	note := ui.Text("valid 0.81").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	marks = append(marks, ui.DateChartMark{
		Kind: ui.DatePointMark, At: last.At, YLabel: "Loss", Value: last.Valid, Series: "valid", DiamondSize: 72, Annotation: &note,
	})
	chart := ui.DateSeriesChart("Time", "Series", ui.Chart3DTimeUnitMinute, marks).
		ChartXDateScale(ui.Chart3DDateDomain{Lower: start, Upper: last.At}, ui.Chart3DScaleType{}).
		ChartYScalePadding(ui.Chart3DNumericDomain{Lower: 0.55, Upper: 2.55}, 8, 8).
		ChartXHourMinuteAxis(20).
		ChartYDashedGridAxis(5).
		ChartXAxisLabel("wall clock").
		ChartYAxisLabel("cross-entropy").
		ChartSeriesColors([]ui.ChartSeriesColor{
			{Name: "train", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "valid", Color: ui.ColorRGB(0.92, 0.62, 0.21)},
		}).
		ChartTopLegend(8)
	return showcasePlotChrome(chart, "date scale + scroll window").
		ChartHorizontalDateScroll(start.Add(initialOffset), trainingLossVisibleSeconds*time.Second)
}
