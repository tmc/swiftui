//go:build darwin && arm64

// Package arkit provides the macOS SwiftUI placeholder for ARKit.
//
// macOS does not ship an ARKit SwiftUI view; [View] returns an empty
// [swiftui.View] placeholder so cross-platform code can compile and run
// without CGO.
package arkit
