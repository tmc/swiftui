//go:build darwin && (amd64 || scenesmokelegacy)

package main

import "github.com/tmc/swiftui"

type (
	sceneApp          = swiftui.App
	sceneWindow       = swiftui.WindowConfig
	sceneCommandGroup = swiftui.CommandGroup
	sceneCommandItem  = swiftui.CommandItem
)

var (
	sceneText          = swiftui.Text
	sceneButton        = swiftui.Button
	sceneTitleFont     = swiftui.FontTitle
	sceneVStack        = swiftui.VStack
	sceneVStackSpaced  = swiftui.VStackSpaced
	runSceneApp        = swiftui.Run
	sceneOpenWindow    = swiftui.OpenWindow
	errSceneNotRunning = swiftui.ErrAppNotRunning
	errSceneNoWindow   = swiftui.ErrNoWindow
)
