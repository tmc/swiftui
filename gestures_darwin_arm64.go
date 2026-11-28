//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// OnTapGesture attaches an action to perform when v receives a single tap.
// A nil action leaves v unchanged.
func (v View) OnTapGesture(action func()) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OnTapGestureDefault(inner, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnTapGesture: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnTapGestureCount attaches an action to perform when v receives count
// consecutive taps. A count less than 1 returns an error during
// materialization; otherwise a nil action leaves v unchanged.
func (v View) OnTapGestureCount(count int, action func()) View {
	if count < 1 {
		return View{build: func(*Scope) (swiftuibind.View, error) {
			return nil, fmt.Errorf("swiftui: OnTapGestureCount: count must be >= 1, got %d", count)
		}}
	}
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OnTapGesture(inner, count, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnTapGestureCount: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnHover attaches an action called with true when the pointer enters v and
// false when it leaves. A nil action leaves v unchanged.
func (v View) OnHover(action func(bool)) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OnHover(inner, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnHover: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnDisappear attaches an action to perform when v disappears.
// A nil action leaves v unchanged.
func (v View) OnDisappear(action func()) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OnDisappear(inner, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnDisappear: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
