//go:build darwin && arm64

package main

import (
	"log"

	ui "github.com/tmc/swiftui"
)

type editor struct {
	draft   *ui.State[string]
	preview *ui.State[string]
}

func newEditor() *editor {
	return &editor{
		draft:   ui.NewState(initialText),
		preview: ui.NewState(initialText),
	}
}

func (e *editor) refresh() {
	e.preview.Set(e.draft.Get())
}

func (e *editor) view() ui.View {
	return ui.VStack(
		ui.HStack(
			ui.Text("Markdown Editor").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
			ui.Spacer(),
			ui.Button("Refresh Preview", e.refresh).ButtonStyle(ui.ButtonStyleBorderedProminent),
		).Padding(12),
		ui.Divider(),
		ui.HStack(
			ui.TextEditor(e.draft.Binding()).MaxFrame(-1, -1).Font(ui.FontBody),
			ui.Divider(),
			ui.DynamicView(e.preview, renderPreview).MaxFrame(-1, -1),
		).MaxFrame(-1, -1),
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
			w, h := 0.0, 8.0
			views = append(views, ui.Spacer().Frame(&w, &h, ui.AlignCenter))
		case paragraph:
			views = append(views, ui.Text(line.text).Font(ui.FontBody))
		}
	}
	return ui.ScrollView(
		ui.VStack(views...).Spacing(4).
			MaxFrame(-1, 0).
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
