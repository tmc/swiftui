//go:build darwin && arm64

package pure

import (
	"testing"
	"unsafe"

	"github.com/tmc/swiftgo/swiftclosure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestChartNumberBindingNativeOptional(t *testing.T) {
	s := NewScope(swiftui.Default())
	defer s.Close()
	before := swiftclosure.EscapingContextsLive()
	state := NewState(ChartOptionalNumber{})
	binding, err := chartNumberBinding(s, state.Binding())
	if err != nil {
		t.Fatal(err)
	}
	defer binding.Close()
	lib := s.lib.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		t.Fatal(err)
	}
	double, err := lib.TypeByMangledName("Sd")
	if err != nil {
		t.Fatal(err)
	}
	opt, err := rt.OptionalType(double)
	if err != nil {
		t.Fatal(err)
	}
	read := func(want ChartOptionalNumber) {
		t.Helper()
		value, err := binding.WrappedValue()
		if err != nil {
			t.Fatal(err)
		}
		defer value.Close()
		if value.Type().Pointer() != opt.Pointer() {
			t.Fatalf("wrapped value Swift type = %s, want Optional<Double>", value.Type().Name())
		}
		if err := value.Borrow(func(p unsafe.Pointer) error {
			got, err := readChartNumber(double, p)
			if got != want {
				t.Errorf("binding read = %v, want %v", got, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	write := func(want ChartOptionalNumber) {
		t.Helper()
		value, err := lib.NewValue(opt, func(p unsafe.Pointer) error {
			return writeChartNumber(double, p, want)
		})
		if err != nil {
			t.Fatal(err)
		}
		defer value.Close()
		if err := binding.SetWrappedValue(swiftValue{value}); err != nil {
			t.Fatal(err)
		}
		if got := state.Get(); got != want {
			t.Errorf("binding wrote %v to Go state, want %v", got, want)
		}
	}
	read(ChartOptionalNumber{})
	write(ChartOptionalNumber{Value: 4.25, Valid: true})
	state.Set(ChartOptionalNumber{Value: 8.5, Valid: true})
	read(state.Get())
	write(ChartOptionalNumber{})
	if err := binding.Close(); err != nil {
		t.Fatal(err)
	}
	if got := swiftclosure.EscapingContextsLive(); got != before {
		t.Errorf("Swift callback contexts after close = %d, want %d", got, before)
	}
}
