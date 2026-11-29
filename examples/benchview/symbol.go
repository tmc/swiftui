//go:build darwin && arm64

package main

import ui "github.com/tmc/swiftui"

func absolutePointSymbol() *ui.View {
	body := ui.Circle().Overlay(ui.Circle().StrokeBorder(1).ForegroundStyle(ui.ColorRGBA(0.12, 0.12, 0.14, 0.9)))
	return &body
}
