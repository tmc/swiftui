//go:build darwin && arm64

package pure

import swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"

// RegularMaterialBackground fills the background with the standard translucent
// SwiftUI material.
func (v View) RegularMaterialBackground() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		inner, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		material := s.lib.Material().RegularMaterial()
		if material == nil {
			return nil, s.valueError()
		}
		s.Track(material)
		out, err := s.lib.BackgroundIgnoresSafeAreaEdgesGenericParamEdgeSet(inner, material, swiftui.EdgeSetAll)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
