//go:build darwin && arm64 && !legacy

// Command calculator demonstrates a working calculator app built with SwiftUI from Go.
//
// It renders a 4x5 grid of buttons for digits, operators, and functions,
// with a reactive display using generated SwiftUI bindings. All arithmetic logic is
// implemented as a pure Go state machine.
//
// Usage:
//
//	go run .
//
// The legacy bridge remains available with go run -tags legacy .
package main

import (
	"log"

	ui "github.com/tmc/swiftui/pure"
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
			MaxFrame(-1, 0)
	}
	opBtn := func(label string) ui.View {
		return ui.Button(label, func() { c.inputOp(label) }).
			ControlSize(ui.ControlSizeLarge).
			ButtonStyle(ui.ButtonStyleBorderedProminent).
			MaxFrame(-1, 0)
	}
	funcBtn := func(label string, action func()) ui.View {
		return ui.Button(label, action).
			ControlSize(ui.ControlSizeLarge).
			ButtonStyle(ui.ButtonStyleBordered).
			SecondaryForeground().
			MaxFrame(-1, 0)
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
							SecondaryForeground(),
						ui.Spacer(),
					),
				).Spacing(4).View.MaxFrame(-1, 0),
			),

			ui.VStack(
				ui.HStack(
					ui.Spacer(),
					ui.Text("Result").
						Font(ui.FontCaption).
						SecondaryForeground(),
				),
				ui.HStack(
					ui.Spacer(),
					ui.DynamicView(display, ui.Text).
						Font(ui.SystemFont(52)).
						FontWeight(ui.WeightLight).
						MonospacedDigit(),
				),
			).Spacing(8).View.Padding(16).
				BackgroundStyle("regularMaterial").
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
						MaxFrame(-1, 0),
					ui.Button("=", func() { c.evaluate() }).
						ControlSize(ui.ControlSizeLarge).
						ButtonStyle(ui.ButtonStyleBorderedProminent).
						Tint(ui.ColorRGBA(0.2, 0.6, 1.0, 1.0)).
						MaxFrame(-1, 0),
				).Spacing(8),
			).Spacing(8),
		).Spacing(14).View.Padding(18).MinFrame(320, 450),
	}}, StandardMenus: true})
}
