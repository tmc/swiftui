//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/foundationdatebind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// DatePicker displays the date and time in the user's SwiftUI locale and time
// zone. Selection stores an absolute instant as seconds since the Unix epoch.
func DatePicker(title string, selection Binding[float64]) View {
	return datePicker(title, selection, true, true, func(lib *swiftuibind.Library, label swiftValue, binding *swiftuibind.BindingDate, flags *swiftuibind.DatePickerComponents) (*swiftuibind.DatePickerText, error) {
		return lib.DatePickerText().NewSelectionDisplayedComponents(label, binding, flags)
	})
}

func datePicker(title string, selection Binding[float64], enableDate, enableTime bool, create func(*swiftuibind.Library, swiftValue, *swiftuibind.BindingDate, *swiftuibind.DatePickerComponents) (*swiftuibind.DatePickerText, error)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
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
		build := func() (swiftuibind.SwiftValue, error) {
			date, err := datePickerInstant(lib, selection.Get())
			return swiftValue{date}, err
		}
		fallback, err := build()
		if err != nil {
			return nil, err
		}
		defer fallback.SwiftValue().Close()
		binding, err := lib.Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
			Fallback:   fallback,
			BuildOwned: build,
		}, func(src unsafe.Pointer) error {
			dateLib, err := foundationdatebind.Open(swiftgo.WithRuntime(rt))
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
		var bits uint64
		if enableDate {
			date := components.Date()
			if date == nil {
				return nil, fmt.Errorf("swiftui: date picker date component: %w", s.valueError())
			}
			defer date.Close()
			bits |= date.RawValue()
		}
		if enableTime {
			time := components.HourAndMinute()
			if time == nil {
				return nil, fmt.Errorf("swiftui: date picker time component: %w", s.valueError())
			}
			defer time.Close()
			bits |= time.RawValue()
		}
		flags := components.NewRawValue(bits)
		if flags == nil {
			return nil, s.valueError()
		}
		defer flags.Close()
		out, err := create(lib, label, typed, flags)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

// datePickerInstant copies an owned Foundation Date into the SwiftUI binding library.
func datePickerInstant(lib *swiftuibind.Library, seconds float64) (*swiftgo.Value, error) {
	raw := lib.SwiftLibrary()
	rt, err := raw.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := lib.Date().SwiftType()
	if err != nil {
		return nil, err
	}
	dateLib, err := foundationdatebind.Open(swiftgo.WithRuntime(rt))
	if err != nil {
		return nil, err
	}
	defer dateLib.Close()
	date := dateLib.Date().NewTimeIntervalSince1970(seconds)
	if date == nil {
		return nil, dateLib.Err()
	}
	defer date.Close()
	return raw.NewValue(typ, func(dst unsafe.Pointer) error {
		return date.SwiftValue().Borrow(func(src unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
	})
}
