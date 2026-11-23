//go:build darwin && arm64

package pure

import swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"

// SwiftView returns a View built by build, for tests that need generated
// SwiftUI views the package does not wrap.
func SwiftView(build func(*Scope) (swiftui.View, error)) View {
	return View{build: build}
}
