//go:build benchviewpure && chartsfullstock

package main

import ui "github.com/tmc/swiftui/pure"

func absolutePointSymbol() *ui.View {
	body := ui.Circle().Overlay(ui.CircleStrokeBorder(1).ForegroundStyle(ui.ColorRGBA(0.12, 0.12, 0.14, 0.9)))
	return &body
}
