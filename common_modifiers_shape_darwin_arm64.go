//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// RoundedRectangle creates a SwiftUI shape with continuous rounded corners.
func RoundedRectangle(cornerRadius float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		view := s.lib.RoundedRectangle().NewCornerRadius(cornerRadius, swiftuibind.RoundedCornerStyleContinuous)
		if view == nil {
			return nil, s.valueError()
		}
		s.Track(view)
		return view, nil
	}}
}
