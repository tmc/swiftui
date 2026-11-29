// Package preview compiles unmodified Swift source files and discovers their
// SwiftUI #Preview blocks at runtime without Xcode or cgo.
//
// Each discovered [Entry] exposes [Entry.View], returning a live, interactive
// [swiftui.View] that can be mounted in a macOS window, styled with modifiers
// such as ColorScheme, or rendered headlessly with [swiftui.RenderPNG].
//
// Native compilation and preview discovery require macOS on arm64
// (darwin/arm64) with Swift installed.
package preview
