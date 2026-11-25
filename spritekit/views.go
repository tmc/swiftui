//go:build darwin && arm64

package spritekit

import (
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

// SpriteView presents a SpriteKit scene in SwiftUI.
type SpriteView = swiftui.SpriteView

// NewView creates a SpriteView for an SKScene handle.
func NewView(scene objc.ID) (*SpriteView, error) {
	return swiftui.NewSpriteView(scene)
}

// NewViewWithTransition creates a SpriteView with a scene transition.
func NewViewWithTransition(scene, transition objc.ID) (*SpriteView, error) {
	return swiftui.NewSpriteViewWithTransition(scene, transition)
}

// NewViewWithOptions creates a SpriteView with paused state and preferred frame rate.
func NewViewWithOptions(scene objc.ID, paused bool, framesPerSecond int32) (*SpriteView, error) {
	return swiftui.NewSpriteViewWithOptions(scene, paused, framesPerSecond)
}
