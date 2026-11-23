//go:build darwin && arm64

package pure

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	foundation "github.com/tmc/swiftui/pure/internal/foundationdatebind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// DatePicker displays the date and time in the user's SwiftUI locale and time
// zone. Selection stores an absolute instant as seconds since the Unix epoch.
func DatePicker(title string, selection Binding[float64]) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, err
		}
		lib := s.lib
		raw := lib.SwiftLibrary()
		rt, err := raw.Runtime()
		if err != nil {
			return nil, err
		}
		typ, err := lib.Date().SwiftType()
		if err != nil {
			return nil, err
		}
		// SwiftUI owns the binding callbacks beyond this render scope.
		build := func() (swiftui.SwiftValue, error) {
			dateLib, err := foundation.Open(swiftgo.WithRuntime(rt))
			if err != nil {
				return nil, err
			}
			defer dateLib.Close()
			date := dateLib.Date().NewTimeIntervalSince1970(selection.Get())
			if date == nil {
				return nil, dateLib.Err()
			}
			defer date.Close()
			value, err := raw.NewValue(typ, func(dst unsafe.Pointer) error {
				return date.SwiftValue().Borrow(func(src unsafe.Pointer) error {
					return typ.Copy(dst, src)
				})
			})
			return swiftValue{value}, err
		}
		fallback, err := build()
		if err != nil {
			return nil, err
		}
		defer fallback.SwiftValue().Close()
		binding, err := lib.Binding().NewGetSet(swiftui.EscapingValueBuilder[swiftui.SwiftValue]{
			Fallback:   fallback,
			BuildOwned: build,
		}, func(src unsafe.Pointer) error {
			dateLib, err := foundation.Open(swiftgo.WithRuntime(rt))
			if err != nil {
				return err
			}
			defer dateLib.Close()
			copied, err := dateLib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
				return typ.Copy(dst, src)
			})
			if err != nil {
				return err
			}
			date, err := dateLib.Date().AdoptSwiftValue(copied)
			if err != nil {
				copied.Close()
				return err
			}
			defer date.Close()
			seconds := date.TimeIntervalSince1970()
			if err := dateLib.Err(); err != nil {
				return err
			}
			selection.Set(seconds)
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
		typed, err := lib.BindingDate().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer typed.Close()

		components := lib.DatePickerComponents()
		date, time := components.Date(), components.HourAndMinute()
		if date == nil || time == nil {
			date.Close()
			time.Close()
			return nil, fmt.Errorf("pure: date picker components: %w", s.valueError())
		}
		defer date.Close()
		defer time.Close()
		flags := components.NewRawValue(date.RawValue() | time.RawValue())
		if flags == nil {
			return nil, s.valueError()
		}
		defer flags.Close()
		out, err := lib.DatePickerText().NewSelectionDisplayedComponents(label, typed, flags)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
