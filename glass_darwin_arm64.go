//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Glass describes a Liquid Glass effect. The zero value is regular glass.
type Glass struct {
	variant     GlassVariant
	tint        *Color
	interactive *bool
}

// GlassVariant identifies a Liquid Glass variant.
type GlassVariant int32

const (
	GlassVariantRegular GlassVariant = iota
	GlassVariantClear
	GlassVariantIdentity
)

// GlassRegular returns a regular Liquid Glass effect.
func GlassRegular() Glass { return Glass{} }

// GlassClear returns a clear Liquid Glass effect.
func GlassClear() Glass { return Glass{variant: GlassVariantClear} }

// GlassIdentity returns a Liquid Glass effect with no glass material.
func GlassIdentity() Glass { return Glass{variant: GlassVariantIdentity} }

// Tint returns a copy of g with the specified color.
func (g Glass) Tint(color Color) Glass {
	g.tint = &color
	return g
}

// Interactive returns a copy of g with the specified interactivity.
func (g Glass) Interactive(enabled bool) Glass {
	g.interactive = &enabled
	return g
}

func (g Glass) materialize(s *Scope) (*swiftuibind.Glass, error) {
	var value *swiftuibind.Glass
	kind := s.lib.Glass()
	switch g.variant {
	case GlassVariantClear:
		value = kind.Clear()
	case GlassVariantIdentity:
		value = kind.Identity()
	default:
		value = kind.Regular()
	}
	if value == nil {
		return nil, s.valueError()
	}
	s.Track(value)
	if g.tint != nil {
		color, err := g.tint.materialize(s)
		if err != nil {
			return nil, err
		}
		value = value.Tint(color)
		if value == nil {
			return nil, s.valueError()
		}
		s.Track(value)
	}
	if g.interactive != nil {
		value = value.Interactive(*g.interactive)
		if value == nil {
			return nil, s.valueError()
		}
		s.Track(value)
	}
	return value, nil
}

// GlassEffectTransitionKind describes how a Liquid Glass effect appears and
// disappears.
type GlassEffectTransitionKind int32

const (
	GlassEffectTransitionIdentity GlassEffectTransitionKind = iota
	GlassEffectTransitionMatchedGeometry
	GlassEffectTransitionMaterialize
)

// GlassShape identifies the shape of a Liquid Glass effect.
type GlassShape int32

const (
	GlassShapeDefault GlassShape = iota - 1
	GlassShapeRoundedRectangle
	GlassShapeCapsule
	GlassShapeCircle
)

// GlassEffect applies regular Liquid Glass using SwiftUI's default shape.
func (v View) GlassEffect() View { return v.GlassEffectWith(GlassRegular()) }

// GlassEffectWith applies g using SwiftUI's default glass effect shape.
func (v View) GlassEffectWith(g Glass) View {
	return v.GlassEffectIn(g, GlassShapeDefault, 0)
}

// GlassEffectShape applies regular Liquid Glass using the specified shape.
func (v View) GlassEffectShape(shape GlassShape, cornerRadius float64) View {
	return v.GlassEffectIn(GlassRegular(), shape, cornerRadius)
}

// GlassEffectIn applies g using shape. Only a rounded rectangle uses cornerRadius.
func (v View) GlassEffectIn(g Glass, shape GlassShape, cornerRadius float64) View {
	return glassView(v, "GlassEffect", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		value, err := g.materialize(s)
		if err != nil {
			return nil, err
		}
		var resolved interface {
			swiftuibind.ShapeProtocol
			Close() error
		}
		switch shape {
		case GlassShapeRoundedRectangle:
			resolved = s.lib.RoundedRectangle().NewCornerRadius(cornerRadius, swiftuibind.RoundedCornerStyleContinuous)
		case GlassShapeCapsule:
			resolved = s.lib.Capsule().NewStyle(swiftuibind.RoundedCornerStyleContinuous)
		case GlassShapeCircle:
			resolved = s.lib.Circle().New()
		default:
			resolved = s.lib.DefaultGlassEffectShape().New()
		}
		if resolved.SwiftValue() == nil {
			return nil, s.valueError()
		}
		s.Track(resolved)
		out, err := s.lib.GlassEffect(base, value, resolved)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// GlassEffectTransition sets how the glass effect appears and disappears.
func (v View) GlassEffectTransition(kind GlassEffectTransitionKind) View {
	return glassView(v, "GlassEffectTransition", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		var transition *swiftuibind.GlassEffectTransition
		values := s.lib.GlassEffectTransition()
		switch kind {
		case GlassEffectTransitionMatchedGeometry:
			transition = values.MatchedGeometry()
		case GlassEffectTransitionMaterialize:
			transition = values.Materialize()
		default:
			transition = values.Identity()
		}
		if transition == nil {
			return nil, s.valueError()
		}
		s.Track(transition)
		out, err := s.lib.GlassEffectTransitionGlassEffectTransition(base, transition)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// GlassEffectContainer groups glass effects with SwiftUI's default spacing.
func GlassEffectContainer(content Viewable) View {
	return GlassEffectContainerSpaced(-1, content)
}

// GlassEffectContainerSpaced groups glass effects using the given spacing.
// Negative spacing selects SwiftUI's default.
func GlassEffectContainerSpaced(spacing float64, content Viewable) View {
	var v View
	if content != nil {
		v = content.view()
	}
	var space *float64
	if !(spacing < 0) {
		space = &spacing
	}
	return glassView(v, "GlassEffectContainer", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		out, err := s.lib.GlassEffectContainer().NewSpacingContent(space, swiftuibind.ValueBuilder[*swiftuibind.AnyView]{Fallback: base})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// GlassButtonStyle applies a Liquid Glass button style configured by g.
func (v View) GlassButtonStyle(g Glass) View {
	return glassView(v, "GlassButtonStyle", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		value, err := g.materialize(s)
		if err != nil {
			return nil, err
		}
		style, err := s.lib.GlassButtonStyle().GlassGlass(value)
		if err != nil {
			return nil, err
		}
		s.Track(style)
		out, err := s.lib.ButtonStyle(base, style)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// GlassProminentButtonStyle applies SwiftUI's prominent Liquid Glass style.
func (v View) GlassProminentButtonStyle() View {
	return glassView(v, "GlassProminentButtonStyle", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		style := s.lib.GlassProminentButtonStyle().GlassProminent()
		if style == nil {
			return nil, s.valueError()
		}
		s.Track(style)
		out, err := s.lib.ButtonStyle(base, style)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

func glassView(v View, name string, build func(*Scope, *swiftuibind.AnyView) (swiftuibind.View, error)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		base, err := s.lib.AnyView().New(inner)
		if err != nil {
			return nil, fmt.Errorf("swiftui: %s content: %w", name, err)
		}
		s.Track(base)
		out, err := build(s, base)
		if err != nil {
			return nil, fmt.Errorf("swiftui: %s: %w", name, err)
		}
		return out, nil
	}}
}
