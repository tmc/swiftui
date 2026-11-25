//go:build darwin && arm64

// Package localauth provides pure-Go SwiftUI bindings for Apple's
// LocalAuthentication framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Use [NewLocalAuthView] to create a [swiftui.View] that prompts the user
// for biometric or password authentication with a localized reason string:
//
//	view := localauth.NewLocalAuthView("Unlock saved credentials")
package localauth
