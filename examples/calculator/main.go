//go:build darwin && arm64

// Command calculator demonstrates a working calculator app built with SwiftUI from Go.
//
// It renders a 4x5 grid of buttons for digits, operators, and functions,
// with a reactive display using generated SwiftUI bindings. All arithmetic logic is
// implemented as a pure Go state machine.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/calculator
package main

import (
	"log"

	ui "github.com/tmc/swiftui"
)

func main() {
	ui.Main(func() {
		if err := run(); err != nil {
			log.Fatal(err)
		}
	})
}

func run() error {
	display := ui.NewState("0")
	c := &calc{
		display:  display,
		newDigit: false,
	}

	// Button builder helpers.
	numBtn := func(label string) ui.View {
		return ui.Button(label, func() { c.inputDigit(label) }).
			ControlSize(ui.ControlSizeLarge).
			ButtonStyle(ui.ButtonStyleBordered).
			FillWidth()
	}
	opBtn := func(label string) ui.View {
		return ui.Button(label, func() { c.inputOp(label) }).
			ControlSize(ui.ControlSizeLarge).
			ButtonStyle(ui.ButtonStyleBorderedProminent).
			FillWidth()
	}
	funcBtn := func(label string, action func()) ui.View {
		return ui.Button(label, action).
			ControlSize(ui.ControlSizeLarge).
			ButtonStyle(ui.ButtonStyleBordered).
			ForegroundStyleNamed("secondary").
			FillWidth()
	}
	return ui.Run(ui.App{Windows: []ui.WindowConfig{{
		Title:  "Calculator",
		Width:  320,
		Height: 450,
		Root: ui.VStack(
			ui.HStack(
				ui.VStack(
					ui.HStack(
						ui.Text("Calculator").
							Font(ui.FontTitle3).
							FontWeight(ui.WeightBold),
						ui.Spacer(),
					),
					ui.HStack(
						ui.Text("Standard arithmetic with reactive Go state.").
							Font(ui.FontCaption).
							ForegroundStyleNamed("secondary"),
						ui.Spacer(),
					),
				).Spacing(4).FillWidth(),
			),

			ui.VStack(
				ui.HStack(
					ui.Spacer(),
					ui.Text("Result").
						Font(ui.FontCaption).
						ForegroundStyleNamed("secondary"),
				),
				ui.HStack(
					ui.Spacer(),
					ui.DynamicView(display, ui.Text).
						Font(ui.SystemFont(52)).
						FontWeight(ui.WeightLight).
						MonospacedDigit(),
				),
			).Spacing(8).Padding(16).
				BackgroundStyle(ui.BackgroundRegularMaterial).
				CornerRadius(18),

			ui.VStack(
				ui.HStack(
					funcBtn("C", c.clear),
					funcBtn("±", c.toggleSign),
					funcBtn("%", c.percent),
					opBtn("÷"),
				).Spacing(8),
				ui.HStack(
					numBtn("7"), numBtn("8"), numBtn("9"),
					opBtn("×"),
				).Spacing(8),
				ui.HStack(
					numBtn("4"), numBtn("5"), numBtn("6"),
					opBtn("-"),
				).Spacing(8),
				ui.HStack(
					numBtn("1"), numBtn("2"), numBtn("3"),
					opBtn("+"),
				).Spacing(8),
				ui.HStack(
					numBtn("0"),
					ui.Button(".", func() { c.inputDot() }).
						ControlSize(ui.ControlSizeLarge).
						ButtonStyle(ui.ButtonStyleBordered).
						FillWidth(),
					ui.Button("=", func() { c.evaluate() }).
						ControlSize(ui.ControlSizeLarge).
						ButtonStyle(ui.ButtonStyleBorderedProminent).
						Tint(ui.ColorRGBA(0.2, 0.6, 1.0, 1.0)).
						FillWidth(),
				).Spacing(8),
			).Spacing(8),
		).Spacing(14).Padding(18).MinFrame(320, 450),
	}}, StandardMenus: true})
}
