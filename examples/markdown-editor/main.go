//go:build darwin && arm64

// Command markdown-editor demonstrates a live-preview Markdown editor built
// with pure-Go SwiftUI.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/markdown-editor
package main

import (
	"log"

	ui "github.com/tmc/swiftui"
)

type editor struct {
	draft *ui.State[string]
}

func newEditor() *editor {
	return &editor{
		draft: ui.NewState(initialText),
	}
}

func (e *editor) view() ui.View {
	return ui.VStack(
		ui.HStack(
			ui.Text("Markdown Editor").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
			ui.Spacer(),
			ui.Text("Live preview").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		).Padding(12),
		ui.Divider(),
		ui.HStack(
			ui.TextEditor(e.draft.Binding()).FillSize().Font(ui.FontBody),
			ui.Divider(),
			ui.DynamicView(e.draft, renderPreview).FillSize(),
		).FillSize(),
	).Padding(0)
}

func renderPreview(text string) ui.View {
	var views []ui.Viewable
	for _, line := range previewLines(text) {
		switch line.kind {
		case heading:
			views = append(views, ui.Text(line.text).Font(ui.FontTitle).FontWeight(ui.WeightBold))
		case listItem:
			views = append(views, ui.Label(line.text, "circle.fill"))
		case blank:
			views = append(views, ui.Spacer().FrameHeight(8))
		case paragraph:
			views = append(views, ui.Text(line.text).Font(ui.FontBody))
		}
	}
	return ui.ScrollView(
		ui.VStack(views...).
			Alignment(ui.HorizontalLeading).
			Spacing(4).
			FillWidthAligned(ui.AlignLeading).
			Padding(12),
	).View
}

func runEditor(e *editor) error {
	return ui.Run(ui.App{
		Windows: []ui.WindowConfig{{
			ID: "markdown-editor", Title: "Markdown Editor", Width: 900, Height: 600, Root: e.view(),
		}},
		StandardMenus: true,
	})
}

func main() {
	ui.Main(func() {
		if err := runEditor(newEditor()); err != nil {
			log.Fatal(err)
		}
	})
}
