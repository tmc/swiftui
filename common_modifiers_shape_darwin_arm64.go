//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// RoundedRectangle creates a SwiftUI shape with continuous rounded corners.
func RoundedRectangle(cornerRadius float64) ShapeView {
	return newShapeView(func(s *Scope) (swiftuibind.Shape, error) {
		shape := s.lib.RoundedRectangle().NewCornerRadius(cornerRadius, swiftuibind.RoundedCornerStyleContinuous)
		if shape == nil {
			return nil, fmt.Errorf("swiftui: RoundedRectangle: %w", s.valueError())
		}
		s.Track(shape)
		return shape, nil
	})
}
