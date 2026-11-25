//go:build darwin && arm64

// Package charts provides pure-Go SwiftUI chart builders backed by Apple's
// Swift Charts framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// This package re-exports the 2D chart types and builders from
// [github.com/tmc/swiftui], including bar ([CategoryBarChart],
// [GroupedCategoryBarChart], [StyledCategoryBarChart]), bar-line
// ([CategoryBarLineChart]), line and point ([LinePointChart],
// [StyledLinePointChart], [PointChart]), time-series ([DateSeriesChart]),
// interval/range/distribution ([CategoryIntervalChart], [CategoryRangeChart],
// [CategoryDistributionChart], [CategoryEnvelopeChart],
// [CategoryUncertaintyChart], [CategoryScatterChart]), numeric matrix
// ([ChartNumericMatrix]), and sector ([SectorChart]) charts.
//
// Every builder returns a [swiftui.View]:
//
//	view := charts.CategoryBarChart("Service", "Requests", []charts.CategoryBar{
//		{Category: "API", Value: 420},
//		{Category: "Worker", Value: 185},
//	})
package charts
