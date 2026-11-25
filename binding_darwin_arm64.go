//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type bindingCodec[T any] struct {
	mangled string
	write   func(unsafe.Pointer, T) error
	read    func(unsafe.Pointer) (T, error)
}

func scalarBindingCodec[T any]() (bindingCodec[T], error) {
	var out bindingCodec[T]
	typ := reflect.TypeFor[T]()
	value := func() reflect.Value { return reflect.New(typ).Elem() }
	switch typ.Kind() {
	case reflect.Bool:
		out.mangled = "Sb"
		out.write = func(p unsafe.Pointer, v T) error {
			*(*bool)(p) = reflect.ValueOf(v).Bool()
			return nil
		}
		out.read = func(p unsafe.Pointer) (T, error) {
			v := value()
			v.SetBool(*(*bool)(p))
			return v.Interface().(T), nil
		}
	case reflect.Int:
		out.mangled = "Si"
		out.write = func(p unsafe.Pointer, v T) error {
			*(*int)(p) = int(reflect.ValueOf(v).Int())
			return nil
		}
		out.read = func(p unsafe.Pointer) (T, error) {
			v := value()
			v.SetInt(int64(*(*int)(p)))
			return v.Interface().(T), nil
		}
	case reflect.Float64:
		out.mangled = "Sd"
		out.write = func(p unsafe.Pointer, v T) error {
			*(*float64)(p) = reflect.ValueOf(v).Float()
			return nil
		}
		out.read = func(p unsafe.Pointer) (T, error) {
			v := value()
			v.SetFloat(*(*float64)(p))
			return v.Interface().(T), nil
		}
	case reflect.String:
		out.mangled = "SS"
		out.write = func(p unsafe.Pointer, v T) error {
			str, err := swiftstring.FromUTF8(reflect.ValueOf(v).String())
			if err != nil {
				return err
			}
			*(*swiftstring.String)(p) = str
			return nil
		}
		out.read = func(p unsafe.Pointer) (T, error) {
			str, err := (*swiftstring.String)(p).GoString()
			v := value()
			v.SetString(str)
			return v.Interface().(T), err
		}
	default:
		return bindingCodec[T]{}, fmt.Errorf("unsupported binding value type %s", typ)
	}
	return out, nil
}

// swiftBinding materializes a two-way SwiftUI binding tracked by s.
// Bool, Int, Double and String use Go bool, int, float64 and string, including
// named types with those underlying types. Swift can retain the callbacks
// beyond s.Close, so custom getter and setter functions must be concurrency-safe.
func (b Binding[T]) swiftBinding(s *Scope) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("swiftui: Binding.SwiftBinding: nil scope")
	}
	codec, err := scalarBindingCodec[T]()
	if err != nil {
		return nil, fmt.Errorf("swiftui: Binding.SwiftBinding: %w", err)
	}
	lib := s.lib.SwiftLibrary()
	meta, err := lib.TypeByMangledName(codec.mangled)
	if err != nil {
		return nil, fmt.Errorf("swiftui: Binding metadata: %w", err)
	}
	initial := b.Get()
	seed, err := lib.NewValue(meta, func(p unsafe.Pointer) error { return codec.write(p, initial) })
	if err != nil {
		return nil, fmt.Errorf("swiftui: Binding seed: %w", err)
	}
	defer seed.Close()
	sb, err := s.lib.Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
		Fallback: swiftValue{seed},
		BuildOwned: func() (swiftuibind.SwiftValue, error) {
			current := b.Get()
			v, err := lib.NewValue(meta, func(p unsafe.Pointer) error { return codec.write(p, current) })
			if err != nil {
				return nil, err
			}
			return swiftValue{v}, nil
		},
	}, func(p unsafe.Pointer) error {
		v, err := codec.read(p)
		if err != nil {
			return err
		}
		b.Set(v)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("swiftui: Binding.init(get:set:): %w", err)
	}
	s.Track(sb)
	return sb, nil
}
