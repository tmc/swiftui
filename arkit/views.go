package arkit

import "github.com/tmc/swiftui"

// Err reports the error encountered while loading the SwiftUI backend used
// by NewARView.
func Err() error { return swiftui.Err() }

// Available reports whether the SwiftUI backend is ready to create the
// macOS placeholder.
func Available() bool { return swiftui.Available() }

// NewARView returns the empty SwiftUI placeholder for ARKit on macOS.
func NewARView() swiftui.View { return swiftui.EmptyView() }
