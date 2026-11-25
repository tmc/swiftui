//go:build darwin && arm64

// Package translation provides pure-Go SwiftUI bindings for Apple's
// Translation framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Use [TranslationPresentation] to attach a SwiftUI translationPresentation
// modifier to a view:
//
//	view := translation.TranslationPresentation(
//		swiftui.Text("Hello, world"),
//		"Hello, world",
//	)
package translation
