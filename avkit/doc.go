//go:build darwin && arm64

// Package avkit provides pure-Go SwiftUI [VideoPlayer] bindings backed by
// Apple's AVKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Pass an Objective-C AVPlayer handle (objc.ID) to [NewVideoPlayer] or
// [NewVideoPlayerWithOverlay] to embed native video playback in a SwiftUI
// view hierarchy:
//
//	playerView, err := avkit.NewVideoPlayer(avPlayerID)
//	if err != nil {
//		return err
//	}
package avkit
