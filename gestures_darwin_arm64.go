//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// OnTapGesture attaches an action to perform when v receives a single tap.
func (v View) OnTapGesture(action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func() {}
		}
		out, err := s.lib.OnTapGestureDefault(inner, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnTapGesture: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnTapGestureCount attaches an action to perform when v receives count
// consecutive taps. A count less than 1 returns an error during materialization.
func (v View) OnTapGestureCount(count int, action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if count < 1 {
			return nil, fmt.Errorf("swiftui: OnTapGestureCount: count must be >= 1, got %d", count)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func() {}
		}
		out, err := s.lib.OnTapGesture(inner, count, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnTapGestureCount: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnHover attaches an action called with true when the pointer enters v and
// false when it leaves.
func (v View) OnHover(action func(bool)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func(bool) {}
		}
		out, err := s.lib.OnHover(inner, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnHover: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnDisappear attaches an action to perform when v disappears.
func (v View) OnDisappear(action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func() {}
		}
		out, err := s.lib.OnDisappear(inner, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnDisappear: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
