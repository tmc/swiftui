//go:build darwin && arm64

// Command hello-world displays a native SwiftUI window from Go.
package main

import (
	"log"

	"github.com/tmc/swiftui"
)

const (
	helloTitle  = "Hello World"
	helloWidth  = 500
	helloHeight = 320
)

func main() {
	swiftui.Main(func() {
		err := swiftui.Run(swiftui.App{
			Windows: []swiftui.WindowConfig{{
				Title:  helloTitle,
				Width:  helloWidth,
				Height: helloHeight,
				Root:   helloContent().MinFrame(helloWidth, helloHeight),
			}},
			StandardMenus: true,
		})
		if err != nil {
			log.Fatal(err)
		}
	})
}

func helloContent() swiftui.View {
	return swiftui.VStack(
		swiftui.Spacer(),
		swiftui.ZStack(
			swiftui.Circle().
				ForegroundStyle(swiftui.ColorRGBA(0.28, 0.55, 1.0, 0.14)).
				FrameSize(112, 112),
			swiftui.ImageSystem("hand.wave.fill").
				ForegroundStyle(swiftui.ColorRGBA(0.35, 0.65, 1.0, 1.0)).
				ImageScale(swiftui.ImageScaleLarge),
		),
		swiftui.Text("Hello from Go!").
			Font(swiftui.FontLargeTitle).
			FontWeight(swiftui.WeightBold),
		swiftui.Text("A native macOS window rendered through SwiftUI and driven from Go.").
			Font(swiftui.FontBody).
			ForegroundStyleNamed("secondary").
			MultilineTextAlignment(swiftui.TextAlignmentCenter),
		swiftui.Label("pure Go SwiftUI", "sparkles").
			Font(swiftui.FontCaption).
			ForegroundStyle(swiftui.ColorRGBA(0.3, 0.8, 0.4, 1.0)),
		swiftui.Spacer(),
	).Spacing(18).Padding(28)
}
