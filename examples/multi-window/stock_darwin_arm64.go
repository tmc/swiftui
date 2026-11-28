//go:build darwin && arm64

// Command multi-window demonstrates shared state in native SwiftUI windows.
package main

import (
	"log"

	ui "github.com/tmc/swiftui"
)

const (
	mainWindowID      = "main"
	inspectorWindowID = "inspector"
)

func main() {
	ui.Main(func() {
		count := ui.NewState(0)
		if err := ui.Run(application(count)); err != nil {
			log.Fatal(err)
		}
	})
}

func application(count *ui.State[int]) ui.App {
	return ui.App{
		Windows: []ui.WindowConfig{
			{
				ID: mainWindowID, Title: "Multi-Window", Width: 520, Height: 360,
				RestoreFrame: true, Render: func() ui.Viewable { return mainWindow(count) },
			},
			{
				ID: inspectorWindowID, Title: "Inspector", Width: 320, Height: 320,
				RestoreFrame: true, Render: func() ui.Viewable { return inspectorWindow(count) },
			},
		},
		Settings: &ui.SettingsConfig{
			Title: "Settings", Width: 360, Height: 240,
			Root: ui.VStack(
				ui.Text("Settings").Font(ui.FontTitle2).FontWeight(ui.WeightSemibold),
				ui.Text("Reachable from the app menu (Cmd-,).").Font(ui.FontBody).ForegroundStyleNamed("secondary"),
				ui.Spacer(),
			).Spacing(12).Padding(24).MinFrame(360, 240),
		},
		StandardMenus: true,
		AlternateQuit: true,
	}
}

func mainWindow(count *ui.State[int]) ui.View {
	return ui.VStack(
		ui.Spacer(),
		ui.Text("Multi-Window").Font(ui.FontLargeTitle).FontWeight(ui.WeightBold),
		ui.Text("Two windows and a Settings scene from one swiftui.App.").
			Font(ui.FontBody).ForegroundStyleNamed("secondary").MultilineTextAlignment(ui.TextAlignmentCenter),
		ui.HStack(
			ui.Text("Shared count:").Font(ui.FontTitle2),
			ui.Textf("%d", count.Get()).Font(ui.FontTitle2).FontWeight(ui.WeightBold),
		).Spacing(6),
		ui.HStack(
			ui.Button("Increment", func() {
				count.Update(func(value int) int { return value + 1 })
			}).ButtonStyle(ui.ButtonStyleBorderedProminent),
			ui.Button("Open Inspector", func() {
				if err := ui.OpenWindow(inspectorWindowID); err != nil {
					log.Printf("open inspector: %v", err)
				}
			}).ButtonStyle(ui.ButtonStyleBordered),
		).Spacing(12),
		ui.Spacer(),
	).Spacing(18).Padding(28).MinFrame(520, 360)
}

func inspectorWindow(count *ui.State[int]) ui.View {
	return ui.VStack(
		ui.Spacer(),
		ui.ImageSystem("sidebar.right").
			ForegroundStyle(ui.ColorRGBA(0.35, 0.65, 1.0, 1.0)).
			ImageScale(ui.ImageScaleLarge),
		ui.Text("Inspector").Font(ui.FontTitle).FontWeight(ui.WeightSemibold),
		ui.HStack(
			ui.Text("Observing count:").Font(ui.FontBody).ForegroundStyleNamed("secondary"),
			ui.Textf("%d", count.Get()).Font(ui.FontBody).ForegroundStyleNamed("secondary"),
		).Spacing(6),
		ui.Text("This window shares state with the main window and is\nopened or focused by id at runtime.").
			Font(ui.FontCaption).ForegroundStyleNamed("secondary").MultilineTextAlignment(ui.TextAlignmentCenter),
		ui.Spacer(),
	).Spacing(16).Padding(24).MinFrame(320, 320)
}
