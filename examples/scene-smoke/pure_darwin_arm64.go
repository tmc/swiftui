//go:build darwin && arm64 && !scenesmokelegacy

package main

import ui "github.com/tmc/swiftui/pure"

type (
	sceneApp          = ui.App
	sceneWindow       = ui.WindowConfig
	sceneCommandGroup = ui.CommandGroup
	sceneCommandItem  = ui.CommandItem
)

var (
	sceneText          = ui.Text
	sceneButton        = ui.Button
	sceneTitleFont     = ui.FontTitle
	sceneVStack        = ui.VStack
	sceneOpenWindow    = ui.OpenWindow
	errSceneNotRunning = ui.ErrAppNotRunning
	errSceneNoWindow   = ui.ErrNoWindow
)

func sceneVStackSpaced(spacing float64, children ...ui.Viewable) ui.VStackView {
	return ui.VStack(children...).Spacing(spacing)
}

func runSceneApp(app sceneApp) error {
	app.AlternateQuit = true
	for i := range app.Windows {
		w := &app.Windows[i]
		w.RestoreFrame = true
		root, render := w.Root, w.Render
		width, height := w.Width, w.Height
		w.Render = func() ui.Viewable {
			content := root
			if render != nil {
				content = render()
			}
			return ui.Group(content).MinFrame(width, height)
		}

	}
	return ui.Run(app)
}
