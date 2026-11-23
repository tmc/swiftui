//go:build darwin && arm64

package pure

import (
	"fmt"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// SwiftConstant materializes b's current value as a constant SwiftUI.Binding
// tracked by s. Supported Go types are bool, string, integer types, float64,
// and any [swiftui.SwiftValue].
func (b Binding[T]) SwiftConstant(s *Scope) (*swiftui.Binding[swiftui.SwiftValue], error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("ui: Binding.SwiftConstant: nil scope")
	}
	v := b.Get()
	var sv swiftui.SwiftValue
	if existing, ok := any(v).(swiftui.SwiftValue); ok {
		sv = existing
	} else {
		boxed, err := materializeComparable(s, v)
		if err != nil {
			return nil, fmt.Errorf("ui: Binding.SwiftConstant: %w", err)
		}
		sv = boxed
	}
	sb, err := s.lib.Binding().Constant(sv)
	if err != nil {
		return nil, fmt.Errorf("ui: Binding.Constant: %w", err)
	}
	s.Track(sb)
	return sb, nil
}

// ProgressView returns an indeterminate SwiftUI ProgressView spinner.
func ProgressView() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		pv, err := s.lib.ProgressViewEmptyViewEmptyView().New()
		if err != nil {
			return nil, fmt.Errorf("ui: ProgressView: %w", err)
		}
		s.Track(pv)
		return pv, nil
	}}
}

// ProgressViewTitle returns an indeterminate SwiftUI ProgressView with a text
// label.
func ProgressViewTitle(title string) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		key := s.lib.LocalizedStringKey().New(title)
		if key == nil {
			return nil, fmt.Errorf("ui: ProgressViewTitle key: %w", s.valueError())
		}
		s.Track(key)
		pv, err := s.lib.ProgressViewTextEmptyView().New(key)
		if err != nil {
			return nil, fmt.Errorf("ui: ProgressViewTitle: %w", err)
		}
		s.Track(pv)
		return pv, nil
	}}
}

// ImageView is an SF Symbol [swiftui.Image] builder that embeds [View] so both
// image-specific configuration ([ImageView.Resizable], [ImageView.Antialiased],
// [ImageView.Interpolation], [ImageView.VariableValue]) and standard [View]
// modifiers chain seamlessly.
type ImageView struct {
	View
	systemName    string
	variableValue *float64
	resizable     bool
	capInsets     swiftui.EdgeInsets
	resizingMode  swiftui.ImageResizingMode
	antialiased   *bool
	interpolation *swiftui.ImageInterpolation
}

// ImageSystem returns an [ImageView] displaying the SF Symbol named systemName.
func ImageSystem(systemName string) ImageView {
	img := ImageView{
		systemName:   systemName,
		resizingMode: swiftui.ImageResizingModeStretch,
	}
	img.View = img.buildView()
	return img
}

// VariableValue sets the variable symbol value (0.0 to 1.0) on img.
func (img ImageView) VariableValue(v float64) ImageView {
	val := v
	img.variableValue = &val
	img.View = img.buildView()
	return img
}

// Resizable configures img to resize to fit its space using stretch mode.
func (img ImageView) Resizable() ImageView {
	img.resizable = true
	img.capInsets = swiftui.EdgeInsets{}
	img.resizingMode = swiftui.ImageResizingModeStretch
	img.View = img.buildView()
	return img
}

// ResizableWith configures img to resize with explicit cap insets and mode.
func (img ImageView) ResizableWith(capInsets swiftui.EdgeInsets, mode swiftui.ImageResizingMode) ImageView {
	img.resizable = true
	img.capInsets = capInsets
	img.resizingMode = mode
	img.View = img.buildView()
	return img
}

// Antialiased specifies whether SwiftUI applies antialiasing when rendering img.
func (img ImageView) Antialiased(enabled bool) ImageView {
	e := enabled
	img.antialiased = &e
	img.View = img.buildView()
	return img
}

// Interpolation sets the interpolation quality used when resizing img.
func (img ImageView) Interpolation(mode swiftui.ImageInterpolation) ImageView {
	m := mode
	img.interpolation = &m
	img.View = img.buildView()
	return img
}

