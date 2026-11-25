//go:build darwin && arm64

// Package charts3d provides pure-Go 3D chart builders backed by Apple's
// Swift Charts framework on macOS 26 and later (darwin/arm64, CGO_ENABLED=0).
//
// This package provides the 3D chart types and builders separately from
// [github.com/tmc/swiftui/charts]. It covers single-mark charts ([New]),
// point, rule, and rectangle marks ([PointMark], [RuleMark], [RectangleMark]),
// point charts ([PointChart]), surface plots ([SurfaceChart]), mixed charts
// ([MixedChart]), scale types ([ScalePower], [ScaleSymmetricLog]), and
// camera poses ([NewPose]).
//
//	view := charts3d.New(
//		charts3d.PointMark(
//			charts3d.Value{Label: "Step", Value: 1},
//			charts3d.Value{Label: "Loss", Value: 0.42},
//			charts3d.Value{Label: "Depth", Value: 3},
//		),
//	)
package charts3d
