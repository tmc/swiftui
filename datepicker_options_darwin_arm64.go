//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// DatePickerOptions displays the selected date and time components. Positive
// bounds limit the selection, in seconds since the Unix epoch. If both
// component flags are false, the picker displays both date and time.
func DatePickerOptions(title string, selection Binding[float64], min, max float64, enableDate, enableTime bool) View {
	hasMin, hasMax := min > 0, max > 0
	if !enableDate && !enableTime {
		enableDate, enableTime = true, true
	}
	bounded := NewBinding(selection.Get, func(value float64) {
		if hasMin && value < min {
			value = min
		}
		if hasMax && value > max {
			value = max
		}
		selection.Set(value)
	})
	return datePicker(title, bounded, enableDate, enableTime, func(lib *swiftuibind.Library, label swiftValue, binding *swiftuibind.BindingDate, flags *swiftuibind.DatePickerComponents) (*swiftuibind.DatePickerText, error) {
		if hasMin && hasMax && min > max {
			return nil, fmt.Errorf("swiftui: date picker minimum exceeds maximum")
		}
		picker := lib.DatePickerText()
		var lower, upper *swiftuibind.Date
		if hasMin {
			value, err := datePickerEndpoint(lib, min)
			if err != nil {
				return nil, err
			}
			defer value.Close()
			lower = value
		}
		if hasMax {
			value, err := datePickerEndpoint(lib, max)
			if err != nil {
				return nil, err
			}
			defer value.Close()
			upper = value
		}
		switch {
		case hasMin && hasMax:
			span, err := lib.ClosedRange().New(lower, upper)
			if err != nil {
				return nil, err
			}
			typed, err := lib.ClosedRangeDate().AdoptSwiftValue(span.SwiftValue())
			if err != nil {
				span.Close()
				return nil, err
			}
			defer typed.Close()
			return picker.NewSelectionIn(label, binding, typed, flags)
		case hasMin:
			span, err := lib.PartialRangeFrom().New(lower)
			if err != nil {
				return nil, err
			}
			typed, err := lib.PartialRangeFromDate().AdoptSwiftValue(span.SwiftValue())
			if err != nil {
				span.Close()
				return nil, err
			}
			defer typed.Close()
			return picker.NewSelectionInDisplayedComponentsGenericParamBindingDatePartialRangeFromDateDatePickerComponents(label, binding, typed, flags)
		case hasMax:
			span, err := lib.PartialRangeThrough().New(upper)
			if err != nil {
				return nil, err
			}
			typed, err := lib.PartialRangeThroughDate().AdoptSwiftValue(span.SwiftValue())
			if err != nil {
				span.Close()
				return nil, err
			}
			defer typed.Close()
			return picker.NewSelectionInDisplayedComponentsGenericParamBindingDatePartialRangeThroughDateDatePickerComponents(label, binding, typed, flags)
		default:
			return picker.NewSelectionDisplayedComponents(label, binding, flags)
		}
	})
}

func datePickerEndpoint(lib *swiftuibind.Library, seconds float64) (*swiftuibind.Date, error) {
	owned, err := datePickerInstant(lib, seconds)
	if err != nil {
		return nil, err
	}
	endpoint, err := lib.Date().AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
	}
	return endpoint, err
}
