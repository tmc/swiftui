//go:build darwin && arm64

// Package scenekit provides pure-Go SwiftUI [SceneView] bindings backed by
// Apple's SceneKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Pass an Objective-C SCNScene handle (objc.ID) to [NewSceneView] or
// [NewSceneViewWithOptions] with bitwise [SceneViewOption] flags:
//
//	opts := scenekit.SceneViewOptionAllowsCameraControl |
//		scenekit.SceneViewOptionAutoenablesDefaultLighting
//	view, err := scenekit.NewSceneViewWithOptions(sceneID, int32(opts))
//	if err != nil {
//		return err
//	}
package scenekit
