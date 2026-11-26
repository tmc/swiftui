//go:build darwin && arm64

// Package charts provides pure-Go 2D SwiftUI chart builders and modifiers
// backed by Apple's Swift Charts framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// It includes bar ([CategoryBarChart], [GroupedCategoryBarChart],
// [StyledCategoryBarChart]), bar-line ([CategoryBarLineChart]), line and point
// ([LinePointChart], [StyledLinePointChart], [PointChart]), time-series
// ([DateSeriesChart]), interval/range/distribution ([CategoryIntervalChart],
// [CategoryRangeChart], [CategoryDistributionChart], [CategoryEnvelopeChart],
// [CategoryUncertaintyChart], [CategoryScatterChart]), numeric matrix
// ([ChartNumericMatrix]), and sector ([SectorChart]) charts, along with
// [swiftui.Modifier] helpers for scales, axes, legends, plot styles, and
// selection.
//
// Every builder returns a [ChartView]. Use [ChartView.View] to compose it
// with other SwiftUI views and apply modifiers.
//
//	view := charts.CategoryBarChart("Service", "Requests", []charts.CategoryBar{
//		{Category: "API", Value: 420},
//		{Category: "Worker", Value: 185},
//	}).View().Apply(
//		charts.LegendHidden(),
//		charts.YScale(&charts.NumericDomain{Lower: 0, Upper: 500}, charts.ScaleAutomatic),
//	)
package charts
