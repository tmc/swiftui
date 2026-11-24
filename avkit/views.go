//go:build darwin && arm64

package avkit

import (
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
)

// VideoPlayer is a pure-Go SwiftUI VideoPlayer backed by stock AVKit.
type VideoPlayer = swiftui.VideoPlayer

// NewVideoPlayer creates a VideoPlayer view for an AVPlayer object.
func NewVideoPlayer(player objc.ID) (*VideoPlayer, error) {
	return swiftui.NewVideoPlayer(player)
}

// NewVideoPlayerWithOverlay creates a VideoPlayer with a SwiftUI overlay view.
func NewVideoPlayerWithOverlay(player objc.ID, overlay swiftui.Viewable) (*VideoPlayer, error) {
	return swiftui.NewVideoPlayerWithOverlay(player, overlay)
}
