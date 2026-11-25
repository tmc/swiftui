//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"sync"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// DynamicView builds content from the current state. The containing Host
// subscribes when it renders the view and unsubscribes on close. Updates
// to the state preserve the identity of structurally unchanged content.
func DynamicView[T any, V Viewable](state *State[T], build func(T) V) View {
	return dynamicView(state, build, func(v View, _ T) View { return v })
}

// Transition selects the insertion and removal effects of an animated view.
type Transition uint8

const (
	TransitionSlide Transition = iota
	TransitionOpacity
	TransitionMove
	TransitionScale
	TransitionPush
)

// AnimatedDynamicView resets the content's SwiftUI identity when the state
// changes. It applies transition within the enclosing SwiftUI transaction.
func AnimatedDynamicView[T comparable, V Viewable](state *State[T], transition Transition, build func(T) V) View {
	var mu sync.Mutex
	var last T
	var identity uint64
	return dynamicView(state, build, func(v View, key T) View {
		mu.Lock()
		if key != last {
			last = key
			identity++
		}
		id := identity
		mu.Unlock()
		return applyDynamicTransition(v.ID(id), transition)
	})
}

// AnimatedDynamicViewByValue applies transition using the state value as
// the SwiftUI identity. A previously seen value reuses its original key.
func AnimatedDynamicViewByValue[T int | float64, V Viewable](state *State[T], transition Transition, build func(T) V) View {
	return dynamicView(state, build, func(v View, key T) View {
		return applyDynamicTransition(v.ID(key), transition)
	})
}

func dynamicView[T any, V Viewable](state *State[T], build func(T) V, decorate func(View, T) View) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if state == nil || build == nil {
			return nil, fmt.Errorf("swiftui: dynamic view requires a state and builder")
		}
		value := state.Get()
		var content View
		if child := Viewable(build(value)); child != nil {
			content = child.view()
		}
		return decorate(content, value).materialize(s)
	}}
}

func applyDynamicTransition(v View, transition Transition) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		t, err := materializeDynamicTransition(s, transition)
		if err != nil {
			return nil, fmt.Errorf("swiftui: dynamic transition: %w", err)
		}
		out, err := s.lib.Transition(inner, t)
		if err != nil {
			return nil, fmt.Errorf("swiftui: dynamic transition: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func materializeDynamicTransition(s *Scope, transition Transition) (*swiftuibind.AnyTransition, error) {
	typeOfTransition := s.lib.AnyTransition()
	var t *swiftuibind.AnyTransition
	var err error
	switch transition {
	case TransitionOpacity:
		t = typeOfTransition.Opacity()
	case TransitionMove:
		insertion, err := typeOfTransition.Move(swiftuibind.EdgeTrailing)
		if err != nil {
			return nil, err
		}
		s.Track(insertion)
		removal, err := typeOfTransition.Move(swiftuibind.EdgeLeading)
		if err != nil {
			return nil, err
		}
		s.Track(removal)
		t, err := typeOfTransition.Asymmetric(insertion, removal)
		if err == nil {
			s.Track(t)
		}
		return t, err
	case TransitionScale:
		scale := typeOfTransition.Scale()
		if scale == nil {
			return nil, fmt.Errorf("scale unavailable")
		}
		s.Track(scale)
		opacity := typeOfTransition.Opacity()
		if opacity == nil {
			return nil, fmt.Errorf("opacity unavailable")
		}
		s.Track(opacity)
		t = scale.Combined(opacity)
	case TransitionPush:
		t, err = typeOfTransition.Push(swiftuibind.EdgeTrailing)
	default:
		t = typeOfTransition.Slide()
	}
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("transition unavailable")
	}
	s.Track(t)
	return t, nil
}
