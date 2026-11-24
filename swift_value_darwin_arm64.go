//go:build darwin && arm64

package swiftui

import (
	"unsafe"

	"github.com/tmc/swiftgo"
)

// copySwiftValue uses the value witness to transfer a separate owned copy
// between generated libraries, each with its own runtime.
func copySwiftValue(target *swiftgo.Library, source *swiftgo.Value) (*swiftgo.Value, error) {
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
