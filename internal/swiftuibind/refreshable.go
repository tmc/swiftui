//go:build darwin && arm64

package swiftuibind

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
)

var planRefreshable = swiftcall.Plan{
	Symbol:         "$s7SwiftUI4ViewPAAE11refreshable6actionQryyYaYbc_tF",
	Self:           swiftcall.SelfPointer,
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
	},
	Result: swiftcall.ResultSpec{
		Kind:      swiftcall.ResultNone,
		Ownership: swiftcall.OwnershipTake,
		Cleanup:   swiftcall.CleanupDestroy,
	},
}

// Refreshable calls Swift method SwiftUICore.View.refreshable(action:).
func (l *Library) Refreshable[SwiftgenSelf View](receiver SwiftgenSelf, action func()) (*SwiftOpaqueValue, error) {
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil refreshable action")
	}
	bp, err := l.bind(planRefreshable)
	if err != nil {
		return nil, err
	}
	called := false
	carg0, err := swiftclosure.LendEscapingAsyncVoidFunc(action)
	if err != nil {
		return nil, err
	}
	defer func() {
		if called {
			carg0.Detach()
		} else {
			carg0.Close()
		}
	}()
	args := []swiftcall.Arg{
		{Lo: carg0.Function(), Hi: carg0.Context(), Kind: swiftcall.KindInt},
	}
	genMeta0, genWT0, err := l.typeAndWitness(receiver, "$s7SwiftUI4ViewMp")
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{genMeta0.Pointer(), genWT0}
	gself, err := receiver.SwiftValue().Clone()
	if err != nil {
		return nil, err
	}
	defer gself.Close()
	selfPtr, err := gself.PointerFor(l.lib)
	if err != nil {
		return nil, err
	}
	retType, err := l.opaqueResultType("$s7SwiftUI4ViewPAAE11refreshable6actionQryyYaYbc_tFQOMQ", hidden)
	if err != nil {
		return nil, err
	}
	retVal, err := l.lib.NewValue(retType, func(dst unsafe.Pointer) error {
		called = true
		_, callErr := bp.Execute(uintptr(selfPtr), uintptr(dst), args, hidden...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return &SwiftOpaqueValue{value: retVal}, nil
}
