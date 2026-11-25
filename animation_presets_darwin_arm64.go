//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// EaseInOut returns SwiftUI's standard ease-in-out curve.
func EaseInOut() Animation {
	return animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseInOut(), nil
	})
}

// EaseIn returns SwiftUI's standard ease-in curve.
func EaseIn() Animation {
	return animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseIn(), nil
	})
}

// EaseOut returns SwiftUI's standard ease-out curve.
func EaseOut() Animation {
	return animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().EaseOut(), nil
	})
}

// SpringAnimation returns SwiftUI's standard spring curve.
func SpringAnimation() Animation {
	return animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().SpringDefault()
	})
}

// BouncyAnimation returns SwiftUI's standard bouncy curve.
func BouncyAnimation() Animation {
	return animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
		return s.lib.Animation().BouncyDefault()
	})
}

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
