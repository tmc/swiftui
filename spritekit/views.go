//go:build darwin && arm64

package spritekit

import (
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

// SpriteView is a pure-Go SwiftUI SpriteView backed by stock SpriteKit.
type SpriteView = swiftui.SpriteView

// NewSpriteView creates a SpriteView for an SKScene object.
func NewSpriteView(scene objc.ID) (*SpriteView, error) {
	return swiftui.NewSpriteView(scene)
}

// NewSpriteViewWithTransition creates a SpriteView with a scene transition.
func NewSpriteViewWithTransition(scene, transition objc.ID) (*SpriteView, error) {
	return swiftui.NewSpriteViewWithTransition(scene, transition)
}

// NewSpriteViewWithOptions creates a SpriteView with paused state and FPS.
func NewSpriteViewWithOptions(scene objc.ID, isPaused bool, preferredFramesPerSecond int32) (*SpriteView, error) {
	return swiftui.NewSpriteViewWithOptions(scene, isPaused, preferredFramesPerSecond)
}
