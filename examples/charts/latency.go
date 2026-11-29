//go:build darwin && arm64

package main

import (
	"time"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func latencyPercentileCard() showcaseCard {
	return showcaseCard{
		latencyPercentileTitle, latencyPercentileSummary, latencyPercentileFeatures,
		latencyPercentileChart(latencyScrollStart), chartWidth, tallChart,
	}
}

func latencyPercentileChart(initialOffset time.Duration) ui.View {
	start, data := latencyPercentileData()
	return latencyPercentilePlot(start, data).Apply(charts.HorizontalDateScroll(start.Add(initialOffset), latencyVisible))
}

func latencyPercentilePlot(start time.Time, data []latencyPoint) ui.View {
	series := [...]string{"p50", "p95", "p99"}
	widths := [...]float64{2.1, 2.3, 2.5}
	shapes := [...]charts.ChartSymbol{charts.ChartSymbolCircle, charts.ChartSymbolDiamond, charts.ChartSymbolTriangle}
	sizes := [...]float64{52, 70, 92}
	marks := make([]charts.DateChartMark, 0, len(data)*len(series)+5)
	for _, row := range data {
		values := [...]float64{row.P50, row.P95, row.P99}
		for i, name := range series {
			mark := charts.DateChartMark{
				Kind: charts.DateLineMark, At: row.At, YLabel: "Latency", Value: values[i],
				Series: name, StrokeWidth: widths[i], Interpolation: charts.DateInterpolationMonotone,
			}
			if i == 1 {
				mark.Dash = []float64{7, 3}
			}
			marks = append(marks, mark)
		}
	}
	last := data[len(data)-1]
	values := [...]float64{last.P50, last.P95, last.P99}
	shadow := charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.18), Radius: 6, Y: 3}
	note := showcasePill("p99 cooled to 216 ms").Offset(-48, 0)
	for i, name := range series {
		mark := charts.DateChartMark{
			Kind: charts.DatePointMark, At: last.At, YLabel: "Latency", Value: values[i], Series: name,
			PointSymbol: &charts.ChartPointSymbol{Shape: shapes[i], Size: sizes[i]}, Shadow: &shadow, ZIndex: 5,
		}
		if i == 2 {
			mark.Annotation = &note
		}
		marks = append(marks, mark)
	}
	amber, red := ui.ColorRGB(0.92, 0.62, 0.21), ui.ColorRGB(0.86, 0.29, 0.28)
	marks = append(marks,
		charts.DateChartMark{Kind: charts.DateHorizontalRuleMark, YLabel: "SLO", Value: 180, Color: &amber, StrokeWidth: 1.5, Dash: []float64{4, 4}},
		charts.DateChartMark{Kind: charts.DateHorizontalRuleMark, YLabel: "Page", Value: 300, Color: &red, StrokeWidth: 1.5, Dash: []float64{2, 5}},
	)
	chart := charts.DateSeriesChart("Time", "Series", charts.TimeUnitMinute, marks).View().
		Apply(charts.XDateScale(charts.DateDomain{Lower: start, Upper: last.At.Add(8 * time.Minute)}, charts.ScaleAutomatic)).
		Apply(charts.YScale(&charts.NumericDomain{Lower: 20, Upper: 520}, charts.ScaleLog)).
		Apply(charts.SeriesColors([]charts.ChartSeriesColor{
			{Name: "p50", Color: ui.ColorRGB(0.13, 0.63, 0.57)},
			{Name: "p95", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "p99", Color: red},
		})).
		Apply(charts.TopLegend(8)).
		Apply(charts.XHourMinuteAxis(15)).
		Apply(charts.YNumberGridLabels([]float64{25, 50, 100, 200, 300})).
		Apply(charts.XAxisLabel("request time")).
		Apply(charts.YAxisLabel("latency ms", charts.AxisLabelSpacing(4)))
	return showcasePlotChromeLeading(chart, "log scale + scroll window")
}
