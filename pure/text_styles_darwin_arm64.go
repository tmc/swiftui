//go:build darwin && arm64

package pure

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftcall"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Weight selects a SwiftUI font weight.
type Weight int32

const (
	WeightUltraLight Weight = iota
	WeightThin
	WeightLight
	WeightRegular
	WeightMedium
	WeightSemibold
	WeightBold
	WeightHeavy
	WeightBlack
)

// FontWeight applies weight to text in the view. An unknown weight uses regular.
func (v View) FontWeight(weight Weight) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		inner, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		value := fontWeight(s.lib.FontWeight(), weight)
		if value == nil {
			return nil, s.valueError()
		}
		s.Track(value)
		out, err := s.lib.FontWeightFontWeight(inner, value)
		if err != nil {
			return nil, fmt.Errorf("ui: font weight: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func fontWeight(weights swiftui.FontWeightType, weight Weight) *swiftui.FontWeight {
	switch weight {
	case WeightUltraLight:
		return weights.UltraLight()
	case WeightThin:
		return weights.Thin()
	case WeightLight:
		return weights.Light()
	case WeightMedium:
		return weights.Medium()
	case WeightSemibold:
		return weights.Semibold()
	case WeightBold:
		return weights.Bold()
	case WeightHeavy:
		return weights.Heavy()
	case WeightBlack:
		return weights.Black()
	default:
		return weights.Regular()
	}
}

// ButtonStyleKind selects one of SwiftUI's standard primitive button styles.
type ButtonStyleKind int32

const (
	ButtonStyleAutomatic ButtonStyleKind = iota
	ButtonStyleBordered
	ButtonStyleBorderedProminent
	ButtonStyleBorderless
	ButtonStylePlain
)

// ButtonStyle applies the native style to buttons within the view. An
// unknown style uses SwiftUI's automatic style.
func (v View) ButtonStyle(style ButtonStyleKind) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		base, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		spec := buttonStyleSymbol(style)
		lib := s.lib.SwiftLibrary()
		typ, err := lib.TypeByAccessor(spec + "Ma")
		if err != nil {
			return nil, err
		}
		// The compiler calls each native constructor with indirect result.
		call, err := lib.Bind(swiftcall.Plan{Symbol: spec + "ACycfC", IndirectResult: true})
		if err != nil {
			return nil, err
		}
		value, err := lib.NewValue(typ, func(p unsafe.Pointer) error {
			_, err := call.Execute(0, uintptr(p), nil)
			return err
		})
		if err != nil {
			return nil, err
		}
		s.Track(value)
		out, err := s.lib.ButtonStyle(base, swiftValue{value})
		if err != nil {
			return nil, fmt.Errorf("ui: button style: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func buttonStyleSymbol(style ButtonStyleKind) string {
	switch style {
	case ButtonStyleBordered:
		return "$s7SwiftUI19BorderedButtonStyleV"
	case ButtonStyleBorderedProminent:
		return "$s7SwiftUI28BorderedProminentButtonStyleV"
	case ButtonStyleBorderless:
		return "$s7SwiftUI21BorderlessButtonStyleV"
	case ButtonStylePlain:
		return "$s7SwiftUI16PlainButtonStyleV"
	default:
		return "$s7SwiftUI18DefaultButtonStyleV"
	}
}

// BackgroundStyle applies a native SwiftUI background. Accepted names are
// regularMaterial, thinMaterial, ultraThinMaterial, thickMaterial, bar,
// separator, windowBackground, controlBackground and textBackground.
// An unknown name uses the system background.
func (v View) BackgroundStyle(name string) View {
	name, _, _ = strings.Cut(name, "\x00")
	return View{build: func(s *Scope) (swiftui.View, error) {
		inner, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		style, err := backgroundStyle(s, name)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.BackgroundIgnoresSafeAreaEdgesGenericParamEdgeSet(inner, style, swiftui.EdgeSetAll)
		if err != nil {
			return nil, fmt.Errorf("ui: background style: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func backgroundStyle(s *Scope, name string) (swiftui.ShapeStyle, error) {
	materials := s.lib.Material()
	var material *swiftui.Material
	switch name {
	case "regularMaterial":
		material = materials.Regular()
	case "thinMaterial":
		material = materials.Thin()
	case "ultraThinMaterial":
		material = materials.UltraThin()
	case "thickMaterial":
		material = materials.Thick()
	case "bar":
		material = materials.Bar()
	case "separator", "windowBackground", "controlBackground", "textBackground":
		return appKitBackgroundColor(s, name+"Color")
	default:
		lib := s.lib.SwiftLibrary()
		typ, err := lib.TypeByAccessor("$s7SwiftUI15BackgroundStyleVMa")
		if err != nil {
			return nil, err
		}
		// SIL constructs the fallback as an empty BackgroundStyle struct.
		if layout := typ.Layout(); layout.Size != 0 || !layout.Trivial {
			return nil, fmt.Errorf("ui: unexpected native BackgroundStyle layout")
		}
		value, err := lib.NewValue(typ, func(unsafe.Pointer) error { return nil })
		if err != nil {
			return nil, err
		}
		s.Track(value)
		return swiftValue{value}, nil
	}
	if material == nil {
		return nil, s.valueError()
	}
	s.Track(material)
	return material, nil
}

func appKitBackgroundColor(s *Scope, selector string) (*swiftui.Color, error) {
	class := objc.ID(objc.GetClass("NSColor"))
	if class == 0 {
		return nil, fmt.Errorf("ui: AppKit NSColor is unavailable")
	}
	handle := objc.Send[objc.ID](class, objc.RegisterName(selector))
	if handle == 0 {
		return nil, fmt.Errorf("ui: NSColor %s returned nil", selector)
	}
	t := s.lib.NSColor()
	typ, err := t.SwiftType()
	if err != nil {
		return nil, err
	}
	if typ.Layout().Size != unsafe.Sizeof(handle) {
		return nil, fmt.Errorf("ui: unexpected NSColor reference layout")
	}
	lib := s.lib.SwiftLibrary()
	owned, err := lib.NewValue(typ, func(p unsafe.Pointer) error {
		*(*objc.ID)(p) = objc.Send[objc.ID](handle, objc.RegisterName("retain"))
		return nil
	})
	if err != nil {
		return nil, err
	}
	color, err := t.AdoptSwiftValue(owned)
	if err != nil {
		_ = owned.Close()
		return nil, err
	}
	s.Track(color)
	out := s.lib.Color().NewNsColor(color)
	if out == nil {
		return nil, s.valueError()
	}
	s.Track(out)
	return out, nil
}
