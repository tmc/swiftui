//go:build darwin && arm64

package charts3d

import (
	"time"

	"github.com/tmc/swiftui"
)

// Mark describes a native three-dimensional point, rectangle, or rule.
type Mark = swiftui.Chart3DMark

// Pose describes the viewpoint of a three-dimensional chart.
type Pose = swiftui.Chart3DPose

// ScaleType configures the native scale; its zero value is automatic.
type ScaleType = swiftui.Chart3DScaleType

// Surface adds a function surface to a mixed three-dimensional chart.
type Surface = swiftui.Chart3DSurface

// TimeUnit is the calendar unit used to bin a native temporal point.
type TimeUnit = swiftui.Chart3DTimeUnit

// Value is a labeled numeric coordinate or extent.
type Value = swiftui.Chart3DValue

// New creates a 3D chart containing mark.
func New(mark Mark) swiftui.View {
	return swiftui.Chart3D(mark)
}

// DateValue converts an instant to a millisecond-resolution Foundation Date value.
func DateValue(label string, instant time.Time, unit TimeUnit) Value {
	return swiftui.Chart3DDateValue(label, instant, unit)
}

// IntegerValue creates an integer coordinate value.
func IntegerValue(label string, value int) Value {
	return swiftui.Chart3DIntegerValue(label, value)
}

// MixedChart builds a 3D chart with the supplied marks in order and an optional surface.
func MixedChart(marks []Mark, surface *Surface) swiftui.View {
	return swiftui.MixedChart3D(marks, surface)
}

// NewPose constructs a viewpoint from azimuth and inclination in degrees.
func NewPose(azimuth, inclination float64) Pose {
	return swiftui.NewChart3DPose(azimuth, inclination)
}

// PointChart builds a 3D chart with a single point.
func PointChart(xLabel string, x float64, yLabel string, y float64, zLabel string, z float64) swiftui.View {
	return swiftui.PointChart3D(xLabel, x, yLabel, y, zLabel, z)
}

// PointMark creates a numeric point mark at the supplied coordinates.
func PointMark(x, y, z Value) Mark {
	return swiftui.PointMark3D(x, y, z)
}

// Range creates an extent from lower to upper.
func Range(label string, lower, upper float64) Value {
	return swiftui.Chart3DRange(label, lower, upper)
}

// RectangleMark creates a numeric rectangle mark with two extents and one fixed coordinate.
func RectangleMark(x, y, z Value) Mark {
	return swiftui.RectangleMark3D(x, y, z)
}

// RuleMark creates a numeric rule mark with one extent and two fixed coordinates.
func RuleMark(x, y, z Value) Mark {
	return swiftui.RuleMark3D(x, y, z)
}

// ScalePower constructs a power scale.
func ScalePower(exponent float64) ScaleType {
	return swiftui.Chart3DScalePower(exponent)
}

// ScaleSymmetricLog constructs a symmetric logarithmic scale.
func ScaleSymmetricLog(slopeAtZero float64) ScaleType {
	return swiftui.Chart3DScaleSymmetricLog(slopeAtZero)
}

// SurfaceChart builds a 3D surface plot.
func SurfaceChart(xLabel, yLabel, zLabel string, f func(x, z float64) float64) swiftui.View {
	return swiftui.SurfaceChart3D(xLabel, yLabel, zLabel, f)
}
