//go:build darwin && arm64

// Command pure-multi-window shares Go state across AppKit windows and settings.
package main

import (
	"log"
	"strings"

	"github.com/tmc/swiftui/pure"
)

const inspectorID = "inspector"

func main() {
	pure.Main(func() {
		if err := pure.Run(application()); err != nil {
			log.Fatal(err)
		}
	})
}

func application() pure.App {
	count := pure.NewState(0)
	paths := pure.NewState("No file selected")
	savePath := pure.NewState("No destination selected")
	status := pure.NewState("")
	openInspector := func() {
		if err := pure.OpenWindow(inspectorID); err != nil {
			status.Set(err.Error())
		}
	}
	main := func() pure.Viewable {
		return pure.VStack(
			pure.Text("Multi-Window").Font(pure.FontTitle),
			pure.Textf("Shared count: %d", count.Get()),
			pure.HStack(
				pure.Button("Increment", func() { count.Set(count.Get() + 1) }),
				pure.Button("Open Inspector", openInspector),
			).Spacing(8),
			pure.Text(status.Get()),
		).Spacing(16).Padding(24)
	}
	inspect := func() pure.Viewable {
		return pure.VStack(
			pure.Text("Inspector").Font(pure.FontTitle2),
			pure.Textf("Shared count: %d", count.Get()),
			pure.Button("Choose Files…", func() {
				if selected, ok := pure.OpenPanel(pure.OpenPanelOptions{
					Title: "Choose Files", AllowsMultiple: true,
				}); ok {
					paths.Set(strings.Join(selected, "\n"))
				}
			}),
			pure.Text(paths.Get()),
			pure.Button("Choose Save Location…", func() {
				if selected, ok := pure.SavePanel(pure.SavePanelOptions{
					Title: "Choose Save Location", Name: "notes.txt",
				}); ok {
					savePath.Set(selected)
				}
			}),
			pure.Text(savePath.Get()),
		).Spacing(12).Padding(24)
	}
	return pure.App{
		Windows: []pure.WindowConfig{
			{ID: "main", Title: "Pure Multi-Window", Width: 520, Height: 360, Render: main},
			{ID: inspectorID, Title: "Pure Inspector", Width: 480, Height: 360, Render: inspect},
		},
		Settings: &pure.SettingsConfig{
			Title: "Pure Settings", Width: 360, Height: 200,
			Root: pure.VStack(
				pure.Text("Settings").Font(pure.FontTitle2),
				pure.Text("Open Settings again with Command–Comma."),
			).Spacing(12).Padding(24),
		},
	}
}
