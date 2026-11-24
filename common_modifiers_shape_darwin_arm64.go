//go:build darwin && arm64

package swiftui

import swiftui "github.com/tmc/swiftui/internal/swiftuibind"

// RoundedRectangle creates a SwiftUI shape with continuous rounded corners.
func RoundedRectangle(cornerRadius float64) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		view := s.lib.RoundedRectangle().NewCornerRadius(cornerRadius, swiftui.RoundedCornerStyleContinuous)
		if view == nil {
			return nil, s.valueError()
		}
		s.Track(view)
		return view, nil
	}}
}
