//go:build darwin && arm64

package swiftui_test

import (
	"errors"
	"fmt"
	"testing"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestWithAnimationTransaction(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		current, err := currentAnimation(lib.SwiftLibrary())
		if err != nil {
			return err
		}
		value := ui.NewState(0)
		var renderAnimated, updateAnimated bool
		var renderErr, updateErr error
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			renderAnimated, renderErr = current()
			return ui.Textf("Value %d", value.Get())
		})
		if err != nil {
			return err
		}
		defer host.Close()
		outside, err := current()
		if err != nil || outside || renderErr != nil || renderAnimated {
			return fmt.Errorf("ordinary update transaction: outside=%t initial=%t %v", outside, renderAnimated, errors.Join(err, renderErr))
		}
		for _, animated := range []bool{true, false, true} {
			animation := ui.AnimationNone
			if animated {
				animation = ui.LinearAnimation(0.25)
			}
			if err := host.WithAnimation(animation, func() {
				updateAnimated, updateErr = current()
				value.Set(value.Get() + 1)
			}); err != nil {
				return err
			}
			if err := errors.Join(updateErr, renderErr); err != nil {
				return err
			}
			if updateAnimated != animated || renderAnimated != animated {
				return fmt.Errorf("wanted %t ambient animation, update=%t render=%t", animated, updateAnimated, renderAnimated)
			}
			if after, err := current(); after || err != nil {
				return fmt.Errorf("animation leaked out of Swift call: %t %v", after, err)
			}
		}
		background := make(chan error, 1)
		go func() {
			background <- host.WithAnimation(ui.AnimationNone, func() {
				updateErr = fmt.Errorf("unexpected background update")
			})
		}()
		if err := <-background; !errors.Is(err, ui.ErrAppNotRunning) || updateErr != nil {
			return fmt.Errorf("background animation without an App: %v %v", err, updateErr)
		}
		if err := ui.WithAnimation(ui.AnimationDefault, func() {}); !errors.Is(err, ui.ErrAppNotRunning) {
			return fmt.Errorf("top-level WithAnimation without an App: %v", err)
		}
		if err := host.Close(); err != nil {
			return err
		}
		called := false
		err = host.WithAnimation(ui.LinearAnimation(0.25), func() { called = true })
		if called || !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("closed host called update=%t err=%v", called, err)
		}
		return nil
	})
}

// currentAnimation reads the SDK-exported transaction getter for the
// test oracle only. A separate Swift compiler probe declares the getter
// under its mangled name and reads Transaction.animation in Swift.
func currentAnimation(lib *swiftgo.Library) (func() (bool, error), error) {
	transactionType, err := lib.TypeByAccessor("$s7SwiftUI11TransactionVMa")
	if err != nil {
		return nil, err
	}
	optionalType, err := lib.TypeByMangledName("7SwiftUI9AnimationVSg")
	if err != nil {
		return nil, err
	}
	if transactionType.Layout().Size != 8 || optionalType.Layout().Size != 8 {
		return nil, fmt.Errorf("oracle expected one-word Transaction and Animation?")
	}
	result := swiftcall.ResultSpec{Kind: swiftcall.ResultInt}
	current, err := lib.Bind(swiftcall.Plan{
		Symbol: "$s7SwiftUI11TransactionV7currentACvgZ",
		Result: result,
	})
	if err != nil {
		return nil, err
	}
	animation, err := lib.Bind(swiftcall.Plan{
		Symbol: "$s7SwiftUI11TransactionV9animationAA9AnimationVSgvg",
		Args:   []swiftcall.ArgSpec{{Kind: swiftcall.KindInt, Reg: 0, Stack: -1, Width: 8, Align: 8}},
		Result: result,
	})
	if err != nil {
		return nil, err
	}
	return func() (bool, error) {
		transaction, err := current.Execute(0, 0, nil)
		if err != nil {
			return false, err
		}
		word := transaction.R1
		anim, err := animation.Execute(0, 0, []swiftcall.Arg{swiftcall.Int(word)})
		err = errors.Join(err, transactionType.Destroy(unsafe.Pointer(&word)))
		if err != nil {
			return false, err
		}
		optional := anim.R1
		present := optional != 0
		return present, optionalType.Destroy(unsafe.Pointer(&optional))
	}, nil
}
