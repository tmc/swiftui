//go:build darwin && arm64

package charts

import "github.com/tmc/swiftui"

// Re-export the pure-Go SwiftCharts builders and types from root swiftui.
type (
	AxisLabelOption                   = swiftui.AxisLabelOption
	CategoryBar                       = swiftui.CategoryBar
	CategoryBarLineRow                = swiftui.CategoryBarLineRow
	CategoryBarLineStyle              = swiftui.CategoryBarLineStyle
	CategoryGroupBar[Y int | float64] = swiftui.CategoryGroupBar[Y]
	CategoryIntervalSeries            = swiftui.CategoryIntervalSeries
	CategoryRange                     = swiftui.CategoryRange
	CategoryRule                      = swiftui.CategoryRule
	CategoryRuleStyle                 = swiftui.CategoryRuleStyle
	CategoryScatterPoint              = swiftui.CategoryScatterPoint
	CategoryUncertainty               = swiftui.CategoryUncertainty
	CategoryWhisker                   = swiftui.CategoryWhisker
	ChartEnvelope                     = swiftui.ChartEnvelope
	ChartGate                         = swiftui.ChartGate
	ChartIntervalAnnotation           = swiftui.ChartIntervalAnnotation
	ChartIntervalOptions              = swiftui.ChartIntervalOptions
	ChartMatrixCell                   = swiftui.ChartMatrixCell
	ChartMatrixHighlight              = swiftui.ChartMatrixHighlight
	ChartPoint                        = swiftui.ChartPoint
	ChartSector                       = swiftui.ChartSector
	ChartSeriesColor                  = swiftui.ChartSeriesColor
	ChartSeriesStyle                  = swiftui.ChartSeriesStyle
	ChartVerticalReference            = swiftui.ChartVerticalReference
	DateChartMark                     = swiftui.DateChartMark
	LinePointStyle                    = swiftui.LinePointStyle
	SectorChartOptions                = swiftui.SectorChartOptions
	StyledCategoryBar                 = swiftui.StyledCategoryBar
)

var (
	AxisLabelAlignment                          = swiftui.AxisLabelAlignment
	AxisLabelPosition                           = swiftui.AxisLabelPosition
	AxisLabelSpacing                            = swiftui.AxisLabelSpacing
	CategoryBarChart                            = swiftui.CategoryBarChart
	CategoryBarLineChart                        = swiftui.CategoryBarLineChart
	CategoryDistributionChart                   = swiftui.CategoryDistributionChart
	CategoryEnvelopeChart                       = swiftui.CategoryEnvelopeChart
	CategoryIntervalChart                       = swiftui.CategoryIntervalChart
	CategoryRangeChart                          = swiftui.CategoryRangeChart
	CategoryScatterChart                        = swiftui.CategoryScatterChart
	CategoryUncertaintyChart                    = swiftui.CategoryUncertaintyChart
	ChartNumericMatrix                          = swiftui.ChartNumericMatrix
	DateSeriesChart                             = swiftui.DateSeriesChart
	GroupedCategoryIntervalChart                = swiftui.GroupedCategoryIntervalChart
	GroupedCategoryIntervalChartWithAnnotations = swiftui.GroupedCategoryIntervalChartWithAnnotations
	GroupedCategoryIntervalChartWithColors      = swiftui.GroupedCategoryIntervalChartWithColors
	GroupedCategoryIntervalChartWithOptions     = swiftui.GroupedCategoryIntervalChartWithOptions
	GroupedCategoryIntervalChartWithStyle       = swiftui.GroupedCategoryIntervalChartWithStyle
	LinePointChart                              = swiftui.LinePointChart
	PointChart                                  = swiftui.PointChart
	SectorChart                                 = swiftui.SectorChart
	StyledCategoryBarChart                      = swiftui.StyledCategoryBarChart
	StyledLinePointChart                        = swiftui.StyledLinePointChart
)

// GroupedCategoryBarChart builds a grouped bar chart with integer or floating-point values.
func GroupedCategoryBarChart[Y int | float64](xLabel, yLabel, seriesLabel string, rows []CategoryGroupBar[Y], radius float64) swiftui.View {
	return swiftui.GroupedCategoryBarChart(xLabel, yLabel, seriesLabel, rows, radius)
}
