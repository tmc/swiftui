//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ScrollContentBackgroundHidden hides the default system background behind
// scrollable views such as List, Form, and TextEditor within v.
func (v View) ScrollContentBackgroundHidden() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ScrollContentBackground(inner, swiftuibind.VisibilityHidden)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollContentBackgroundHidden: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// DefaultScrollAnchor sets the initial scroll alignment anchor for scrollable
// views within v.
func (v View) DefaultScrollAnchor(anchor UnitPoint) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if !anchor.finite() {
			return nil, fmt.Errorf("swiftui: DefaultScrollAnchor: anchor coordinates must be finite")
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		pt := anchor.native()
		out, err := s.lib.DefaultScrollAnchor(inner, &pt)
		if err != nil {
			return nil, fmt.Errorf("swiftui: DefaultScrollAnchor: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ScrollTargetBehavior selects how a scrollable view aligns its scroll target.
type ScrollTargetBehavior uint8

const (
	ScrollTargetBehaviorViewAligned ScrollTargetBehavior = iota
	ScrollTargetBehaviorViewAlignedAlways
	ScrollTargetBehaviorViewAlignedAlwaysByOne
	ScrollTargetBehaviorViewAlignedAlwaysByFew
	ScrollTargetBehaviorViewAlignedNever
	ScrollTargetBehaviorPaging
)

// String returns a descriptive name for b.
func (b ScrollTargetBehavior) String() string {
	switch b {
	case ScrollTargetBehaviorViewAligned:
		return "viewAligned"
	case ScrollTargetBehaviorViewAlignedAlways:
		return "viewAlignedAlways"
	case ScrollTargetBehaviorViewAlignedAlwaysByOne:
		return "viewAlignedAlwaysByOne"
	case ScrollTargetBehaviorViewAlignedAlwaysByFew:
		return "viewAlignedAlwaysByFew"
	case ScrollTargetBehaviorViewAlignedNever:
		return "viewAlignedNever"
	case ScrollTargetBehaviorPaging:
		return "paging"
	default:
		return fmt.Sprintf("ScrollTargetBehavior(%d)", uint8(b))
	}
}

// ScrollTargetBehavior sets the scroll target snapping behavior for scrollable
// views within v. An unknown behavior uses [ScrollTargetBehaviorViewAligned].
func (v View) ScrollTargetBehavior(behavior ScrollTargetBehavior) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		nativeBehavior, err := materializeScrollTargetBehavior(s, behavior)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollTargetBehavior: %w", err)
		}
		out, err := s.lib.ScrollTargetBehavior(inner, nativeBehavior)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollTargetBehavior: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func materializeScrollTargetBehavior(s *Scope, behavior ScrollTargetBehavior) (swiftuibind.ScrollTargetBehaviorProtocol, error) {
	if behavior == ScrollTargetBehaviorPaging {
		const symbol = "$s7SwiftUI26PagingScrollTargetBehaviorV"
		val, err := inputModifierPreset(s, symbol, symbol+"ACycfC")
		if err != nil {
			return nil, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	}
	limits := s.lib.ViewAlignedScrollTargetBehaviorLimitBehavior()
	var limit *swiftuibind.ViewAlignedScrollTargetBehaviorLimitBehavior
	switch behavior {
	case ScrollTargetBehaviorViewAlignedAlways:
		limit = limits.Always()
	case ScrollTargetBehaviorViewAlignedAlwaysByOne:
		limit = limits.AlwaysByOne()
	case ScrollTargetBehaviorViewAlignedAlwaysByFew:
		limit = limits.AlwaysByFew()
	case ScrollTargetBehaviorViewAlignedNever:
		limit = limits.Never()
	default:
		limit = limits.Automatic()
	}
	if limit == nil {
		return nil, s.valueError()
	}
	s.Track(limit)
	b := s.lib.ViewAlignedScrollTargetBehavior().ViewAlignedLimitBehavior(limit)
	if b == nil {
		return nil, s.valueError()
	}
	s.Track(b)
	return b, nil
}

// ScrollTargetLayout marks the outermost layout in v as a scroll target layout
// for view-aligned scrolling.
func (v View) ScrollTargetLayout(enabled bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ScrollTargetLayout(inner, enabled)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollTargetLayout: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Focusable specifies whether v can receive keyboard focus.
func (v View) Focusable(enabled bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Focusable(inner, enabled)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Focusable: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// FocusSection declares v as a focus navigation section.
func (v View) FocusSection() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.FocusSection(inner)
		if err != nil {
			return nil, fmt.Errorf("swiftui: FocusSection: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// FocusScopeID creates a focus scope associated with ns so descendant views
// can coordinate default focus via [View.PrefersDefaultFocus].
func (v View) FocusScopeID(ns *Namespace) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if ns == nil {
			return nil, fmt.Errorf("swiftui: FocusScopeID: %w", swiftgo.ErrClosed)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns.mu.Lock()
		defer ns.mu.Unlock()
		nsID, err := ns.id(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: FocusScopeID: %w", err)
		}
		out, err := s.lib.FocusScope(inner, nsID)
		if err != nil {
			return nil, fmt.Errorf("swiftui: FocusScopeID: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// PrefersDefaultFocus marks whether v prefers to receive default focus. When
// ns is non-nil, the preference applies within that focus scope; otherwise it
// applies to the enclosing default focus context.
func (v View) PrefersDefaultFocus(prefers bool, ns *Namespace) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		if ns == nil {
			out, err := s.lib.PrefersDefaultFocus(inner, prefers)
			if err != nil {
				return nil, fmt.Errorf("swiftui: PrefersDefaultFocus: %w", err)
			}
			s.Track(out)
			return out, nil
		}
		ns.mu.Lock()
		defer ns.mu.Unlock()
		nsID, err := ns.id(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: PrefersDefaultFocus: %w", err)
		}
		out, err := s.lib.PrefersDefaultFocusIn(inner, prefers, nsID)
		if err != nil {
			return nil, fmt.Errorf("swiftui: PrefersDefaultFocus: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
