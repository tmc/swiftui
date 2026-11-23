//go:build darwin && arm64

package pure

import (
	"fmt"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Stepper increments and decrements selection by one within the inclusive
// bounds. Keep the selection within the bounds when updating it in Go.
func Stepper(title string, selection Binding[int], min, max int) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		value := selection.Get()
		if min > max || value < min || value > max {
			return nil, fmt.Errorf("pure: stepper value %d outside range %d through %d", value, min, max)
		}
		var increment, decrement func()
		if value < max {
			increment = func() {
				if current := selection.Get(); current >= min && current < max {
					selection.Set(current + 1)
				}
			}
		}
		if value > min {
			decrement = func() {
				if current := selection.Get(); current > min && current <= max {
					selection.Set(current - 1)
				}
			}
		}
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.StepperText().NewOnIncrementOnDecrementOnEditingChangedGenericParamClosureClosureClosure(
			label, increment, decrement, func(bool) {},
		)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
