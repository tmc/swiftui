//go:build darwin && arm64

package main

import (
	"time"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

const (
	trainingLossWidth  = 760
	trainingLossHeight = 240
)

func trainingLossChart(_ time.Duration) ui.View {
	start, data := trainingLossData()
	marks := make([]charts.DateChartMark, 0, len(data)*3+1)
	cyan := ui.ColorRGBA(0.11, 0.70, 0.84, 0.22)
	opacity := 0.85
	for _, row := range data {
		marks = append(marks,
			charts.DateChartMark{
				Kind: charts.DateAreaMark, At: row.At, YLabel: "Train", Value: row.Train, Color: &cyan,
				Interpolation: charts.DateInterpolationCatmullRom, InterpolationValue: 0.45, AlignPlot: true,
				Opacity: &opacity, Blur: 0.45,
			},
			charts.DateChartMark{
				Kind: charts.DateLineMark, At: row.At, YLabel: "Loss", Value: row.Train, Series: "train",
				Interpolation: charts.DateInterpolationMonotone, StrokeWidth: 2.8,
			},
			charts.DateChartMark{
				Kind: charts.DateLineMark, At: row.At, YLabel: "Loss", Value: row.Valid, Series: "valid",
				Interpolation: charts.DateInterpolationCardinal, InterpolationValue: 0.15, StrokeWidth: 2, Dash: []float64{6, 3},
			},
		)
	}
	last := data[len(data)-1]
	note := showcasePill("valid 0.81")
	marks = append(marks, charts.DateChartMark{
		Kind: charts.DatePointMark, At: last.At, YLabel: "Loss", Value: last.Valid, Series: "valid", DiamondSize: 72, Annotation: &note,
	})
	chart := charts.DateSeriesChart("Time", "Series", charts.TimeUnitMinute, marks).View().
		Apply(charts.XDateScale(charts.DateDomain{Lower: start, Upper: last.At.Add(16 * time.Minute)}, charts.ScaleType{})).
		Apply(charts.YScalePadding(charts.NumericDomain{Lower: 0, Upper: 2.75}, 0, 8)).
		Apply(charts.XHourMinuteAxis(20)).
		Apply(charts.YDashedGridAxis(5)).
		Apply(charts.XAxisLabel("wall clock")).
		Apply(charts.YAxisLabel("cross-entropy", charts.AxisLabelSpacing(4))).
		Apply(charts.SeriesColors([]charts.ChartSeriesColor{
			{Name: "train", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "valid", Color: ui.ColorRGB(0.92, 0.62, 0.21)},
		})).
		Apply(charts.TopLegend(8))
	return showcasePlotChrome(chart, "date scale + area & line")
}
