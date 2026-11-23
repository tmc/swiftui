//go:build darwin && arm64

package pure

import (
	"fmt"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// CircleStrokeBorder draws an antialiased stroke inside a circle's boundary.
func CircleStrokeBorder(lineWidth float64) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		border, err := makeCircleStrokeBorder(s, lineWidth)
		if err != nil {
			return nil, fmt.Errorf("ui: circle stroke border: %w", err)
		}
		return border, nil
	}}
}
