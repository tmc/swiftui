// Package native provides an AppKit host for the macOS ARKit placeholder.
// It is an opt-in alternative to the root Swift bridge.
package native

import "errors"

var (
	// ErrUnavailable reports a macOS release or architecture outside this binding.
	ErrUnavailable = errors.New("native ARKit placeholder requires macOS 26 or later on arm64")
	// ErrMainThread reports a call from a thread other than the macOS main thread.
	ErrMainThread = errors.New("native ARKit placeholder must run on the macOS main thread")
	// ErrClosed reports a zero or closed Host.
	ErrClosed = errors.New("native ARKit placeholder host is closed")
	// ErrInUse reports a Close called while WithNSView is borrowing the view.
	ErrInUse = errors.New("native ARKit placeholder host is in use")
)
