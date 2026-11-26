//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// RGBA holds the red, green, blue, and alpha components of an sRGB color.
type RGBA struct {
	Red, Green, Blue, Alpha float64
}

// Color returns a SwiftUI [Color] with c's sRGB components and opacity.
func (c RGBA) Color() Color {
	return ColorRGBA(c.Red, c.Green, c.Blue, c.Alpha)
}

// View returns a [View] that renders c as a solid color fill.
func (c RGBA) View() View {
	return c.Color().View()
}

// ColorPicker returns a native SwiftUI color picker that reads and updates
// selection. It allows opacity editing when supportsOpacity is true.
func ColorPicker(title string, selection Binding[RGBA], supportsOpacity bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		lib := s.lib
		raw := lib.SwiftLibrary()
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, err
		}
		build := func() (swiftuibind.SwiftValue, error) {
			c := selection.Get()
			out := lib.Color().NewRedGreenBlueOpacity(swiftuibind.ColorRGBColorSpaceSRGB, c.Red, c.Green, c.Blue, c.Alpha)
			if out == nil {
				return nil, lib.Err()
			}
			return out, nil
		}
		fallback, err := build()
		if err != nil {
			return nil, err
		}
		defer fallback.SwiftValue().Close()
		meta, err := fallback.SwiftType()
		if err != nil {
			return nil, err
		}
		binding, err := lib.Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
			Fallback:   fallback,
			BuildOwned: build,
		}, func(src unsafe.Pointer) error {
			v, err := raw.NewValue(meta, func(dst unsafe.Pointer) error {
				return meta.Copy(dst, src)
			})
			if err != nil {
				return err
			}
			color, err := lib.Color().AdoptSwiftValue(v)
			if err != nil {
				v.Close()
				return err
			}
			defer color.Close()
			converted, err := readPickerColor(lib, color)
			if err != nil {
				return err
			}
			selection.Set(converted)
			return nil
		})
		if err != nil {
			return nil, err
		}
		defer binding.Close()
		owned, err := binding.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		typed, err := lib.BindingColor().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer typed.Close()
		view, err := lib.ColorPickerText().NewSelectionSupportsOpacity(key, typed, supportsOpacity)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

func readPickerColor(lib *swiftuibind.Library, color *swiftuibind.Color) (RGBA, error) {
	native := lib.NSColor().New(color)
	if native == nil {
		return RGBA{}, lib.Err()
	}
	defer native.Close()
	return native.SwiftValue().As(func(ptr unsafe.Pointer) (RGBA, error) {
		id := *(*objc.ID)(ptr)
		space := objc.ID(objc.GetClass("NSColorSpace")).Send(objc.RegisterName("sRGBColorSpace"))
		srgb := id.Send(objc.RegisterName("colorUsingColorSpace:"), space)
		if srgb == 0 {
			return RGBA{}, fmt.Errorf("swiftui: color selection cannot be converted to sRGB")
		}
		return RGBA{
			Red:   objc.Send[float64](srgb, objc.RegisterName("redComponent")),
			Green: objc.Send[float64](srgb, objc.RegisterName("greenComponent")),
			Blue:  objc.Send[float64](srgb, objc.RegisterName("blueComponent")),
			Alpha: objc.Send[float64](srgb, objc.RegisterName("alphaComponent")),
		}, nil
	})
}
