//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// SwiftView returns a View built by build, for tests that need generated
// SwiftUI views the package does not wrap.
func SwiftView(build func(*Scope) (swiftuibind.View, error)) View {
	return View{build: build}
}

// Test-only exports for package swiftui_test.
var (
	ToggleStyleSymbol = toggleStyleSymbol
	NewScope          = newScope
	NewHostWithLib    = newHostWithLib
	NewGoViewWithLib  = newGoViewWithLib
)

func MaterializeView(v Viewable, s *Scope) (swiftuibind.View, error) {
	return v.view().materialize(s)
}

func HostController(h *Host) *swiftuibind.NSHostingController[*swiftuibind.AnyView] {
	return h.controller()
}

func BodyContextEnvironment(c *BodyContext) (*swiftuibind.EnvironmentValues, error) {
	return c.environment()
}

func ScopeLibrary(s *Scope) *swiftuibind.Library {
	return s.library()
}

func BindingSwiftBinding[T any](b Binding[T], s *Scope) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	return b.swiftBinding(s)
}

func BindingSwiftConstant[T any](b Binding[T], s *Scope) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	return b.swiftConstant(s)
}
