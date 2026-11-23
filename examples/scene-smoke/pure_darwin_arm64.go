//go:build scenesmokepure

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
	runSceneApp        = ui.Run
	sceneOpenWindow    = ui.OpenWindow
	errSceneNotRunning = ui.ErrAppNotRunning
	errSceneNoWindow   = ui.ErrNoWindow
)

func sceneVStackSpaced(spacing float64, children ...ui.Viewable) ui.VStackView {
	return ui.VStack(children...).Spacing(spacing)
}
