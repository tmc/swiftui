//go:build darwin && arm64

package localauth

import "github.com/tmc/swiftui"

// NewLocalAuthView creates a pure-Go LocalAuthentication view with the given reason.
func NewLocalAuthView(reason string) swiftui.View {
	return swiftui.NewLocalAuthView(reason)
}
