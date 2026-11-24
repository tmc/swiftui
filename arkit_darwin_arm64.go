//go:build darwin && arm64

package swiftui

// ARView returns the empty SwiftUI placeholder for ARKit on macOS.
func ARView() View { return Empty() }
