//go:build darwin && arm64

// Package charts3d provides pure-Go 3D chart builders and modifiers backed by
// Apple's Swift Charts framework on macOS 26 and later (darwin/arm64, CGO_ENABLED=0).
//
// It covers single-mark charts ([New]), point, rule, and rectangle marks
// ([PointMark], [RuleMark], [RectangleMark]), point charts ([PointChart]),
// surface plots ([SurfaceChart]), mixed charts ([MixedChart]), axis scales and
// labels ([XScale], [YScale], [ZScale], [XAxisLabel], [YAxisLabel], [ZAxisLabel]),
// camera projections ([WithCameraProjection]), and camera poses ([WithPose], [NewPose]).
//
// Shared scale, domain, time-unit, and axis-label types are aliased from
// [github.com/tmc/swiftui/charts].
//
//	view := charts3d.New(
//		charts3d.PointMark(
//			charts3d.Value{Label: "Step", Value: 1},
//			charts3d.Value{Label: "Loss", Value: 0.42},
//			charts3d.Value{Label: "Depth", Value: 3},
//		),
//	).View().Apply(charts3d.WithPose(charts3d.NewPose(35, -22)))
package charts3d
