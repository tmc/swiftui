//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
)

// WithAnimation updates state on the app's main thread and renders a dirty
// host while SwiftUI's animation transaction is active. A call from another
// goroutine requires an active App. The update must not close h, render it
// directly, or call WithAnimation on it recursively.
func (h *Host) WithAnimation(animation Animation, update func()) error {
	if h == nil || h.closed.Load() {
		return swiftgo.ErrClosed
	}
	if update == nil {
		return fmt.Errorf("swiftui: missing animation update")
	}
	var updateErr error
	err := runOnAppMain(func() {
		if h.closed.Load() {
			updateErr = swiftgo.ErrClosed
			return
		}
		scope := newScope(h.lib)
		defer scope.Close()
		updateErr = withAnimation(scope, animation, func() error {
			update()
			_, err := h.RenderIfDirty()
			return err
		})
	})
	return errors.Join(err, updateErr)
}

// Compiler specialization of withAnimation<Result> at Result == Void.
// SIL gives a borrowed Animation? and a nonescaping, throwing thick
// closure. arm64 IR lowers these to x0 and x1/x2 respectively, followed
// by Void metadata in x3, the zero-size result in x8 and swift error x21.
var withAnimationPlan = swiftcall.Plan{
	Symbol: "$s7SwiftUI13withAnimationyxAA0D0VSg_xyKXEtKlF",
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 0, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 1, Stack: -1, Width: 8, Align: 8, Count: 2},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 3, Stack: -1, Width: 8, Align: 8},
	},
	IndirectResult: true,
	Throws:         true,
}

func withAnimation(scope *Scope, animation Animation, update func() error) error {
	anim, err := animation.materialize(scope)
	if err != nil {
		return err
	}
	lib := scope.lib.SwiftLibrary()
	animationType, err := lib.TypeByAccessor("$s7SwiftUI9AnimationVMa")
	if err != nil {
		return err
	}
	var value *swiftgo.Value
	if anim != nil {
		value = anim.SwiftValue()
	}
	optional, err := lib.WrapOptionalValue(animationType, value)
	if err != nil {
		return err
	}
	defer optional.Destroy()
	if optional.Type().Layout().Size != 8 {
		return fmt.Errorf("swiftui: optional animation does not fit one arm64 register")
	}
	rt, err := lib.Runtime()
	if err != nil {
		return err
	}
	void, err := rt.TupleType()
	if err != nil {
		return err
	}
	call, err := lib.Bind(withAnimationPlan)
	if err != nil {
		return err
	}
	var updateErr error
	loan, err := swiftclosure.LendThrowingFrameFunc(func(*swiftclosure.Frame) error {
		updateErr = update()
		return nil
	})
	if err != nil {
		return err
	}
	defer loan.Return()
	var emptyResult uint64
	var pin runtime.Pinner
	pin.Pin(&emptyResult)
	defer pin.Unpin()
	args := []swiftcall.Arg{
		swiftcall.Int(*(*uintptr)(optional.Pointer())),
		{Lo: loan.Function(), Hi: loan.Context()},
	}
	_, err = call.Execute(0, uintptr(unsafe.Pointer(&emptyResult)), args, void.Pointer())
	runtime.KeepAlive(optional)
	return errors.Join(err, loan.Err(), updateErr)
}
