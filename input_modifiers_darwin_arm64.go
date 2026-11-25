//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// OnSubmit runs action when a text control in this view is submitted.
func (v View) OnSubmit(action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		const symbol = "$s7SwiftUI14SubmitTriggersV"
		t := s.lib.SubmitTriggers()
		value, err := inputModifierPreset(s, symbol, symbol+"4textACvgZ")
		if err != nil {
			return nil, fmt.Errorf("swiftui: submit triggers: %w", err)
		}
		triggers, err := t.AdoptSwiftValue(value)
		if err != nil {
			value.Close()
			return nil, err
		}
		s.Track(triggers)
		out, err := s.lib.OnSubmit(base, triggers, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnSubmit: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// RoundedTextFieldStyle applies SwiftUI's rounded border style to text fields
// in the view.
func (v View) RoundedTextFieldStyle() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		const symbol = "$s7SwiftUI27RoundedBorderTextFieldStyleV"
		style, err := inputModifierPreset(s, symbol, symbol+"ACycfC")
		if err != nil {
			return nil, fmt.Errorf("swiftui: rounded text field style: %w", err)
		}
		s.Track(style)
		out, err := s.lib.TextFieldStyle(base, swiftValue{style})
		if err != nil {
			return nil, fmt.Errorf("swiftui: RoundedTextFieldStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Swift's client compiler uses indirect results for both SwiftUI presets.
func inputModifierPreset(s *Scope, typeSymbol, fn string) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(swiftcall.Plan{Symbol: fn, IndirectResult: true})
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
}
