//go:build darwin && arm64

package pure

import (
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftstring"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// NavigationDestination registers a builder for string entries in a native
// navigation stack. SwiftUI calls build with the string from its path.
func (v View) NavigationDestination(build func(string) Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		base, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		lib := s.lib.SwiftLibrary()
		baseType, err := base.SwiftType()
		if err != nil {
			return nil, err
		}
		stringType, err := lib.TypeByMangledName("SS")
		if err != nil {
			return nil, err
		}
		fallback, err := eraseBuilderView(s, nil)
		if err != nil {
			return nil, err
		}
		anyType, err := fallback.SwiftType()
		if err != nil {
			return nil, err
		}
		viewProto, err := s.lib.ViewProtocol()
		if err != nil {
			return nil, err
		}
		hashProto, err := s.lib.Protocol("$sSHMp")
		if err != nil {
			return nil, err
		}
		baseWitness, err := baseType.WitnessTable(viewProto)
		if err != nil {
			return nil, err
		}
		stringWitness, err := stringType.WitnessTable(hashProto)
		if err != nil {
			return nil, err
		}
		anyWitness, err := anyType.WitnessTable(viewProto)
		if err != nil {
			return nil, err
		}
		hidden := []uintptr{baseType.Pointer(), stringType.Pointer(), anyType.Pointer(), baseWitness, stringWitness, anyWitness}
		descriptor, err := lib.Resolve(navigationDestinationPlan.Symbol + "QOMQ")
		if err != nil {
			return nil, err
		}
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		outType, err := rt.OpaqueType(descriptor, hidden, 0)
		if err != nil {
			return nil, err
		}
		call, err := lib.Bind(navigationDestinationPlan)
		if err != nil {
			return nil, err
		}

		fixed, err := copyDestinationFallback(fallback.SwiftValue())
		if err != nil {
			return nil, err
		}
		bindings := s.lib
		closure, err := swiftclosure.LendEscapingValueFunc(stringType, anyType, swiftclosure.Borrow, fixed.copy, func(dst, src unsafe.Pointer) error {
			if build == nil {
				return fixed.copy(dst)
			}
			route, err := (*swiftstring.String)(src).GoString()
			if err != nil {
				return err
			}
			scope := NewScope(bindings)
			defer scope.Close()
			destination, err := eraseBuilderView(scope, build(route))
			if err != nil {
				return err
			}
			return destination.SwiftValue().Borrow(func(value unsafe.Pointer) error {
				return anyType.Copy(dst, value)
			})
		})
		if err != nil {
			return nil, err
		}
		defer closure.Close()
		out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
			_, err := call.ExecuteOn(base.SwiftValue(), uintptr(dst),
				[]swiftcall.Arg{swiftcall.Int(stringType.Pointer()), builderArg(closure)}, hidden...)
			return err
		})
		if err != nil {
			return nil, err
		}
		closure.Detach()
		s.Track(out)
		return swiftValue{out}, nil
	}}
}

// The SDK compiler passes the thick argument metatype, borrowed closure pair,
// the three metadata words and the corresponding three witnesses in order.
// The receiver is swiftself and the opaque result is indirect.
var navigationDestinationPlan = swiftcall.Plan{
	Symbol: "$s7SwiftUI4ViewPAAE21navigationDestination3for11destinationQrqd__m_qd_0_qd__ctSHRd__AaBRd_0_r0_lF",
	Self:   swiftcall.SelfPointer, IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 5, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 6, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 7, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: -1, Stack: 0},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

type destinationFallback struct {
	value *swiftgo.Value
}

func copyDestinationFallback(v *swiftgo.Value) (*destinationFallback, error) {
	// The callback can outlive its source render scope. Keep the fallback
	// in the process library and release it after Swift ARC drops the callback.
	lib := swiftui.Default().SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeFromPointer(v.Type().Pointer())
	if err != nil {
		return nil, err
	}
	value, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return v.Borrow(func(src unsafe.Pointer) error { return typ.Copy(dst, src) })
	})
	if err != nil {
		return nil, err
	}
	fallback := &destinationFallback{value}
	runtime.AddCleanup(fallback, func(v *swiftgo.Value) { _ = v.Close() }, value)
	return fallback, nil
}

func (f *destinationFallback) copy(dst unsafe.Pointer) error {
	typ := f.value.Type()
	err := f.value.Borrow(func(src unsafe.Pointer) error { return typ.Copy(dst, src) })
	runtime.KeepAlive(f)
	return err
}
