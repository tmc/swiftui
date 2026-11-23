//go:build darwin && arm64 && !legacy

package main

import (
	"time"

	ui "github.com/tmc/swiftui/pure"
)

func latencyPercentileStockCard() showcaseCard {
	return showcaseCard{
		latencyPercentileTitle, latencyPercentileSummary, latencyPercentileFeatures,
		latencyPercentileStockChart(latencyScrollStart), chartWidth, tallChart,
	}
}

func latencyPercentileStockChart(initialOffset time.Duration) ui.View {
	start, data := latencyPercentileData()
	return latencyPercentileStockPlot(start, data).ChartHorizontalDateScroll(start.Add(initialOffset), latencyVisible)
}

func latencyPercentileStockPlot(start time.Time, data []latencyPoint) ui.View {
	series := [...]string{"p50", "p95", "p99"}
	widths := [...]float64{2.1, 2.3, 2.5}
	shapes := [...]ui.ChartSymbol{ui.ChartSymbolCircle, ui.ChartSymbolDiamond, ui.ChartSymbolTriangle}
	sizes := [...]float64{52, 70, 92}
	marks := make([]ui.DateChartMark, 0, len(data)*len(series)+5)
	for _, row := range data {
		values := [...]float64{row.P50, row.P95, row.P99}
		for i, name := range series {
			mark := ui.DateChartMark{
				Kind: ui.DateLineMark, At: row.At, YLabel: "Latency", Value: values[i],
				Series: name, StrokeWidth: widths[i], Interpolation: ui.DateInterpolationMonotone,
			}
			if i == 1 {
				mark.Dash = []float64{7, 3}
			}
			marks = append(marks, mark)
		}
	}
	last := data[len(data)-1]
	values := [...]float64{last.P50, last.P95, last.P99}
	shadow := ui.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.18), Radius: 6, Y: 3}
	note := ui.Text("p99 cooled to 216 ms").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
	for i, name := range series {
		mark := ui.DateChartMark{
			Kind: ui.DatePointMark, At: last.At, YLabel: "Latency", Value: values[i], Series: name,
			PointSymbol: &ui.ChartPointSymbol{Shape: shapes[i], Size: sizes[i]}, Shadow: &shadow, ZIndex: 5,
		}
		if i == 2 {
			mark.Annotation = &note
		}
		marks = append(marks, mark)
	}
	amber, red := ui.ColorRGB(0.92, 0.62, 0.21), ui.ColorRGB(0.86, 0.29, 0.28)
	marks = append(marks,
		ui.DateChartMark{Kind: ui.DateHorizontalRuleMark, YLabel: "SLO", Value: 180, Color: &amber, StrokeWidth: 1.5, Dash: []float64{4, 4}},
		ui.DateChartMark{Kind: ui.DateHorizontalRuleMark, YLabel: "Page", Value: 300, Color: &red, StrokeWidth: 1.5, Dash: []float64{2, 5}},
	)
	chart := ui.DateSeriesChart("Time", "Series", ui.Chart3DTimeUnitMinute, marks).
		ChartXDateScale(ui.Chart3DDateDomain{Lower: start, Upper: last.At}, ui.Chart3DScaleAutomatic).
		ChartYScale(&ui.Chart3DNumericDomain{Lower: 20, Upper: 360}, ui.Chart3DScaleLog).
		ChartSeriesColors([]ui.ChartSeriesColor{
			{Name: "p50", Color: ui.ColorRGB(0.13, 0.63, 0.57)},
			{Name: "p95", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
			{Name: "p99", Color: red},
		}).
		ChartTopLegend(8).
		ChartXHourMinuteAxis(15).
		ChartYNumberGridLabels([]float64{25, 50, 100, 200, 300}).
		ChartXAxisLabel("request time").
		ChartYAxisLabel("latency ms")
	return showcasePlotChrome(chart, "log scale + scroll window")
}
