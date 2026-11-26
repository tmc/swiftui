//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// MaxFrame constrains the view's maximum dimensions. A zero dimension
// leaves it unspecified, and [math.Inf](1) allows unlimited growth.
// Negative dimensions return an error during materialization.
func (v View) MaxFrame(maxWidth, maxHeight float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		w, err := frameDim("MaxFrame", maxWidth)
		if err != nil {
			return nil, err
		}
		h, err := frameDim("MaxFrame", maxHeight)
		if err != nil {
			return nil, err
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		align, err := AlignCenter.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.FrameMinWidth(inner, nil, nil, w, nil, nil, h, align)
		if err != nil {
			return nil, fmt.Errorf("swiftui: MaxFrame: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ImageScale selects the SwiftUI symbol scale.
type ImageScale int32

const (
	ImageScaleSmall ImageScale = iota
	ImageScaleMedium
	ImageScaleLarge
)

// ImageScale applies scale to images in the view. An unknown scale uses medium.
func (v View) ImageScale(scale ImageScale) View {
	if scale < ImageScaleSmall || scale > ImageScaleLarge {
		scale = ImageScaleMedium
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ImageScaleImageScale(inner, swiftuibind.ImageScale(scale))
		if err != nil {
			return nil, fmt.Errorf("swiftui: ImageScale: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ControlSize selects the SwiftUI control scale.
type ControlSize int32

const (
	ControlSizeMini ControlSize = iota
	ControlSizeSmall
	ControlSizeRegular
	ControlSizeLarge
	ControlSizeExtraLarge
)

// ControlSize applies size to controls in the view. An unknown size uses regular.
func (v View) ControlSize(size ControlSize) View {
	if size < ControlSizeMini || size > ControlSizeExtraLarge {
		size = ControlSizeRegular
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ControlSizeControlSize(inner, swiftuibind.ControlSize(size))
		if err != nil {
			return nil, fmt.Errorf("swiftui: ControlSize: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// MinFrame constrains the view's minimum dimensions. A nonpositive dimension
// leaves it unspecified.
func (v View) MinFrame(minWidth, minHeight float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		align, err := AlignCenter.materialize(s)
		if err != nil {
			return nil, err
		}
		var w, h *float64
		if minWidth > 0 {
			w = &minWidth
		}
		if minHeight > 0 {
			h = &minHeight
		}
		out, err := s.lib.FrameMinWidth(inner, w, nil, nil, h, nil, nil, align)
		if err != nil {
			return nil, fmt.Errorf("swiftui: MinFrame: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
