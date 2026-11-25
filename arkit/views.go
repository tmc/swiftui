//go:build darwin && arm64

package arkit

import "github.com/tmc/swiftui"

// Err reports any backend initialization error.
func Err() error { return nil }

// Available reports whether the pure-Go SwiftUI ARKit placeholder is available.
func Available() bool { return true }

// NewARView returns the empty SwiftUI placeholder for ARKit on macOS.
func NewARView() swiftui.View { return swiftui.ARView() }
