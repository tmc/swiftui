//go:build darwin && arm64

package swiftui

import (
	"errors"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Menu creates a SwiftUI dropdown menu with a text label and view content.
func Menu(label string, content Viewable) View {
	return MenuView(Text(label), content)
}

// MenuView creates a SwiftUI dropdown menu with a custom label and view content.
func MenuView(label, content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		c, err := eraseBuilderView(s, content)
		if err != nil {
			return nil, err
		}
		l, err := eraseBuilderView(s, label)
		if err != nil {
			return nil, err
		}
		cLend, err := lendFixedView(c)
		if err != nil {
			return nil, err
		}
		defer cLend.Close()
		lLend, err := lendFixedView(l)
		if err != nil {
			return nil, err
		}
		defer lLend.Close()
		meta, err := l.SwiftType()
		if err != nil {
			return nil, err
		}
		proto, err := s.lib.ViewProtocol()
		if err != nil {
			return nil, err
		}
		witness, err := meta.WitnessTable(proto)
		if err != nil {
			return nil, err
		}
		lib := s.lib.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		accessor, err := lib.Resolve("$s7SwiftUI4MenuVMa")
		if err != nil {
			return nil, err
		}
		result, err := rt.InstantiateGeneric(accessor, meta.Pointer(), meta.Pointer(), witness, witness)
		if err != nil {
			return nil, err
		}
		call, err := lib.Bind(menuViewPlan)
		if err != nil {
			return nil, err
		}
		out, err := lib.NewValue(result, func(dst unsafe.Pointer) error {
			args := []swiftcall.Arg{builderArg(cLend), builderArg(lLend)}
			_, err := call.Execute(0, uintptr(dst), args, meta.Pointer(), meta.Pointer(), witness, witness)
			return err
		})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		if err := errors.Join(cLend.Err(), lLend.Err()); err != nil {
			return nil, err
		}
		return swiftValue{out}, nil
	}}
}

func eraseBuilderView(s *Scope, source Viewable) (*swiftuibind.AnyView, error) {
	if source == nil {
		source = Empty()
	}
	value, err := source.view().materialize(s)
	if err != nil {
		return nil, err
	}
	out, err := s.lib.AnyView().New(value)
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}

func lendFixedView(value swiftuibind.SwiftValue) (*swiftclosure.Escaping, error) {
	typ, err := value.SwiftType()
	if err != nil {
		return nil, err
	}
	copyValue := func(dst unsafe.Pointer) error {
		return value.SwiftValue().Borrow(func(src unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
	}
	return swiftclosure.LendEscapingValueResultFunc(typ, copyValue, copyValue)
}

func builderArg(closure *swiftclosure.Escaping) swiftcall.Arg {
	return swiftcall.Arg{Kind: swiftcall.KindInt, Lo: closure.Function(), Hi: closure.Context()}
}

var menuViewPlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI4MenuV7content5labelACyxq_Gq_yXE_xyXEtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 5, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 6, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 7, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}
