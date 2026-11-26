//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// BackgroundRoundedRect draws a continuous rounded rectangle behind v.
func (v View) BackgroundRoundedRect(color Color, radius float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		root, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fill, err := color.materialize(s)
		if err != nil {
			return nil, err
		}
		shape := s.lib.RoundedRectangle().NewCornerRadius(radius, swiftuibind.RoundedCornerStyleContinuous)
		if shape == nil {
			return nil, s.valueError()
		}
		s.Track(shape)
		out, err := s.lib.BackgroundInFillStyleGenericParamGenericParamFillStyle(root, fill, shape, swiftuibind.FillStyle{IsAntialiased: true})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
