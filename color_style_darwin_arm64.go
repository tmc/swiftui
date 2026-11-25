//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Tint sets the SwiftUI tint color for controls inside v.
func (v View) Tint(color Color) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		tint, err := color.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tint color: %w", err)
		}
		out, err := s.lib.Tint(inner, swiftuibind.SwiftOptional[*swiftuibind.Color]{Value: tint, Present: true})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Tint: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ForegroundStyle paints the foreground using a SwiftUI color shape style.
func (v View) ForegroundStyle(color Color) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		style, err := color.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ForegroundStyle color: %w", err)
		}
		out, err := s.lib.ForegroundStyle(inner, style)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ForegroundStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
