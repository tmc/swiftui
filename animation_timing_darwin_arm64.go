//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// AnimationInteractiveSpring is SwiftUI's default interactive spring animation curve.
var AnimationInteractiveSpring = animationPreset(func(s *Scope) (*swiftuibind.Animation, error) {
	return s.lib.Animation().InteractiveSpringDefault()
})

// InteractiveSpring returns a spring [Animation] tuned for interactive gestures
// with the given response, damping fraction, and blend duration (in seconds).
func InteractiveSpring(response, dampingFraction, blendDuration float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		if !(response > 0) || math.IsInf(response, 0) ||
			dampingFraction < 0 || math.IsNaN(dampingFraction) || math.IsInf(dampingFraction, 0) ||
			blendDuration < 0 || math.IsNaN(blendDuration) || math.IsInf(blendDuration, 0) {
			return nil, fmt.Errorf("swiftui: InteractiveSpring: invalid parameters response=%g dampingFraction=%g blendDuration=%g", response, dampingFraction, blendDuration)
		}
		anim, err := s.lib.Animation().InteractiveSpring(response, dampingFraction, blendDuration)
		if err != nil {
			return nil, fmt.Errorf("swiftui: InteractiveSpring: %w", err)
		}
		s.Track(anim)
		return anim, nil
	}}
}

// Delay returns an [Animation] that delays the start of a by seconds.
// If a is [AnimationNone], Delay returns [AnimationNone].
func (a Animation) Delay(seconds float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		if seconds < 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
			return nil, fmt.Errorf("swiftui: Animation.Delay: invalid delay %g", seconds)
		}
		base, err := a.materialize(s)
		if err != nil {
			return nil, err
		}
		if base == nil {
			return nil, nil
		}
		out := base.Delay(seconds)
		if out == nil {
			return nil, fmt.Errorf("swiftui: Animation.Delay: %w", s.valueError())
		}
		s.Track(out)
		return out, nil
	}}
}

// Speed returns an [Animation] that scales the playback speed of a by speed.
// If a is [AnimationNone], Speed returns [AnimationNone].
func (a Animation) Speed(speed float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		if !(speed > 0) || math.IsInf(speed, 0) {
			return nil, fmt.Errorf("swiftui: Animation.Speed: invalid speed %g", speed)
		}
		base, err := a.materialize(s)
		if err != nil {
			return nil, err
		}
		if base == nil {
			return nil, nil
		}
		out := base.Speed(speed)
		if out == nil {
			return nil, fmt.Errorf("swiftui: Animation.Speed: %w", s.valueError())
		}
		s.Track(out)
		return out, nil
	}}
}

// RepeatCount returns an [Animation] that repeats a count times.
// If a is [AnimationNone], RepeatCount returns [AnimationNone].
func (a Animation) RepeatCount(count int, autoreverses bool) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		if count < 0 {
			return nil, fmt.Errorf("swiftui: Animation.RepeatCount: negative count %d", count)
		}
		base, err := a.materialize(s)
		if err != nil {
			return nil, err
		}
		if base == nil {
			return nil, nil
		}
		out := base.RepeatCount(count, autoreverses)
		if out == nil {
			return nil, fmt.Errorf("swiftui: Animation.RepeatCount: %w", s.valueError())
		}
		s.Track(out)
		return out, nil
	}}
}

// RepeatForever returns an [Animation] that repeats a indefinitely.
// If a is [AnimationNone], RepeatForever returns [AnimationNone].
func (a Animation) RepeatForever(autoreverses bool) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		base, err := a.materialize(s)
		if err != nil {
			return nil, err
		}
		if base == nil {
			return nil, nil
		}
		out := base.RepeatForever(autoreverses)
		if out == nil {
			return nil, fmt.Errorf("swiftui: Animation.RepeatForever: %w", s.valueError())
		}
		s.Track(out)
		return out, nil
	}}
}