func (img ImageView) buildView() View {
	name := img.systemName
	varVal := img.variableValue
	resizable := img.resizable
	capInsets := img.capInsets
	resizingMode := img.resizingMode
	antialiased := img.antialiased
	interpolation := img.interpolation
	return View{build: func(s *Scope) (swiftui.View, error) {
		var cur *swiftui.Image
		if varVal != nil {
			v := *varVal
			cur = s.lib.Image().NewSystemNameVariableValue(name, &v)
		} else {
			cur = s.lib.Image().NewSystemName(name)
		}
		if cur == nil {
			return nil, fmt.Errorf("ui: ImageSystem: %w", s.valueError())
		}
		s.Track(cur)

		if resizable {
			next := cur.Resizable(capInsets, resizingMode)
			if next == nil {
				return nil, fmt.Errorf("ui: Image.Resizable returned nil")
			}
			s.Track(next)
			cur = next
		}
		if antialiased != nil {
			next := cur.Antialiased(*antialiased)
			if next == nil {
				return nil, fmt.Errorf("ui: Image.Antialiased returned nil")
			}
			s.Track(next)
			cur = next
		}
		if interpolation != nil {
			next := cur.Interpolation(*interpolation)
			if next == nil {
				return nil, fmt.Errorf("ui: Image.Interpolation returned nil")
			}
			s.Track(next)
			cur = next
		}
		return cur, nil
	}}
}

// Label returns a SwiftUI Label displaying title paired with an SF Symbol icon.
func Label(title, systemImage string) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		key := s.lib.LocalizedStringKey().New(title)
		if key == nil {
			return nil, fmt.Errorf("ui: Label key: %w", s.valueError())
		}
		s.Track(key)
		lbl, err := s.lib.LabelTextImage().NewSystemImage(key, systemImage)
		if err != nil {
			return nil, fmt.Errorf("ui: Label: %w", err)
		}
		s.Track(lbl)
		return lbl, nil
	}}
}

// LabelView returns a SwiftUI Label with arbitrary title and icon views,
// preserving both concrete Swift runtime types.
func LabelView(title, icon Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		var tv, iv View
		if title != nil {
			tv = title.view()
		}
		if icon != nil {
			iv = icon.view()
		}
		mt, err := tv.Materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: LabelView title: %w", err)
		}
		mi, err := iv.Materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: LabelView icon: %w", err)
		}
		lbl, err := s.lib.Label().NewTitleIcon(
			swiftui.ValueBuilder[swiftui.View]{Fallback: mt},
			swiftui.ValueBuilder[swiftui.View]{Fallback: mi},
		)
		if err != nil {
			return nil, fmt.Errorf("ui: LabelView: %w", err)
		}
		s.Track(lbl)
		return lbl, nil
	}}
}

// View returns a [View] that renders c as a solid color fill.
func (c Color) View() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		sc, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: Color.View: %w", err)
		}
		return sc, nil
	}}
}

// ColorRGB returns an opaque sRGB [Color] with components in [0, 1].
func ColorRGB(r, g, b float64) Color {
	return ColorRGBA(r, g, b, 1)
}

// ColorRGBA returns an sRGB [Color] with components and opacity in [0, 1].
func ColorRGBA(r, g, b, a float64) Color {
	return Color{build: func(s *Scope) (*swiftui.Color, error) {
		out := s.lib.Color().NewRedGreenBlueOpacity(swiftui.ColorRGBColorSpaceSRGB, r, g, b, a)
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// ColorHSB returns an opaque HSB [Color] with components in [0, 1].
func ColorHSB(h, sat, brightness float64) Color {
	return ColorHSBA(h, sat, brightness, 1)
}

// ColorHSBA returns an HSB [Color] with components and opacity in [0, 1].
func ColorHSBA(h, sat, brightness, opacity float64) Color {
	return Color{build: func(s *Scope) (*swiftui.Color, error) {
		out := s.lib.Color().NewHueSaturationBrightnessOpacity(h, sat, brightness, opacity)
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}
