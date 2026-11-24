//go:build darwin && arm64

package swiftui

import "errors"

// WithWindowAnimation updates state and renders an open window inside a
// SwiftUI animation transaction. It uses the main thread of the active App.
// The update follows the same rules as [Host.WithAnimation].
func WithWindowAnimation(id string, animation Animation, update func()) error {
	var updateErr error
	err := runOnAppMain(func() {
		run := runningApp.Load()
		if run == nil {
			updateErr = ErrAppNotRunning
			return
		}
		window := run.windows[id]
		if window == nil {
			updateErr = ErrNoWindow
			return
		}
		updateErr = window.host.WithAnimation(animation, update)
	})
	return errors.Join(err, updateErr)
}
