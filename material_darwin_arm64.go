//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// RegularMaterialBackground fills the background with the standard translucent
// SwiftUI material.
func (v View) RegularMaterialBackground() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		material := s.lib.Material().RegularMaterial()
		if material == nil {
			return nil, s.valueError()
		}
		s.Track(material)
		out, err := s.lib.BackgroundIgnoresSafeAreaEdgesGenericParamEdgeSet(inner, material, swiftuibind.EdgeSetAll)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
