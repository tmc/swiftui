//go:build darwin && arm64

package charts

import "github.com/tmc/swiftui"

// AxisLabelOption configures the position, alignment, or spacing of a chart axis label.
type AxisLabelOption = swiftui.AxisLabelOption

// CategoryBar is a named category and its integer value in a bar chart.
type CategoryBar = swiftui.CategoryBar

// CategoryBarLineRow pairs a bar and a line value at one category.
type CategoryBarLineRow = swiftui.CategoryBarLineRow

// CategoryBarLineStyle styles bars, a cardinal line, and its circular points.
type CategoryBarLineStyle = swiftui.CategoryBarLineStyle

// CategoryGroupBar describes an unstacked vertical bar in a named series.
type CategoryGroupBar[Y int | float64] = swiftui.CategoryGroupBar[Y]

// CategoryIntervalSeries holds one group of horizontal ranges and whiskers.
type CategoryIntervalSeries = swiftui.CategoryIntervalSeries

// CategoryRange is a horizontal interval at one category.
type CategoryRange = swiftui.CategoryRange

// CategoryRule is a full-height reference line at one labeled category.
type CategoryRule = swiftui.CategoryRule

// CategoryRuleStyle describes a vertical rule and optional annotation.
type CategoryRuleStyle = swiftui.CategoryRuleStyle

// CategoryScatterPoint places a circular point in a named category and series.
type CategoryScatterPoint = swiftui.CategoryScatterPoint

// CategoryUncertainty describes an interval and mean for a named series.
type CategoryUncertainty = swiftui.CategoryUncertainty

// CategoryWhisker is a horizontal interval with a point at the same category.
type CategoryWhisker = swiftui.CategoryWhisker

// ChartEnvelope describes a numeric whisker and interquartile box for a category.
type ChartEnvelope = swiftui.ChartEnvelope

// ChartGate describes a horizontal reference line and its optional annotation.
type ChartGate = swiftui.ChartGate

// ChartIntervalAnnotation adds a centered caption with monospaced digits to an interval mark.
type ChartIntervalAnnotation = swiftui.ChartIntervalAnnotation

// ChartIntervalOptions configures annotations, accessibility, and styling for grouped interval charts.
type ChartIntervalOptions = swiftui.ChartIntervalOptions

// ChartMatrixCell sets the center and color of one numeric rectangle.
type ChartMatrixCell = swiftui.ChartMatrixCell

// ChartMatrixHighlight places a plus symbol and optional annotation on a matrix chart.
type ChartMatrixHighlight = swiftui.ChartMatrixHighlight

// ChartPoint is an integer-domain data point in a line chart.
type ChartPoint = swiftui.ChartPoint

// ChartSector is a labeled angular value with an optional overlay annotation.
type ChartSector = swiftui.ChartSector

// ChartSeriesColor maps a series name to a SwiftUI color.
type ChartSeriesColor = swiftui.ChartSeriesColor

// ChartSeriesStyle supplies ordered color and point symbol scales.
type ChartSeriesStyle = swiftui.ChartSeriesStyle

// ChartVerticalReference describes a native full-height reference rule.
type ChartVerticalReference = swiftui.ChartVerticalReference

// DateChartMark describes a single mark in a date-domain chart.
type DateChartMark = swiftui.DateChartMark

// LinePointStyle styles a cardinal line and the points along it.
type LinePointStyle = swiftui.LinePointStyle

// SectorChartOptions configures the geometry and shadow of a sector chart.
type SectorChartOptions = swiftui.SectorChartOptions

// StyledCategoryBar is an integer bar styled by its category.
type StyledCategoryBar = swiftui.StyledCategoryBar

// AxisLabelAlignment sets the alignment of a chart axis label.
func AxisLabelAlignment(alignment swiftui.Alignment) AxisLabelOption {
	return swiftui.AxisLabelAlignment(alignment)
}

// AxisLabelPosition sets the position of a chart axis label.
func AxisLabelPosition(position swiftui.AnnotationPosition) AxisLabelOption {
	return swiftui.AxisLabelPosition(position)
}

// AxisLabelSpacing sets the spacing of a chart axis label in points.
func AxisLabelSpacing(spacing float64) AxisLabelOption {
	return swiftui.AxisLabelSpacing(spacing)
}

// CategoryBarChart returns Swift Charts bars with optional reference rules.
func CategoryBarChart(xLabel, yLabel string, bars []CategoryBar, rules ...CategoryRule) swiftui.View {
	return swiftui.CategoryBarChart(xLabel, yLabel, bars, rules...)
}

// CategoryBarLineChart overlays rounded bars and a cardinal line with circular points.
func CategoryBarLineChart(xLabel, yLabel string, rows []CategoryBarLineRow, style CategoryBarLineStyle, gate *ChartGate) swiftui.View {
	return swiftui.CategoryBarLineChart(xLabel, yLabel, rows, style, gate)
}

// CategoryDistributionChart draws uniformly styled integer bars and vertical category rules.
func CategoryDistributionChart(xLabel, yLabel string, bars []CategoryBar, color swiftui.Color, radius float64, rules []CategoryRuleStyle) swiftui.View {
	return swiftui.CategoryDistributionChart(xLabel, yLabel, bars, color, radius, rules)
}

// CategoryEnvelopeChart draws interquartile boxes and whiskers with an optional reference rule.
func CategoryEnvelopeChart(rows []ChartEnvelope, reference ChartVerticalReference, annotation swiftui.View) swiftui.View {
	return swiftui.CategoryEnvelopeChart(rows, reference, annotation)
}

