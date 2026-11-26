//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"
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
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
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
			return nil, fmt.Errorf("swiftui: font weight: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func fontWeight(weights swiftuibind.FontWeightType, weight Weight) *swiftuibind.FontWeight {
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
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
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
			return nil, fmt.Errorf("swiftui: button style: %w", err)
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

// BackgroundStyle selects a native SwiftUI material or AppKit system background.
type BackgroundStyle uint8

const (
	BackgroundSystem BackgroundStyle = iota
	BackgroundRegularMaterial
	BackgroundThinMaterial
	BackgroundUltraThinMaterial
	BackgroundThickMaterial
	BackgroundBar
	BackgroundSeparator
	BackgroundWindow
	BackgroundControl
	BackgroundText
)

// BackgroundStyle applies a native SwiftUI material or AppKit system
// background. An unknown style uses [BackgroundSystem].
func (v View) BackgroundStyle(style BackgroundStyle) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		shapeStyle, err := backgroundStyle(s, style)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.BackgroundIgnoresSafeAreaEdgesGenericParamEdgeSet(inner, shapeStyle, swiftuibind.EdgeSetAll)
		if err != nil {
			return nil, fmt.Errorf("swiftui: background style: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func backgroundStyle(s *Scope, style BackgroundStyle) (swiftuibind.ShapeStyle, error) {
	materials := s.lib.Material()
	var material *swiftuibind.Material
	switch style {
	case BackgroundRegularMaterial:
		material = materials.Regular()
	case BackgroundThinMaterial:
		material = materials.Thin()
	case BackgroundUltraThinMaterial:
		material = materials.UltraThin()
	case BackgroundThickMaterial:
		material = materials.Thick()
	case BackgroundBar:
		material = materials.Bar()
	case BackgroundSeparator:
		return appKitBackgroundColor(s, "separatorColor")
	case BackgroundWindow:
		return appKitBackgroundColor(s, "windowBackgroundColor")
	case BackgroundControl:
		return appKitBackgroundColor(s, "controlBackgroundColor")
	case BackgroundText:
		return appKitBackgroundColor(s, "textBackgroundColor")
	default:
		lib := s.lib.SwiftLibrary()
		typ, err := lib.TypeByAccessor("$s7SwiftUI15BackgroundStyleVMa")
		if err != nil {
			return nil, err
		}
		// SIL constructs the fallback as an empty BackgroundStyle struct.
		if layout := typ.Layout(); layout.Size != 0 || !layout.Trivial {
			return nil, fmt.Errorf("swiftui: unexpected native BackgroundStyle layout")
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

func appKitBackgroundColor(s *Scope, selector string) (*swiftuibind.Color, error) {
	class := objc.ID(objc.GetClass("NSColor"))
	if class == 0 {
		return nil, fmt.Errorf("swiftui: AppKit NSColor is unavailable")
	}
	handle := objc.Send[objc.ID](class, objc.RegisterName(selector))
	if handle == 0 {
		return nil, fmt.Errorf("swiftui: NSColor %s returned nil", selector)
	}
	t := s.lib.NSColor()
	typ, err := t.SwiftType()
	if err != nil {
		return nil, err
	}
	if typ.Layout().Size != unsafe.Sizeof(handle) {
		return nil, fmt.Errorf("swiftui: unexpected NSColor reference layout")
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
