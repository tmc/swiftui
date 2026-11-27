//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func materializeZeroArgStyle(s *Scope, typeSymbol string) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(swiftcall.Plan{Symbol: typeSymbol + "ACycfC", IndirectResult: true})
	if err != nil {
		return nil, err
	}
	val, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// ToggleStyleKind selects one of SwiftUI's standard toggle styles.
type ToggleStyleKind int32

const (
	ToggleStyleAutomatic ToggleStyleKind = iota
	ToggleStyleSwitch
	ToggleStyleCheckbox
	ToggleStyleButton
)

func toggleStyleSymbol(style ToggleStyleKind) string {
	switch style {
	case ToggleStyleSwitch:
		return "$s7SwiftUI17SwitchToggleStyleV"
	case ToggleStyleCheckbox:
		return "$s7SwiftUI19CheckboxToggleStyleV"
	case ToggleStyleButton:
		return "$s7SwiftUI17ButtonToggleStyleV"
	default:
		return "$s7SwiftUI18DefaultToggleStyleV"
	}
}

// ToggleStyle applies style to toggles within v. An unknown style uses automatic.
func (v View) ToggleStyle(style ToggleStyleKind) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		val, err := materializeZeroArgStyle(s, toggleStyleSymbol(style))
		if err != nil {
			return nil, fmt.Errorf("swiftui: ToggleStyle: %w", err)
		}
		out, err := s.lib.ToggleStyle(base, swiftValue{val})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ToggleStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// TextFieldStyleKind selects one of SwiftUI's standard text field styles.
type TextFieldStyleKind int32

const (
	TextFieldStyleAutomatic TextFieldStyleKind = iota
	TextFieldStylePlain
	TextFieldStyleRoundedBorder
	TextFieldStyleSquareBorder
)

func textFieldStyleSymbol(style TextFieldStyleKind) string {
	switch style {
	case TextFieldStylePlain:
		return "$s7SwiftUI19PlainTextFieldStyleV"
	case TextFieldStyleRoundedBorder:
		return "$s7SwiftUI27RoundedBorderTextFieldStyleV"
	case TextFieldStyleSquareBorder:
		return "$s7SwiftUI26SquareBorderTextFieldStyleV"
	default:
		return "$s7SwiftUI21DefaultTextFieldStyleV"
	}
}

// TextFieldStyle applies style to text fields within v. An unknown style uses automatic.
func (v View) TextFieldStyle(style TextFieldStyleKind) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		val, err := materializeZeroArgStyle(s, textFieldStyleSymbol(style))
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextFieldStyle: %w", err)
		}
		out, err := s.lib.TextFieldStyle(base, swiftValue{val})
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextFieldStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// MenuButtonStyleKind selects one of SwiftUI's macOS menu button styles.
type MenuButtonStyleKind int32

const (
	MenuButtonStyleAutomatic MenuButtonStyleKind = iota
	MenuButtonStyleBorderless
	MenuButtonStyleBorderlessPullDown
)

func menuButtonStyleSymbol(style MenuButtonStyleKind) string {
	switch style {
	case MenuButtonStyleBorderless:
		return "$s7SwiftUI020BorderlessButtonMenuD5StyleV"
	case MenuButtonStyleBorderlessPullDown:
		return "$s7SwiftUI33BorderlessPullDownMenuButtonStyleV"
	default:
		return "$s7SwiftUI22DefaultMenuButtonStyleV"
	}
}

// MenuButtonStyle applies style to menu buttons within v. An unknown style uses automatic.
func (v View) MenuButtonStyle(style MenuButtonStyleKind) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		val, err := materializeZeroArgStyle(s, menuButtonStyleSymbol(style))
		if err != nil {
			return nil, fmt.Errorf("swiftui: MenuButtonStyle: %w", err)
		}
		out, err := s.lib.MenuButtonStyle(base, swiftValue{val})
		if err != nil {
			return nil, fmt.Errorf("swiftui: MenuButtonStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ProgressViewStyleKind selects one of SwiftUI's standard progress view styles.
type ProgressViewStyleKind int32

const (
	ProgressViewStyleAutomatic ProgressViewStyleKind = iota
	ProgressViewStyleCircular
	ProgressViewStyleLinear
)

func progressViewStyleSymbol(style ProgressViewStyleKind) string {
	switch style {
	case ProgressViewStyleCircular:
		return "$s7SwiftUI25CircularProgressViewStyleV"
	case ProgressViewStyleLinear:
		return "$s7SwiftUI23LinearProgressViewStyleV"
	default:
		return "$s7SwiftUI24DefaultProgressViewStyleV"
	}
}

// ProgressViewStyle applies style to progress views within v. An unknown style uses automatic.
func (v View) ProgressViewStyle(style ProgressViewStyleKind) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		val, err := materializeZeroArgStyle(s, progressViewStyleSymbol(style))
		if err != nil {
			return nil, fmt.Errorf("swiftui: ProgressViewStyle: %w", err)
		}
		out, err := s.lib.ProgressViewStyle(base, swiftValue{val})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ProgressViewStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ProgressCircular applies SwiftUI's circular progress view style to progress views within v.
func (v View) ProgressCircular() View {
	return v.ProgressViewStyle(ProgressViewStyleCircular)
}

// PickerStyleKind selects one of SwiftUI's standard macOS picker styles.
type PickerStyleKind int32

const (
	PickerStyleAutomatic PickerStyleKind = iota
	PickerStyleMenu
	PickerStyleInline
	PickerStyleRadioGroup
	PickerStyleSegmented
)

func pickerStyleSymbol(style PickerStyleKind) string {
	switch style {
	case PickerStyleMenu:
		return "$s7SwiftUI15MenuPickerStyleV"
	case PickerStyleInline:
		return "$s7SwiftUI17InlinePickerStyleV"
	case PickerStyleRadioGroup:
		return "$s7SwiftUI21RadioGroupPickerStyleV"
	case PickerStyleSegmented:
		return "$s7SwiftUI20SegmentedPickerStyleV"
	default:
		return "$s7SwiftUI18DefaultPickerStyleV"
	}
}

// PickerStyle applies style to pickers within v. An unknown style uses automatic.
func (v View) PickerStyle(style PickerStyleKind) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		val, err := materializeZeroArgStyle(s, pickerStyleSymbol(style))
		if err != nil {
			return nil, fmt.Errorf("swiftui: PickerStyle: %w", err)
		}
		out, err := s.lib.PickerStyle(base, swiftValue{val})
		if err != nil {
			return nil, fmt.Errorf("swiftui: PickerStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// PickerMenu applies SwiftUI's menu picker style to pickers within v.
func (v View) PickerMenu() View {
	return v.PickerStyle(PickerStyleMenu)
}
