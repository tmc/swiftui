//go:build hellopure

package main

import ui "github.com/tmc/swiftui/pure"

type (
	helloView     = ui.View
	helloViewable = ui.Viewable
	helloColor    = ui.Color
)

var (
	helloRGBA       = ui.ColorRGBA
	helloSpacer     = ui.Spacer
	helloText       = ui.Text
	helloLabel      = ui.Label
	helloLargeTitle = ui.FontLargeTitle
	helloBody       = ui.FontBody
	helloCaption    = ui.FontCaption
	helloBold       = ui.WeightBold
)

func helloVStack(spacing float64, children ...helloViewable) helloView {
	return ui.VStack(children...).Spacing(spacing).View
}

func helloZStack(children ...helloViewable) helloView {
	return ui.ZStack(children...).View
}

func helloCircle(diameter float64, color helloColor) helloView {
	return ui.Circle().ForegroundStyle(color).FrameSize(diameter, diameter)
}

func helloLargeImage(symbol string, color helloColor) helloView {
	return ui.ImageSystem(symbol).ForegroundStyle(color).ImageScale(ui.ImageScaleLarge)
}

func helloSecondaryCentered(text helloView) helloView {
	return text.SecondaryForeground().CenterMultilineText()
}

func runHello(root helloView) error {
	return ui.Run(ui.App{Windows: []ui.WindowConfig{{
		Title: helloTitle, Width: helloWidth, Height: helloHeight, Root: root.MinFrame(helloWidth, helloHeight),
	}}})
}

func renderHello(path string, root helloView) error {
	return ui.RenderPNG(path, root, helloWidth, helloHeight, 1)
}
