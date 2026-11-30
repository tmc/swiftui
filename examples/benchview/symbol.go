//go:build darwin && arm64

package main

import ui "github.com/tmc/swiftui"

func absolutePointSymbol() *ui.View {
	body := ui.Circle().Overlay(ui.Circle().StrokeBorder(1).ForegroundStyle(ui.ColorGray.Opacity(0.85)))
	return &body
}
