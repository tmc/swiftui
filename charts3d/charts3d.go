//go:build darwin && arm64

package charts3d

import "github.com/tmc/swiftui"

// Re-export the pure-Go SwiftCharts 3D builders and types from root swiftui.
type (
	Mark      = swiftui.Chart3DMark
	Pose      = swiftui.Chart3DPose
	ScaleType = swiftui.Chart3DScaleType
	Surface   = swiftui.Chart3DSurface
	TimeUnit  = swiftui.Chart3DTimeUnit
	Value     = swiftui.Chart3DValue
)

var (
	Chart3D           = swiftui.Chart3D
	DateValue         = swiftui.Chart3DDateValue
	IntegerValue      = swiftui.Chart3DIntegerValue
	MixedChart3D      = swiftui.MixedChart3D
	NewPose           = swiftui.NewChart3DPose
	PointChart3D      = swiftui.PointChart3D
	PointMark         = swiftui.PointMark3D
	Range             = swiftui.Chart3DRange
	RectangleMark     = swiftui.RectangleMark3D
	RuleMark          = swiftui.RuleMark3D
	ScalePower        = swiftui.Chart3DScalePower
	ScaleSymmetricLog = swiftui.Chart3DScaleSymmetricLog
	SurfaceChart3D    = swiftui.SurfaceChart3D
)
