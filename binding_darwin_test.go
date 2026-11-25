//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestSwiftBindingRoundTrip(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		type choice string
		before := swiftclosure.EscapingContextsLive()
		if err := bindingRoundTrip(lib, false, true, false, func(p unsafe.Pointer) (bool, error) {
			return *(*bool)(p), nil
		}); err != nil {
			return err
		}
		if err := bindingRoundTrip(lib, 1, 7, 2, func(p unsafe.Pointer) (int, error) {
			return *(*int)(p), nil
		}); err != nil {
			return err
		}
		if err := bindingRoundTrip(lib, 0.25, 0.75, 0.4, func(p unsafe.Pointer) (float64, error) {
			return *(*float64)(p), nil
		}); err != nil {
			return err
		}
		if err := bindingRoundTrip(lib, choice("first"), choice(strings.Repeat("native edit 🦊 ", 8)), choice("Go state"), func(p unsafe.Pointer) (choice, error) {
			s, err := (*swiftstring.String)(p).GoString()
			return choice(s), err
		}); err != nil {
			return err
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("native bindings left %d live closures after scope close", got-before)
		}
		scope := ui.NewScope(lib)
		defer scope.Close()
		if _, err := ui.BindingSwiftBinding(ui.ConstantBinding(struct{ X int }{42}), scope); err == nil {
			return fmt.Errorf("SwiftBinding succeeded for unsupported Go type")
		}
		return nil
	})
}

func bindingRoundTrip[T comparable](lib *swiftuibind.Library, initial, native, updated T, read func(unsafe.Pointer) (T, error)) error {
	scope := ui.NewScope(lib)
	defer scope.Close()
	state := ui.NewState(initial)
	binding, err := ui.BindingSwiftBinding(state.Binding(), scope)
	if err != nil {
		return err
	}
	expect := func(want T) error {
		value, err := binding.WrappedValue()
		if err != nil {
			return err
		}
		defer value.Close()
		actual, err := value.As(read)
		if err != nil {
			return err
		}
		if actual != want {
			return fmt.Errorf("Swift read %T(%v), want %v", want, actual, want)
		}
		return nil
	}

	if err := expect(initial); err != nil {
		return err
	}
	other, err := ui.BindingSwiftBinding(ui.ConstantBinding(native), scope)
	if err != nil {
		return err
	}
	value, err := other.WrappedValue()
	if err != nil {
		return err
	}
	defer value.Close()
	if err := binding.SetWrappedValue(bindingTestValue{value}); err != nil {
		return err
	}
	if got := state.Get(); got != native {
		return fmt.Errorf("Swift wrote %T(%v), want %v", native, got, native)
	}
	if err := expect(native); err != nil {
		return err
	}
	state.Set(updated)
	return expect(updated)
}

type bindingTestValue struct{ *swiftgo.Value }

func (v bindingTestValue) SwiftValue() *swiftgo.Value            { return v.Value }
func (v bindingTestValue) SwiftType() (swiftruntime.Type, error) { return v.Type(), nil }
