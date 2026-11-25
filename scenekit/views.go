//go:build darwin && arm64

package scenekit

import (
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

// SceneView presents a SceneKit scene in SwiftUI.
type SceneView = swiftui.SceneView

// NewView creates a SceneView for an SCNScene handle.
func NewView(scene objc.ID) (*SceneView, error) {
	return swiftui.NewSceneView(scene)
}

// NewViewWithOptions creates a SceneView with rendering options.
func NewViewWithOptions(scene objc.ID, options SceneViewOption) (*SceneView, error) {
	return swiftui.NewSceneViewWithOptions(scene, int32(options))
}
