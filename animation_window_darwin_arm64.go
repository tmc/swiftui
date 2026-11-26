//go:build darwin && arm64

package swiftui

import (
	"errors"

	"github.com/ebitengine/purego/objc"
)

// WithAnimation updates state and renders the active or default open window
// inside a SwiftUI animation transaction. It uses the main thread of the
// active App and follows the same rules as [Host.WithAnimation].
func WithAnimation(anim Animation, update func()) error {
	var updateErr error
	err := runOnAppMain(func() {
		run := runningApp.Load()
		if run == nil {
			updateErr = ErrAppNotRunning
			return
		}
		window := activeAppWindow(run)
		if window == nil {
			updateErr = ErrNoWindow
			return
		}
		updateErr = window.host.WithAnimation(anim, update)
	})
	return errors.Join(err, updateErr)
}

func activeAppWindow(run *appRun) *appWindow {
	if len(run.windows) == 0 {
		return nil
	}
	if run.app != 0 {
		if keyWin := run.app.Send(objc.RegisterName("keyWindow")); keyWin != 0 {
			if id, ok := run.ids[keyWin]; ok {
				if w := run.windows[id]; w != nil {
					return w
				}
			}
		}
		if mainWin := run.app.Send(objc.RegisterName("mainWindow")); mainWin != 0 {
			if id, ok := run.ids[mainWin]; ok {
				if w := run.windows[id]; w != nil {
					return w
				}
			}
		}
	}
	if w := run.windows["main"]; w != nil {
		return w
	}
	var chosenID string
	var chosen *appWindow
	for id, w := range run.windows {
		if w == nil {
			continue
		}
		if chosen == nil || id < chosenID {
			chosenID = id
			chosen = w
		}
	}
	return chosen
}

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
