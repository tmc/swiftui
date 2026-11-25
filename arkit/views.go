//go:build darwin && arm64

package arkit

import "github.com/tmc/swiftui"

// View returns the empty SwiftUI placeholder for ARKit on macOS.
func View() swiftui.View { return swiftui.ARView() }
