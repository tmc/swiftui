//go:build darwin && arm64

package scenekit

import (
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

// SceneView is a pure-Go SwiftUI SceneView backed by stock SceneKit.
type SceneView = swiftui.SceneView

// NewSceneView creates a SceneView for an SCNScene object.
func NewSceneView(scene objc.ID) (*SceneView, error) {
	return swiftui.NewSceneView(scene)
}

// NewSceneViewWithOptions creates a SceneView with rendering options.
func NewSceneViewWithOptions(scene objc.ID, options int32) (*SceneView, error) {
	return swiftui.NewSceneViewWithOptions(scene, options)
}
