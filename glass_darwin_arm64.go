//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Glass describes a Liquid Glass effect. The zero value is regular glass.
// Requires macOS 26.
type Glass struct {
	variant      GlassVariant
	tint         *Color
	interactive  *bool
	shape        *GlassShape
	cornerRadius float64
}

// GlassVariant identifies a Liquid Glass variant.
type GlassVariant int32

const (
	GlassVariantRegular GlassVariant = iota
	GlassVariantClear
	GlassVariantIdentity
)

// GlassRegular returns a regular Liquid Glass effect. Requires macOS 26.
func GlassRegular() Glass { return Glass{} }

// GlassClear returns a clear Liquid Glass effect. Requires macOS 26.
func GlassClear() Glass { return Glass{variant: GlassVariantClear} }

// GlassIdentity returns a Liquid Glass effect with no glass material. Requires macOS 26.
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

// Shape returns a copy of g with the specified glass effect shape.
// Only [GlassShapeRoundedRectangle] uses cornerRadius.
func (g Glass) Shape(shape GlassShape, cornerRadius float64) Glass {
	g.shape = &shape
	g.cornerRadius = cornerRadius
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

// GlassEffectTransition describes how a Liquid Glass effect appears and
// disappears. Requires macOS 26.
type GlassEffectTransition uint8

const (
	GlassEffectTransitionIdentity GlassEffectTransition = iota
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
// Requires macOS 26.
func (v View) GlassEffect() View { return v.GlassEffectWith(GlassRegular()) }

// GlassEffectWith applies g using its configured shape or SwiftUI's default
// glass effect shape. Requires macOS 26.
func (v View) GlassEffectWith(g Glass) View {
	shape := GlassShapeDefault
	cornerRadius := 0.0
	if g.shape != nil {
		shape = *g.shape
		cornerRadius = g.cornerRadius
	}
	return v.GlassEffectIn(g, shape, cornerRadius)
}

// GlassEffectShape applies regular Liquid Glass using the specified shape.
// Requires macOS 26.
func (v View) GlassEffectShape(shape GlassShape, cornerRadius float64) View {
	return v.GlassEffectIn(GlassRegular(), shape, cornerRadius)
}

// GlassEffectIn applies g using shape. Only a rounded rectangle uses cornerRadius.
// Requires macOS 26.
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
// Requires macOS 26.
func (v View) GlassEffectTransition(transition GlassEffectTransition) View {
	return glassView(v, "GlassEffectTransition", func(s *Scope, base *swiftuibind.AnyView) (swiftuibind.View, error) {
		var resolved *swiftuibind.GlassEffectTransition
		values := s.lib.GlassEffectTransition()
		switch transition {
		case GlassEffectTransitionMatchedGeometry:
			resolved = values.MatchedGeometry()
		case GlassEffectTransitionMaterialize:
			resolved = values.Materialize()
		default:
			resolved = values.Identity()
		}
		if resolved == nil {
			return nil, s.valueError()
		}
		s.Track(resolved)
		out, err := s.lib.GlassEffectTransitionGlassEffectTransition(base, resolved)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// GlassEffectContainer groups glass effects with SwiftUI's default spacing.
// Requires macOS 26.
func GlassEffectContainer(content Viewable) View {
	return GlassEffectContainerSpaced(-1, content)
}

// GlassEffectContainerSpaced groups glass effects using the given spacing.
// Negative spacing selects SwiftUI's default. Requires macOS 26.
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
// Requires macOS 26.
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
// Requires macOS 26.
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
		if !Available(FeatureLiquidGlass) {
			return nil, fmt.Errorf("swiftui: %s: %w", name, ErrUnavailable)
		}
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
