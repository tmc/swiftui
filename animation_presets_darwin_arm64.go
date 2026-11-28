//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// Standard SwiftUI animation presets.
var (
	// AnimationDefault is SwiftUI's default animation curve.
	AnimationDefault = Animation{}
	// AnimationNone disables animations when passed to [View.AnimationValue] or [WithAnimation].
	AnimationNone = Animation{build: func(*Scope) (*swiftuibind.Animation, error) {
		return nil, nil
	}}
	// AnimationEaseInOut is SwiftUI's standard ease-in-out curve.
	AnimationEaseInOut = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseInOut(), nil
	})
	// AnimationEaseIn is SwiftUI's standard ease-in curve.
	AnimationEaseIn = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseIn(), nil
	})
	// AnimationEaseOut is SwiftUI's standard ease-out curve.
	AnimationEaseOut = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseOut(), nil
	})
	// AnimationSpring is SwiftUI's standard spring curve.
	AnimationSpring = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().SpringDefault()
	})
	// AnimationBouncy is SwiftUI's standard bouncy curve.
	AnimationBouncy = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().BouncyDefault()
	})
	// AnimationInteractiveSpring is SwiftUI's default interactive spring animation curve.
	AnimationInteractiveSpring = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().InteractiveSpringDefault()
	})
)

func animationPreset(build func(*Scope) (*swiftuibind.Animation, error)) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		value, err := build(s)
		if err != nil {
			return nil, err
		}
		if value == nil {
			return nil, s.valueError()
		}
		s.Track(value)
		return value, nil
	}}
}

// MonospacedDigit gives digits equal width without changing the font's
// remaining glyphs.
func (v View) MonospacedDigit() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.MonospacedDigit(inner)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
