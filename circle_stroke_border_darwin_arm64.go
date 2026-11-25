//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CircleStrokeBorder draws an antialiased stroke inside a circle's boundary.
func CircleStrokeBorder(lineWidth float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		border, err := makeCircleStrokeBorder(s, lineWidth)
		if err != nil {
			return nil, fmt.Errorf("swiftui: circle stroke border: %w", err)
		}
		return border, nil
	}}
}
