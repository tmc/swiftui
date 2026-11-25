//go:build !darwin

// Package mainthread reports whether the calling goroutine is executing on the
// OS main thread.
package mainthread

// OnMain reports whether the calling OS thread is the main thread.
// It always returns false on non-Darwin platforms.
func OnMain() bool { return false }
