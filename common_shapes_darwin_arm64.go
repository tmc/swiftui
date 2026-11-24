//go:build darwin && arm64

package swiftui

import swiftui "github.com/tmc/swiftui/internal/swiftuibind"

// Circle creates a native SwiftUI circle centered in its layout space.
func Circle() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		shape := s.lib.Circle().New()
		if shape == nil {
			return nil, s.valueError()
		}
		s.Track(shape)
		return shape, nil
	}}
}
