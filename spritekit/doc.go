//go:build darwin && arm64

// Package spritekit provides pure-Go SwiftUI [SpriteView] bindings backed by
// Apple's SpriteKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Pass an Objective-C SKScene handle (objc.ID) to [NewSpriteView],
// [NewSpriteViewWithTransition], or [NewSpriteViewWithOptions]:
//
//	view, err := spritekit.NewSpriteView(sceneID)
//	if err != nil {
//		return err
//	}
package spritekit
