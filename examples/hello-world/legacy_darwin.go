//go:build darwin && (!hellopure || !arm64)

package main

import ui "github.com/tmc/swiftui"

type (
	helloView     = ui.View
	helloViewable = ui.Viewable
	helloColor    = ui.Color
)

var (
	helloRGBA       = ui.RGBA
	helloSpacer     = ui.Spacer
	helloVStack     = ui.VStackSpaced
	helloZStack     = ui.ZStack
	helloLargeTitle = ui.FontLargeTitle
	helloBody       = ui.FontBody
	helloCaption    = ui.FontCaption
	helloBold       = ui.WeightBold
)

func helloText(text string) helloView          { return ui.Text(text).AsView() }
func helloLabel(text, symbol string) helloView { return ui.Label(text, symbol).AsView() }

func helloCircle(diameter float64, color helloColor) helloView {
	return ui.Circle().Fill(color).Frame(diameter, diameter).AsView()
}

func helloLargeImage(symbol string, color helloColor) helloView {
	return ui.Image(symbol).ForegroundStyle(color).ImageScale(ui.ImageScaleLarge)
}

func helloSecondaryCentered(text helloView) helloView {
	return (ui.TextView{View: text}).ForegroundStyleNamed("secondary").
		MultilineTextAlignment(ui.TextAlignmentCenter).AsView()
}

func runHello(root helloView) error {
	return ui.Run(ui.App{Windows: []ui.WindowConfig{{
		Title: helloTitle, Width: helloWidth, Height: helloHeight, Root: root,
	}}})
}

func renderHello(path string, root helloView) error {
	return ui.RenderPNG(path, root, helloWidth, helloHeight, 1)
}
