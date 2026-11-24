//go:build darwin && (amd64 || legacy)

// Command calculator demonstrates a working calculator app built with SwiftUI from Go.
//
// It renders a 4x5 grid of buttons for digits, operators, and functions,
// with a reactive display using StringState. All arithmetic logic is
// implemented as a pure Go state machine.
//
// Usage:
//
//	go run .
package main

import (
	"log"
	"runtime"

	"github.com/tmc/swiftui"
)

func init() { runtime.LockOSThread() }

func main() {
	display := swiftui.NewStringState("0")
	c := &calc{
		display:  display,
		newDigit: false,
	}

	// Button builder helpers.
	numBtn := func(label string) swiftui.View {
		l := label
		return swiftui.Button(l, func() { c.inputDigit(l) }).
			ControlSize(swiftui.ControlSizeLarge).
			ButtonStyle(swiftui.ButtonStyleBordered).
			MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}
	opBtn := func(label string) swiftui.View {
		l := label
		return swiftui.Button(l, func() { c.inputOp(l) }).
			ControlSize(swiftui.ControlSizeLarge).
			ButtonStyle(swiftui.ButtonStyleBorderedProminent).
			MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}
	funcBtn := func(label string, action func()) swiftui.View {
		return swiftui.Button(label, action).
			ControlSize(swiftui.ControlSizeLarge).
			ButtonStyle(swiftui.ButtonStyleBordered).
			ForegroundStyleNamed("secondary").
			MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset)
	}
	if err := swiftui.Run(swiftui.App{Windows: []swiftui.WindowConfig{{
		Title:  "Calculator",
		Width:  320,
		Height: 450,
		Root: swiftui.VStackSpaced(14,
			swiftui.HStack(
				swiftui.VStackSpaced(4,
					swiftui.HStack(
						swiftui.Text("Calculator").
							Font(swiftui.FontTitle3).
							FontWeight(swiftui.WeightBold),
						swiftui.Spacer(),
					),
					swiftui.HStack(
						swiftui.Text("Standard arithmetic with reactive Go state.").
							Font(swiftui.FontCaption).
							ForegroundStyleNamed("secondary"),
						swiftui.Spacer(),
					),
				).MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
			),

			swiftui.VStackSpaced(8,
				swiftui.HStack(
					swiftui.Spacer(),
					swiftui.Text("Result").
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
				),
				swiftui.HStack(
					swiftui.Spacer(),
					swiftui.TextFromString(display).
						Font(swiftui.FontSystem(52)).
						FontWeight(swiftui.WeightLight).
						MonospacedDigit(),
				),
			).Padding(16).
				BackgroundStyle("regularMaterial").
				CornerRadius(18),

			swiftui.VStackSpaced(8,
				swiftui.HStackSpaced(8,
					funcBtn("C", c.clear),
					funcBtn("±", c.toggleSign),
					funcBtn("%", c.percent),
					opBtn("÷"),
				),
				swiftui.HStackSpaced(8,
					numBtn("7"), numBtn("8"), numBtn("9"),
					opBtn("×"),
				),
				swiftui.HStackSpaced(8,
					numBtn("4"), numBtn("5"), numBtn("6"),
					opBtn("-"),
				),
				swiftui.HStackSpaced(8,
					numBtn("1"), numBtn("2"), numBtn("3"),
					opBtn("+"),
				),
				swiftui.HStackSpaced(8,
					numBtn("0"),
					swiftui.Button(".", func() { c.inputDot() }).
						ControlSize(swiftui.ControlSizeLarge).
						ButtonStyle(swiftui.ButtonStyleBordered).
						MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
					swiftui.Button("=", func() { c.evaluate() }).
						ControlSize(swiftui.ControlSizeLarge).
						ButtonStyle(swiftui.ButtonStyleBorderedProminent).
						Tint(swiftui.RGBA(0.2, 0.6, 1.0, 1.0)).
						MaxFrame(swiftui.FrameInfinity, swiftui.FrameUnset),
				),
			),
		).Padding(18),
	}}}); err != nil {
		log.Fatal(err)
	}
}
