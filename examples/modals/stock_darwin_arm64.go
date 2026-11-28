//go:build darwin && arm64

// Command modals demonstrates native SwiftUI presentations from Go.
package main

import (
	"log"

	ui "github.com/tmc/swiftui"
)

func main() {
	ui.Main(func() {
		if err := ui.Run(ui.App{Windows: []ui.WindowConfig{{
			ID: "modals", Title: "Modal Presentations", Width: 500, Height: 520,
			Centered: true, Root: modals().MinFrame(500, 520),
		}}, StandardMenus: true}); err != nil {
			log.Fatal(err)
		}
	})
}

func modals() ui.View {
	sheet := ui.NewState(false)
	alert := ui.NewState(false)
	confirm := ui.NewState(false)
	popover := ui.NewState(false)
	cover := ui.NewState(false)
	return ui.VStack(
		ui.Text("Modal Presentations").Font(ui.FontTitle).FontWeight(ui.WeightBold),
		ui.Text("Tap each button to trigger a different modal type.").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		ui.Divider(),
		ui.Button("Sheet", func() { sheet.Set(true) }).ButtonStyle(ui.ButtonStyleBordered).
			ControlSize(ui.ControlSizeLarge).
			Help("Present a modal sheet").Sheet(sheet.Binding(), sheetContent()),
		ui.Button("Alert", func() { alert.Set(true) }).ButtonStyle(ui.ButtonStyleBordered).
			ControlSize(ui.ControlSizeLarge).
			Help("Show an alert dialog").Alert("File Saved", "Your document has been saved successfully.", alert.Binding()),
		ui.Button("Confirmation Dialog", func() { confirm.Set(true) }).ButtonStyle(ui.ButtonStyleBordered).
			ControlSize(ui.ControlSizeLarge).
			Help("Show a confirmation dialog with actions").ConfirmationDialog("Delete Item?", confirm.Binding(), ui.VStack(
			ui.Button("Delete", func() {}),
			ui.Button("Archive Instead", func() {}),
		)),
		ui.Button("Popover", func() { popover.Set(true) }).ButtonStyle(ui.ButtonStyleBordered).
			ControlSize(ui.ControlSizeLarge).
			Help("Show a popover").Popover(popover.Binding(), popoverContent()),
		ui.Button("Full Screen Cover", func() { cover.Set(true) }).ButtonStyle(ui.ButtonStyleBorderedProminent).
			ControlSize(ui.ControlSizeLarge).
			Help("Present a full-screen modal (a sheet on macOS)").FullScreenCover(cover.Binding(), fullScreenContent(cover)),
		ui.Divider(),
		ui.GroupBox("Context Menu", ui.VStack(
			ui.Label("Right-click here", "cursorarrow.click.2").Font(ui.FontBody).Padding(20).
				ContextMenu(ui.VStack(
					ui.Button("Cut", func() {}),
					ui.Button("Copy", func() {}),
					ui.Button("Paste", func() {}),
					ui.Divider(),
					ui.Button("Select All", func() {}),
				)),
		)),
	).Spacing(16).Padding(30)
}

func sheetContent() ui.View {
	return ui.VStack(
		ui.ImageSystem("doc.text.fill").ImageScale(ui.ImageScaleLarge).ForegroundStyle(ui.ColorBlue),
		ui.Text("Sheet Content").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
		ui.Text("This is a modal sheet. Drag down or press Escape to dismiss.").
			Font(ui.FontBody).ForegroundStyleNamed("secondary"),
	).Spacing(16).Padding(40).FrameSize(400, 250)
}

func popoverContent() ui.View {
	return ui.VStack(
		ui.Text("Quick Info").Font(ui.FontHeadline),
		ui.Divider(),
		ui.Label("3 items selected", "checkmark.circle").Font(ui.FontBody),
		ui.Label("Last modified today", "clock").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
	).Spacing(8).Padding(16)
}

func fullScreenContent(state *ui.State[bool]) ui.View {
	return ui.VStack(
		ui.Spacer(),
		ui.ImageSystem("rectangle.expand.vertical").ImageScale(ui.ImageScaleLarge).ForegroundStyle(ui.ColorBlue),
		ui.Text("Full Screen Cover").Font(ui.FontTitle).FontWeight(ui.WeightBold),
		ui.Text("This modal covers the entire screen.").Font(ui.FontBody).ForegroundStyleNamed("secondary"),
		ui.Button("Dismiss", func() { state.Set(false) }).
			ButtonStyle(ui.ButtonStyleBorderedProminent).ControlSize(ui.ControlSizeLarge),
		ui.Spacer(),
	).Spacing(20).Padding(40)
}
