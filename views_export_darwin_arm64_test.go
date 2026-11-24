//go:build darwin && arm64

package swiftui

import swiftui "github.com/tmc/swiftui/internal/swiftuibind"

// SwiftView returns a View built by build, for tests that need generated
// SwiftUI views the package does not wrap.
func SwiftView(build func(*Scope) (swiftui.View, error)) View {
	return View{build: build}
}
