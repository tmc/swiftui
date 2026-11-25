//go:build darwin && arm64

// Package quicklook provides pure-Go SwiftUI bindings for Apple's QuickLook
// framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Use [QuickLookPreview] to attach a SwiftUI quickLookPreview modifier bound
// to a file path or URL string:
//
//	selected := swiftui.NewState("")
//	view := quicklook.QuickLookPreview(content, selected.Binding())
package quicklook
