//go:build darwin && arm64

package viewcore

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CopySwiftValue uses the value witness to transfer a separate owned copy
// between generated libraries, each with its own runtime.
func CopySwiftValue(target *swiftgo.Library, source *swiftgo.Value) (*swiftgo.Value, error) {
	if target == nil || source == nil {
		return nil, swiftgo.ErrClosed
	}
	rt, err := target.Runtime()
	if err != nil {
		return nil, err
	}
	sourceType := source.Type()
	if !sourceType.Valid() {
		return nil, swiftgo.ErrClosed
	}
	typ, err := rt.TypeFromPointer(sourceType.Pointer())
	if err != nil {
		return nil, err
	}
	var result *swiftgo.Value
	err = source.Borrow(func(src unsafe.Pointer) error {
		result, err = target.NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
		return err
	})
	return result, err
}

// MaterializeComparable boxes any Go comparable value into a Swift Hashable
// (and therefore Equatable) runtime value tracked by s.
func MaterializeComparable(s *Scope, v any) (SwiftValue, error) {
	if s == nil || s.lib == nil {
		return SwiftValue{}, fmt.Errorf("viewcore: nil scope")
	}
	slib := s.lib.SwiftLibrary()
	switch x := v.(type) {
	case swiftuibind.Hashable:
		sv := x.SwiftValue()
		if sv == nil {
			return SwiftValue{}, fmt.Errorf("viewcore: MaterializeComparable: %w", swiftgo.ErrClosed)
		}
		return SwiftValue{sv}, nil
	case int:
		return BoxSwiftInt(s, int64(x))
	case int8:
		return BoxSwiftInt(s, int64(x))
	case int16:
		return BoxSwiftInt(s, int64(x))
	case int32:
		return BoxSwiftInt(s, int64(x))
	case int64:
		return BoxSwiftInt(s, x)
	case uint8:
		return BoxSwiftInt(s, int64(x))
	case uint16:
		return BoxSwiftInt(s, int64(x))
	case uint32:
		return BoxSwiftInt(s, int64(x))
	case uint:
		if uint64(x) > math.MaxInt64 {
			return SwiftValue{}, fmt.Errorf("viewcore: MaterializeComparable: uint value %d overflows Swift Int", x)
		}
		return BoxSwiftInt(s, int64(x))
	case uint64:
		if x > math.MaxInt64 {
			return SwiftValue{}, fmt.Errorf("viewcore: MaterializeComparable: uint64 value %d overflows Swift Int", x)
		}
		return BoxSwiftInt(s, int64(x))
	case bool:
		typ, err := slib.TypeByMangledName("Sb")
		if err != nil {
			return SwiftValue{}, err
		}
		val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
			if x {
				*(*byte)(dst) = 1
			} else {
				*(*byte)(dst) = 0
			}
			return nil
		})
		if err != nil {
			return SwiftValue{}, err
		}
		s.Track(val)
		return SwiftValue{val}, nil
	case float32:
		typ, err := slib.TypeByMangledName("Sf")
		if err != nil {
			return SwiftValue{}, err
		}
		val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
			*(*float32)(dst) = x
			return nil
		})
		if err != nil {
			return SwiftValue{}, err
		}
		s.Track(val)
		return SwiftValue{val}, nil
	case float64:
		typ, err := slib.TypeByMangledName("Sd")
		if err != nil {
			return SwiftValue{}, err
		}
		val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
			*(*float64)(dst) = x
			return nil
		})
		if err != nil {
			return SwiftValue{}, err
		}
		s.Track(val)
		return SwiftValue{val}, nil
	case string:
		return BoxSwiftString(s, x)
	default:
		return BoxSwiftString(s, fmt.Sprintf("%T:%v", v, v))
	}
}

// BoxSwiftInt boxes n as a Swift Int value tracked by s.
func BoxSwiftInt(s *Scope, n int64) (SwiftValue, error) {
	if s == nil || s.lib == nil {
		return SwiftValue{}, fmt.Errorf("viewcore: nil scope")
	}
	slib := s.lib.SwiftLibrary()
	typ, err := slib.TypeByMangledName("Si")
	if err != nil {
		return SwiftValue{}, err
	}
	val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*int64)(dst) = n
		return nil
	})
	if err != nil {
		return SwiftValue{}, err
	}
	s.Track(val)
	return SwiftValue{val}, nil
}

// BoxSwiftString boxes str as a Swift String value tracked by s.
func BoxSwiftString(s *Scope, str string) (SwiftValue, error) {
	if s == nil || s.lib == nil {
		return SwiftValue{}, fmt.Errorf("viewcore: nil scope")
	}
	slib := s.lib.SwiftLibrary()
	typ, err := slib.TypeByMangledName("SS")
	if err != nil {
		return SwiftValue{}, err
	}
	ss, err := swiftstring.FromUTF8(str)
	if err != nil {
		return SwiftValue{}, err
	}
	val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
		words := (*[2]uintptr)(dst)
		words[0] = uintptr(ss.CountAndFlags)
		words[1] = ss.Object
		return nil
	})
	if err != nil {
		_ = ss.Release()
		return SwiftValue{}, err
	}
	// Ownership of ss's retain count has transferred into val, whose VWT
	// destroy witness releases it when s.Close() runs.
	s.Track(val)
	return SwiftValue{val}, nil
}

// ConstantBoolBinding materializes a constant SwiftUI.Binding<Bool> tracked by s.
func ConstantBoolBinding(s *Scope, v bool) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("viewcore: ConstantBoolBinding: nil scope")
	}
	boxed, err := MaterializeComparable(s, v)
	if err != nil {
		return nil, fmt.Errorf("viewcore: ConstantBoolBinding: %w", err)
	}
	var sv swiftuibind.SwiftValue = boxed
	sb, err := s.lib.Binding().Constant(sv)
	if err != nil {
		return nil, fmt.Errorf("viewcore: ConstantBoolBinding: %w", err)
	}
	s.Track(sb)
	return sb, nil
}
