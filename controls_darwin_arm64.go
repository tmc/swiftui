//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// swiftConstant materializes b's current value as a constant SwiftUI.Binding
// tracked by s. Supported Go types are bool, string, integer types, float64,
// and any [swiftuibind.SwiftValue].
func (b Binding[T]) swiftConstant(s *Scope) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("swiftui: Binding.SwiftConstant: nil scope")
	}
	v := b.Get()
	var sv swiftuibind.SwiftValue
	if existing, ok := any(v).(swiftuibind.SwiftValue); ok {
		sv = existing
	} else {
		boxed, err := materializeComparable(s, v)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Binding.SwiftConstant: %w", err)
		}
		sv = boxed
	}
	sb, err := s.lib.Binding().Constant(sv)
	if err != nil {
		return nil, fmt.Errorf("swiftui: Binding.Constant: %w", err)
	}
	s.Track(sb)
	return sb, nil
}

// ProgressView returns an indeterminate SwiftUI ProgressView spinner.
func ProgressView() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		pv, err := s.lib.ProgressViewEmptyViewEmptyView().New()
		if err != nil {
			return nil, fmt.Errorf("swiftui: ProgressView: %w", err)
		}
		s.Track(pv)
		return pv, nil
	}}
}

// ProgressViewTitle returns an indeterminate SwiftUI ProgressView with a text
// label.
func ProgressViewTitle(title string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key := s.lib.LocalizedStringKey().New(title)
		if key == nil {
			return nil, fmt.Errorf("swiftui: ProgressViewTitle key: %w", s.valueError())
		}
		s.Track(key)
		pv, err := s.lib.ProgressViewTextEmptyView().New(key)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ProgressViewTitle: %w", err)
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
	capInsets     EdgeInsets
	resizingMode  ImageResizingMode
	antialiased   *bool
	interpolation *ImageInterpolation
}

// ImageSystem returns an [ImageView] displaying the SF Symbol named systemName.
func ImageSystem(systemName string) ImageView {
	img := ImageView{
		systemName:   systemName,
		resizingMode: ImageResizingModeStretch,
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
	img.capInsets = EdgeInsets{}
	img.resizingMode = ImageResizingModeStretch
	img.View = img.buildView()
	return img
}

// ResizableWith configures img to resize with explicit cap insets and mode.
func (img ImageView) ResizableWith(capInsets EdgeInsets, mode ImageResizingMode) ImageView {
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
func (img ImageView) Interpolation(mode ImageInterpolation) ImageView {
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
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		var cur *swiftuibind.Image
		if varVal != nil {
			v := *varVal
			cur = s.lib.Image().NewSystemNameVariableValue(name, &v)
		} else {
			cur = s.lib.Image().NewSystemName(name)
		}
		if cur == nil {
			return nil, fmt.Errorf("swiftui: ImageSystem: %w", s.valueError())
		}
		s.Track(cur)

		if resizable {
			next := cur.Resizable(capInsets.toBind(), resizingMode.toBind())
			if next == nil {
				return nil, fmt.Errorf("swiftui: Image.Resizable returned nil")
			}
			s.Track(next)
			cur = next
		}
		if antialiased != nil {
			next := cur.Antialiased(*antialiased)
			if next == nil {
				return nil, fmt.Errorf("swiftui: Image.Antialiased returned nil")
			}
			s.Track(next)
			cur = next
		}
		if interpolation != nil {
			next := cur.Interpolation((*interpolation).toBind())
			if next == nil {
				return nil, fmt.Errorf("swiftui: Image.Interpolation returned nil")
			}
			s.Track(next)
			cur = next
		}
		return cur, nil
	}}
}

// Label returns a SwiftUI Label displaying title paired with an SF Symbol icon.
func Label(title, systemImage string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key := s.lib.LocalizedStringKey().New(title)
		if key == nil {
			return nil, fmt.Errorf("swiftui: Label key: %w", s.valueError())
		}
		s.Track(key)
		lbl, err := s.lib.LabelTextImage().NewSystemImage(key, systemImage)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Label: %w", err)
		}
		s.Track(lbl)
		return lbl, nil
	}}
}

// LabelView returns a SwiftUI Label with arbitrary title and icon views,
// preserving both concrete Swift runtime types.
func LabelView(title, icon Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		var tv, iv View
		if title != nil {
			tv = title.view()
		}
		if icon != nil {
			iv = icon.view()
		}
		mt, err := tv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LabelView title: %w", err)
		}
		mi, err := iv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LabelView icon: %w", err)
		}
		lbl, err := s.lib.Label().NewTitleIcon(
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: mt},
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: mi},
		)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LabelView: %w", err)
		}
		s.Track(lbl)
		return lbl, nil
	}}
}

// View returns a [View] that renders c as a solid color fill.
func (c Color) View() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		sc, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Color.View: %w", err)
		}
		return sc, nil
	}}
}

// Opacity returns a copy of c with its opacity multiplied by alpha.
func (c Color) Opacity(alpha float64) Color {
	return Color{build: func(s *Scope) (*swiftuibind.Color, error) {
		base, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Color.Opacity: %w", err)
		}
		out := base.Opacity(alpha)
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// ColorHex returns an opaque sRGB [Color] from a 24-bit 0xRRGGBB value.
func ColorHex(rgb uint32) Color {
	r := float64((rgb>>16)&0xff) / 255
	g := float64((rgb>>8)&0xff) / 255
	b := float64(rgb&0xff) / 255
	return ColorRGB(r, g, b)
}

// ColorRGB returns an opaque sRGB [Color] with components in [0, 1].
func ColorRGB(r, g, b float64) Color {
	return ColorRGBA(r, g, b, 1)
}

// ColorRGBA returns an sRGB [Color] with components and opacity in [0, 1].
func ColorRGBA(r, g, b, a float64) Color {
	return Color{build: func(s *Scope) (*swiftuibind.Color, error) {
		out := s.lib.Color().NewRedGreenBlueOpacity(swiftuibind.ColorRGBColorSpaceSRGB, r, g, b, a)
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
	return Color{build: func(s *Scope) (*swiftuibind.Color, error) {
		out := s.lib.Color().NewHueSaturationBrightnessOpacity(h, sat, brightness, opacity)
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}
