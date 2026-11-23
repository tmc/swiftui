//go:build darwin && arm64

package pure

import (
	"fmt"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Tint sets the SwiftUI tint color for controls inside v.
func (v View) Tint(color Color) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		inner, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		tint, err := color.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: Tint color: %w", err)
		}
		out, err := s.lib.Tint(inner, swiftui.SwiftOptional[*swiftui.Color]{Value: tint, Present: true})
		if err != nil {
			return nil, fmt.Errorf("ui: Tint: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ForegroundStyle paints the foreground using a SwiftUI color shape style.
func (v View) ForegroundStyle(color Color) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		inner, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		style, err := color.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: ForegroundStyle color: %w", err)
		}
		out, err := s.lib.ForegroundStyle(inner, style)
		if err != nil {
			return nil, fmt.Errorf("ui: ForegroundStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
