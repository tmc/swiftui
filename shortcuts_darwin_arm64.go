//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unicode/utf8"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// KeyEquivalent identifies a key for [View.KeyboardShortcut].
// Construct a character key with [KeyChar] or use one of the named key values.
// The zero KeyEquivalent is invalid and returns an error during materialization.
type KeyEquivalent struct {
	ch     rune
	symbol string
}

// Named SwiftUI key equivalents.
var (
	KeyReturn     = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV6returnACvgZ"}
	KeyEscape     = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV6escapeACvgZ"}
	KeyTab        = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV3tabACvgZ"}
	KeySpace      = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV5spaceACvgZ"}
	KeyDelete     = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV6deleteACvgZ"}
	KeyUpArrow    = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV7upArrowACvgZ"}
	KeyDownArrow  = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV9downArrowACvgZ"}
	KeyLeftArrow  = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV9leftArrowACvgZ"}
	KeyRightArrow = KeyEquivalent{symbol: "$s7SwiftUI13KeyEquivalentV10rightArrowACvgZ"}
)

// KeyChar returns a [KeyEquivalent] for a single Unicode scalar value.
func KeyChar(r rune) KeyEquivalent {
	return KeyEquivalent{ch: r}
}

var planKeyEquivalentCharInit = swiftcall.Plan{
	Symbol:         "$s7SwiftUI13KeyEquivalentVyACSJcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipTake},
	},
	Result: swiftcall.ResultSpec{Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

func (k KeyEquivalent) materialize(s *Scope) (*swiftuibind.KeyEquivalent, error) {
	lib := s.lib.SwiftLibrary()
	ns := s.lib.KeyEquivalent()
	typ, err := ns.SwiftType()
	if err != nil {
		return nil, err
	}
	var owned *swiftgo.Value
	if k.symbol != "" {
		call, err := lib.Bind(swiftcall.Plan{Symbol: k.symbol, IndirectResult: true})
		if err != nil {
			return nil, err
		}
		owned, err = lib.NewValue(typ, func(dst unsafe.Pointer) error {
			_, err := call.Execute(0, uintptr(dst), nil)
			return err
		})
		if err != nil {
			return nil, err
		}
	} else {
		if k.ch == 0 || !utf8.ValidRune(k.ch) {
			return nil, fmt.Errorf("swiftui: KeyboardShortcut: invalid key equivalent %q", k.ch)
		}
		strVal, err := boxSwiftString(s, string(k.ch))
		if err != nil {
			return nil, err
		}
		strOwned, err := strVal.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		defer strOwned.Close()
		strPtr, err := strOwned.PointerFor(lib)
		if err != nil {
			return nil, err
		}
		if strOwned.Type().Layout().Size != 16 {
			return nil, fmt.Errorf("swiftui: unexpected Swift.String layout: %+v", strOwned.Type().Layout())
		}
		words := *(*[2]uintptr)(strPtr)
		call, err := lib.Bind(planKeyEquivalentCharInit)
		if err != nil {
			return nil, err
		}
		owned, err = lib.NewValue(typ, func(dst unsafe.Pointer) error {
			args := []swiftcall.Arg{{Lo: words[0], Hi: words[1]}}
			if _, err := call.Execute(0, uintptr(dst), args); err != nil {
				return err
			}
			strOwned.Discard()
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	val, err := ns.AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// EventModifiers is a bitmask of keyboard modifier keys for
// [View.KeyboardShortcut] and [CommandItem.ShortcutModifiers].
type EventModifiers uint8

const (
	ModifierNone     EventModifiers = 0
	ModifierCapsLock EventModifiers = 1 << (iota - 1)
	ModifierShift
	ModifierControl
	ModifierOption
	ModifierCommand
)

func (m EventModifiers) materialize(s *Scope) (*swiftuibind.EventModifiers, error) {
	lib := s.lib.SwiftLibrary()
	ns := s.lib.EventModifiers()
	typ, err := ns.SwiftType()
	if err != nil {
		return nil, err
	}
	if layout := typ.Layout(); layout.Size != 8 || !layout.Trivial {
		return nil, fmt.Errorf("swiftui: unexpected EventModifiers layout: %+v", layout)
	}
	var raw uint64
	for _, flag := range []struct {
		bit    EventModifiers
		symbol string
	}{
		{ModifierCapsLock, "$s7SwiftUI14EventModifiersV8capsLockACvgZ"},
		{ModifierShift, "$s7SwiftUI14EventModifiersV5shiftACvgZ"},
		{ModifierControl, "$s7SwiftUI14EventModifiersV7controlACvgZ"},
		{ModifierOption, "$s7SwiftUI14EventModifiersV6optionACvgZ"},
		{ModifierCommand, "$s7SwiftUI14EventModifiersV7commandACvgZ"},
	} {
		if m&flag.bit == 0 {
			continue
		}
		getter, err := lib.Bind(swiftcall.Plan{
			Symbol: flag.symbol,
			Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Count: 1},
		})
		if err != nil {
			return nil, err
		}
		res, err := getter.Execute(0, 0, nil)
		if err != nil {
			return nil, err
		}
		raw |= uint64(res.R1)
	}
	owned, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*uint64)(dst) = raw
		return nil
	})
	if err != nil {
		return nil, err
	}
	val, err := ns.AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// KeyboardShortcut assigns a keyboard shortcut to v.
func (v View) KeyboardShortcut(key KeyEquivalent, modifiers EventModifiers) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		keyVal, err := key.materialize(s)
		if err != nil {
			return nil, err
		}
		modVal, err := modifiers.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.KeyboardShortcutModifiers(inner, keyVal, modVal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: KeyboardShortcut: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// SearchFieldPlacement controls where a search field appears for [View.SearchablePlacement].
type SearchFieldPlacement uint8

const (
	SearchFieldPlacementAutomatic SearchFieldPlacement = iota
	SearchFieldPlacementToolbar
	SearchFieldPlacementSidebar
)

func (p SearchFieldPlacement) symbol() string {
	switch p {
	case SearchFieldPlacementToolbar:
		return "$s7SwiftUI20SearchFieldPlacementV7toolbarACvgZ"
	case SearchFieldPlacementSidebar:
		return "$s7SwiftUI20SearchFieldPlacementV7sidebarACvgZ"
	default:
		return "$s7SwiftUI20SearchFieldPlacementV9automaticACvgZ"
	}
}

func (p SearchFieldPlacement) materialize(s *Scope) (*swiftuibind.SearchFieldPlacement, error) {
	lib := s.lib.SwiftLibrary()
	ns := s.lib.SearchFieldPlacement()
	typ, err := ns.SwiftType()
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(swiftcall.Plan{Symbol: p.symbol(), IndirectResult: true})
	if err != nil {
		return nil, err
	}
	owned, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	val, err := ns.AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// Searchable adds a search field bound to text using automatic placement.
func (v View) Searchable(text Binding[string], prompt string) View {
	return v.SearchablePlacement(text, SearchFieldPlacementAutomatic, prompt)
}

// SearchablePlacement adds a search field bound to text with the given placement and prompt.
func (v View) SearchablePlacement(text Binding[string], placement SearchFieldPlacement, prompt string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		binding, err := stringInputBinding(s, text)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Searchable binding: %w", err)
		}
		placeVal, err := placement.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Searchable placement: %w", err)
		}
		promptVal, err := boxSwiftString(s, prompt)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Searchable prompt: %w", err)
		}
		out, err := s.lib.SearchableTextPlacementPrompt(inner, binding, placeVal, promptVal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Searchable: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
