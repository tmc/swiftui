//go:build darwin && arm64

package viewcore

import (
	"errors"
	"math"
	"testing"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type nilHashable struct{}

func (nilHashable) SwiftValue() *swiftgo.Value { return nil }
func (nilHashable) SwiftType() (swiftruntime.Type, error) {
	return swiftruntime.Type{}, swiftgo.ErrClosed
}

func TestMaterializeComparable(t *testing.T) {
	lib, err := swiftuibind.Open()
	if err != nil {
		t.Fatalf("swiftuibind.Open: %v", err)
	}
	defer lib.Close()

	s := NewScope(lib)
	defer s.Close()

	t.Run("nil-hashable", func(t *testing.T) {
		if _, err := MaterializeComparable(s, nilHashable{}); !errors.Is(err, swiftgo.ErrClosed) {
			t.Fatalf("MaterializeComparable(nilHashable) err = %v, want ErrClosed", err)
		}
	})

	t.Run("integers", func(t *testing.T) {
		cases := []struct {
			name string
			in   any
			want int64
		}{
			{"int", int(-7), -7},
			{"int8", int8(-8), -8},
			{"int16", int16(-16), -16},
			{"int32", int32(-32), -32},
			{"int64", int64(math.MaxInt64), math.MaxInt64},
			{"uint8", uint8(255), 255},
			{"uint16", uint16(65535), 65535},
			{"uint32", uint32(math.MaxUint32), math.MaxUint32},
			{"uint", uint(42), 42},
			{"uint64-max-int64", uint64(math.MaxInt64), math.MaxInt64},
		}
		for _, tc := range cases {
			sv, err := MaterializeComparable(s, tc.in)
			if err != nil {
				t.Fatalf("%s: MaterializeComparable(%T) = %v", tc.name, tc.in, err)
			}
			if sv.SwiftValue() == nil {
				t.Fatalf("%s: nil SwiftValue", tc.name)
			}
			var got int64
			if err := sv.SwiftValue().Borrow(func(ptr unsafe.Pointer) error {
				got = *(*int64)(ptr)
				return nil
			}); err != nil {
				t.Fatalf("%s: Borrow: %v", tc.name, err)
			}
			if got != tc.want {
				t.Fatalf("%s: boxed int = %d, want %d", tc.name, got, tc.want)
			}
		}
	})

	t.Run("uint-overflow", func(t *testing.T) {
		for _, in := range []any{
			uint(math.MaxInt64) + 1,
			uint64(math.MaxInt64) + 1,
			uint64(math.MaxUint64),
		} {
			if _, err := MaterializeComparable(s, in); err == nil {
				t.Fatalf("MaterializeComparable(%T(%v)) succeeded, want overflow error", in, in)
			}
		}
	})

	t.Run("float32", func(t *testing.T) {
		sv, err := MaterializeComparable(s, float32(1.5))
		if err != nil {
			t.Fatalf("MaterializeComparable(float32) = %v", err)
		}
		var got float32
		if err := sv.SwiftValue().Borrow(func(ptr unsafe.Pointer) error {
			got = *(*float32)(ptr)
			return nil
		}); err != nil {
			t.Fatalf("Borrow float32: %v", err)
		}
		if got != 1.5 {
			t.Fatalf("boxed float32 = %g, want 1.5", got)
		}
	})

	t.Run("other-types", func(t *testing.T) {
		type customKey struct{ ID int }
		for _, in := range []any{true, false, float64(2.5), "hello", customKey{ID: 3}} {
			sv, err := MaterializeComparable(s, in)
			if err != nil {
				t.Fatalf("MaterializeComparable(%T) = %v", in, err)
			}
			if sv.SwiftValue() == nil {
				t.Fatalf("MaterializeComparable(%T) returned nil SwiftValue", in)
			}
		}
	})
}
