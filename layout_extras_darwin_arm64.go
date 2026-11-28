//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// AspectRatio constrains v's dimensions to the specified aspect ratio using mode.
// A ratio of 0 preserves v's intrinsic aspect ratio; negative, NaN, or infinite
// ratios return an error during materialization.
func (v View) AspectRatio(ratio float64, mode ContentMode) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio < 0 {
			return nil, fmt.Errorf("swiftui: AspectRatio: invalid ratio %g", ratio)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var r *float64
		if ratio > 0 {
			val := ratio
			r = &val
		}
		out, err := s.lib.AspectRatioContentMode(inner, r, mode.toBind())
		if err != nil {
			return nil, fmt.Errorf("swiftui: AspectRatio: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// LayoutPriority sets the priority by which a parent layout apportions space to v.
// NaN or infinite priorities return an error during materialization.
func (v View) LayoutPriority(priority float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(priority) || math.IsInf(priority, 0) {
			return nil, fmt.Errorf("swiftui: LayoutPriority: invalid priority %g", priority)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.LayoutPriority(inner, priority)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LayoutPriority: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Mask masks v using the alpha channel of mask centered with [AlignCenter].
func (v View) Mask(mask Viewable) View {
	return v.MaskAligned(mask, AlignCenter)
}

// MaskAligned masks v using the alpha channel of mask positioned with align.
func (v View) MaskAligned(mask Viewable, align Alignment) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var mv View
		if mask != nil {
			mv = mask.view()
		}
		mm, err := mv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Mask: %w", err)
		}
		sa, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Mask alignment: %w", err)
		}
		out, err := s.lib.MaskAlignment(inner, sa, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: mm})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Mask: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ClipRoundedRect clips v to a continuous rounded rectangle with the given
// corner radius in points. Negative, NaN, or infinite radii return an error
// during materialization.
func (v View) ClipRoundedRect(radius float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(radius) || math.IsInf(radius, 0) || radius < 0 {
			return nil, fmt.Errorf("swiftui: ClipRoundedRect: invalid radius %g", radius)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		shape := s.lib.RoundedRectangle().NewCornerRadius(radius, swiftuibind.RoundedCornerStyleContinuous)
		if shape == nil {
			return nil, fmt.Errorf("swiftui: ClipRoundedRect shape: %w", s.valueError())
		}
		s.Track(shape)
		out, err := s.lib.ClipShape(inner, shape, swiftuibind.FillStyle{IsAntialiased: true})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ClipRoundedRect: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ContentShapeRectangle sets the hit-testing and interaction shape of v to its
// bounding rectangle.
func (v View) ContentShapeRectangle() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		rect := s.lib.Rectangle().New()
		if rect == nil {
			return nil, fmt.Errorf("swiftui: ContentShapeRectangle shape: %w", s.valueError())
		}
		s.Track(rect)
		out, err := s.lib.ContentShapeDefault(inner, rect)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ContentShapeRectangle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ScaleEffectAt scales v uniformly by scale around anchor.
// Non-finite scale or anchor coordinates return an error during materialization.
func (v View) ScaleEffectAt(scale float64, anchor UnitPoint) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(scale) || math.IsInf(scale, 0) || !anchor.finite() {
			return nil, fmt.Errorf("swiftui: ScaleEffectAt: non-finite scale or anchor")
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ScaleEffectAnchorFloat64UnitPoint(inner, scale, anchor.native())
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScaleEffectAt: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
