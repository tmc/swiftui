//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func latencyEnvelopeCard() showcaseCard {
	return showcaseCard{
		latencyEnvelopeTitle,
		latencyEnvelopeSummary,
		latencyEnvelopeFeatures,
		latencyEnvelopeStockChart(), chartWidth, tallChart,
	}
}

func latencyEnvelopeStockChart() ui.View {
	data := latencyEnvelopeData()
	rows := make([]charts.ChartEnvelope, len(data))
	order := make([]string, len(data))
	for i, row := range data {
		rows[i] = charts.ChartEnvelope{Category: row.Service, Minimum: row.Min, Lower: row.Q1, Upper: row.Q3, Maximum: row.Max}
		order[i] = row.Service
	}
	reference := charts.ChartVerticalReference{
		Label: "SLO", X: 180, Color: ui.ColorRGB(0.86, 0.29, 0.28), LineWidth: 1.5, Dash: []float64{4, 4},
	}
	note := ui.Text("p95 slo").Font(ui.FontCaption2).MonospacedDigit()
	colors := []charts.ChartSeriesColor{
		{Name: "router", Color: ui.ColorRGB(0.13, 0.63, 0.57)},
		{Name: "decoder", Color: ui.ColorRGB(0.23, 0.46, 0.94)},
		{Name: "retrieval", Color: ui.ColorRGB(0.23, 0.71, 0.37)},
		{Name: "reranker", Color: ui.ColorRGB(0.92, 0.62, 0.21)},
	}
	chart := charts.CategoryEnvelopeChart(rows, reference, note).View().
		Apply(charts.XScale(&charts.NumericDomain{Lower: 0, Upper: 250}, charts.ScaleAutomatic)).
		Apply(charts.SeriesColors(colors)).
		Apply(charts.LegendHidden()).
		Apply(charts.EnvelopeAxes(order)).
		Apply(charts.XAxisLabel("latency envelope")).
		Apply(charts.YAxisLabel("service"))
	return showcasePlotChrome(chart, "box plot + reference line")
}
