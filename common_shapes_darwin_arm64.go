//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Circle creates a native SwiftUI circle centered in its layout space.
func Circle() ShapeView {
	return newShapeView(func(s *Scope) (swiftuibind.Shape, error) {
		shape := s.lib.Circle().New()
		if shape == nil {
			return nil, fmt.Errorf("swiftui: Circle: %w", s.valueError())
		}
		s.Track(shape)
		return shape, nil
	})
}
