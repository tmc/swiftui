//go:build darwin && arm64

// Package arkit provides the macOS SwiftUI placeholder for ARKit.
//
// macOS does not ship an ARKit SwiftUI view; [NewARView] returns an empty
// [swiftui.View] placeholder so cross-platform code can compile and run
// without CGO. [Available] always reports true and [Err] returns nil.
package arkit
