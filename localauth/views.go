//go:build darwin && arm64

package localauth

import "github.com/tmc/swiftui"

// View returns a LocalAuthentication view that prompts with reason.
func View(reason string) swiftui.View {
	return swiftui.NewLocalAuthView(reason)
}
