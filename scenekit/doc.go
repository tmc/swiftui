//go:build darwin && arm64

// Package scenekit provides pure-Go SwiftUI [SceneView] bindings backed by
// Apple's SceneKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Pass an Objective-C SCNScene handle (objc.ID) to [NewView] or
// [NewViewWithOptions] with bitwise [SceneViewOption] flags:
//
//	opts := scenekit.SceneViewOptionAllowsCameraControl |
//		scenekit.SceneViewOptionAutoenablesDefaultLighting
//	view, err := scenekit.NewViewWithOptions(sceneID, opts)
//	if err != nil {
//		return err
//	}
package scenekit