// CategoryIntervalChart returns horizontal range bars followed by capped whiskers and points.
func CategoryIntervalChart(xLabel, yLabel string, ranges []CategoryRange, whiskers []CategoryWhisker) swiftui.View {
	return swiftui.CategoryIntervalChart(xLabel, yLabel, ranges, whiskers)
}

// CategoryRangeChart returns rectangle marks with numeric X endpoints and named Y categories.
func CategoryRangeChart(xLabel, yLabel string, ranges []CategoryRange) swiftui.View {
	return swiftui.CategoryRangeChart(xLabel, yLabel, ranges)
}

// CategoryScatterChart draws circular points and an optional horizontal rule in source order.
func CategoryScatterChart(xLabel, yLabel, seriesLabel string, points []CategoryScatterPoint, size, yOffset float64, rule *ChartGate) swiftui.View {
	return swiftui.CategoryScatterChart(xLabel, yLabel, seriesLabel, points, size, yOffset, rule)
}

// CategoryUncertaintyChart draws capped rules and grouped mean points.
func CategoryUncertaintyChart(xLabel, yLabel, seriesLabel string, rows []CategoryUncertainty, capWidth, pointSize float64, marker swiftui.View) swiftui.View {
	return swiftui.CategoryUncertaintyChart(xLabel, yLabel, seriesLabel, rows, capWidth, pointSize, marker)
}

// ChartNumericMatrix draws centered rectangles and a highlighted point.
func ChartNumericMatrix(xLabel, yLabel string, cells []ChartMatrixCell, halfSize, opacity, cornerRadius float64, highlight ChartMatrixHighlight) swiftui.View {
	return swiftui.ChartNumericMatrix(xLabel, yLabel, cells, halfSize, opacity, cornerRadius, highlight)
}

// DateSeriesChart builds mixed date and numeric marks in order.
func DateSeriesChart(xLabel, seriesLabel string, unit swiftui.Chart3DTimeUnit, input []DateChartMark) swiftui.View {
	return swiftui.DateSeriesChart(xLabel, seriesLabel, unit, input)
}

// GroupedCategoryBarChart builds a grouped bar chart with integer or floating-point values.
func GroupedCategoryBarChart[Y int | float64](xLabel, yLabel, seriesLabel string, rows []CategoryGroupBar[Y], radius float64) swiftui.View {
	return swiftui.GroupedCategoryBarChart(xLabel, yLabel, seriesLabel, rows, radius)
}

// GroupedCategoryIntervalChart positions interval marks by series name.
func GroupedCategoryIntervalChart(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries) swiftui.View {
	return swiftui.GroupedCategoryIntervalChart(xLabel, yLabel, seriesLabel, series)
}

// GroupedCategoryIntervalChartWithAnnotations adds text annotations to grouped interval marks.
func GroupedCategoryIntervalChartWithAnnotations(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle, annotations []ChartIntervalAnnotation) swiftui.View {
	return swiftui.GroupedCategoryIntervalChartWithAnnotations(xLabel, yLabel, seriesLabel, series, style, annotations)
}

// GroupedCategoryIntervalChartWithColors groups and colors interval marks by series name.
func GroupedCategoryIntervalChartWithColors(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, colors []ChartSeriesColor) swiftui.View {
	return swiftui.GroupedCategoryIntervalChartWithColors(xLabel, yLabel, seriesLabel, series, colors)
}

// GroupedCategoryIntervalChartWithOptions styles grouped intervals with annotations and a reference rule.
func GroupedCategoryIntervalChartWithOptions(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle, opts ChartIntervalOptions) swiftui.View {
	return swiftui.GroupedCategoryIntervalChartWithOptions(xLabel, yLabel, seriesLabel, series, style, opts)
}

// GroupedCategoryIntervalChartWithStyle applies custom color and symbol scales to grouped intervals.
func GroupedCategoryIntervalChartWithStyle(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle) swiftui.View {
	return swiftui.GroupedCategoryIntervalChartWithStyle(xLabel, yLabel, seriesLabel, series, style)
}

// LinePointChart returns a Swift Charts line with a point mark at each coordinate.
func LinePointChart(xLabel, yLabel string, points []ChartPoint) swiftui.View {
	return swiftui.LinePointChart(xLabel, yLabel, points)
}

// PointChart returns a Swift Charts chart containing one point.
func PointChart(xLabel string, x float64, yLabel string, y float64) swiftui.View {
	return swiftui.PointChart(xLabel, x, yLabel, y)
}

// SectorChart renders labeled angular values with a matching color scale.
func SectorChart(valueLabel, seriesLabel string, sectors []ChartSector, options SectorChartOptions) swiftui.View {
	return swiftui.SectorChart(valueLabel, seriesLabel, sectors, options)
}

// StyledCategoryBarChart draws category-styled integer bars in input order.
func StyledCategoryBarChart(xLabel, yLabel string, bars []StyledCategoryBar, cornerRadius float64) swiftui.View {
	return swiftui.StyledCategoryBarChart(xLabel, yLabel, bars, cornerRadius)
}

// StyledLinePointChart draws a cardinal line, point symbols, and an optional horizontal rule.
func StyledLinePointChart(xLabel, yLabel string, points []ChartPoint, style LinePointStyle, gate *ChartGate) swiftui.View {
	return swiftui.StyledLinePointChart(xLabel, yLabel, points, style, gate)
}
