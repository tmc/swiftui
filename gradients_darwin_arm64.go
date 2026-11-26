package swiftui

import (
	"fmt"
	"math"
	"slices"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// UnitPoint locates a point relative to a view's bounds.
// The top-leading corner is (0, 0) and the bottom-trailing corner is (1, 1).
type UnitPoint struct{ X, Y float64 }

// LinearGradient fills a view with colors interpolated from start to end.
func LinearGradient(colors []Color, start, end UnitPoint) View {
	return gradientView(colors, func(s *Scope, gradient *swiftuibind.Gradient) (swiftuibind.View, error) {
		if !start.finite() || !end.finite() {
			return nil, fmt.Errorf("swiftui: invalid linear gradient points")
		}
		view := s.lib.LinearGradient().NewGradientStartPointEndPoint(gradient, start.native(), end.native())
		if view == nil {
			return nil, s.valueError()
		}
		s.Track(view)
		return view, nil
	})
}

// RadialGradient fills a view with colors interpolated between two radii.
func RadialGradient(colors []Color, center UnitPoint, startRadius, endRadius float64) View {
	return gradientView(colors, func(s *Scope, gradient *swiftuibind.Gradient) (swiftuibind.View, error) {
		if !center.finite() || !finiteGradientNumber(startRadius) || !finiteGradientNumber(endRadius) ||
			startRadius < 0 || endRadius < startRadius {
			return nil, fmt.Errorf("swiftui: invalid radial gradient center or radii")
		}
		view := s.lib.RadialGradient().NewGradientCenterStartRadiusEndRadius(gradient, center.native(), startRadius, endRadius)
		if view == nil {
			return nil, s.valueError()
		}
		s.Track(view)
		return view, nil
	})
}

func gradientView(colors []Color, build func(*Scope, *swiftuibind.Gradient) (swiftuibind.View, error)) View {
	colors = slices.Clone(colors)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		values := make([]*swiftuibind.Color, len(colors))
		for i, color := range colors {
			value, err := color.materialize(s)
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
		gradient := s.lib.Gradient().NewColors(values)
		if gradient == nil {
			return nil, s.valueError()
		}
		s.Track(gradient)
		return build(s, gradient)
	}}
}

func (p UnitPoint) native() swiftuibind.UnitPoint {
	return swiftuibind.UnitPoint{X: p.X, Y: p.Y}
}

func (p UnitPoint) finite() bool {
	return finiteGradientNumber(p.X) && finiteGradientNumber(p.Y)
}

func finiteGradientNumber(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}
