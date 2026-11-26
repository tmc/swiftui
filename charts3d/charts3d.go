//go:build darwin && arm64

package charts3d

import (
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

// Shared chart domain, scale, time-unit, and axis-label types aliased from package charts.
type (
	AnnotationPosition = charts.AnnotationPosition
	AxisLabelOption    = charts.AxisLabelOption
	DateDomain         = charts.DateDomain
	IntegerDomain      = charts.IntegerDomain
	NumericDomain      = charts.NumericDomain
	ScaleKind          = charts.ScaleKind
	ScaleType          = charts.ScaleType
	TimeUnit           = charts.TimeUnit
)

const (
	AnnotationTop            = charts.AnnotationTop
	AnnotationBottom         = charts.AnnotationBottom
	AnnotationLeading        = charts.AnnotationLeading
	AnnotationTrailing       = charts.AnnotationTrailing
	AnnotationOverlay        = charts.AnnotationOverlay
	AnnotationTopLeading     = charts.AnnotationTopLeading
	AnnotationTopTrailing    = charts.AnnotationTopTrailing
	AnnotationBottomLeading  = charts.AnnotationBottomLeading
	AnnotationBottomTrailing = charts.AnnotationBottomTrailing
	AnnotationAutomatic      = charts.AnnotationAutomatic
)

const (
	TimeUnitDay    = charts.TimeUnitDay
	TimeUnitWeek   = charts.TimeUnitWeek
	TimeUnitMonth  = charts.TimeUnitMonth
	TimeUnitYear   = charts.TimeUnitYear
	TimeUnitHour   = charts.TimeUnitHour
	TimeUnitMinute = charts.TimeUnitMinute
)

var (
	ScaleAutomatic  = charts.ScaleAutomatic
	ScaleLinear     = charts.ScaleLinear
	ScaleLog        = charts.ScaleLog
	ScaleSquareRoot = charts.ScaleSquareRoot
	ScaleDate       = charts.ScaleDate
)

// ScalePower constructs a power scale.
func ScalePower(exponent float64) ScaleType {
	return charts.ScalePower(exponent)
}

// ScaleSymmetricLog constructs a symmetric logarithmic scale.
func ScaleSymmetricLog(slopeAtZero float64) ScaleType {
	return charts.ScaleSymmetricLog(slopeAtZero)
}

// AxisLabelPosition sets the position of a chart axis label.
func AxisLabelPosition(position AnnotationPosition) AxisLabelOption {
	return charts.AxisLabelPosition(position)
}

// AxisLabelAlignment sets the alignment of a chart axis label.
func AxisLabelAlignment(alignment swiftui.Alignment) AxisLabelOption {
	return charts.AxisLabelAlignment(alignment)
}

// AxisLabelSpacing sets the spacing of a chart axis label in points.
func AxisLabelSpacing(spacing float64) AxisLabelOption {
	return charts.AxisLabelSpacing(spacing)
}
