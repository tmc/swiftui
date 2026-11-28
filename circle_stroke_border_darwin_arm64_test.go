//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"
	"unsafe"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestCircleStrokeBorderOwnsStockOpaqueResult(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		first := ui.NewScope(lib)
		view := ui.Circle().StrokeBorder(1.2)
		rendered, err := ui.MaterializeView(view, first)
		if err != nil {
			first.Close()
			return err
		}
		original := rendered.SwiftValue()
		second := ui.NewScope(lib)
		defer second.Close()
		again, err := ui.MaterializeView(view, second)
		if err != nil {
			first.Close()
			return err
		}
		keep := again.SwiftValue()
		if original == keep || original.Type().Pointer() != keep.Type().Pointer() {
			first.Close()
			return fmt.Errorf("inset strokes did not have independent, matching native storage")
		}
		if err := first.Close(); err != nil {
			return err
		}
		if !original.Closed() || keep.Closed() {
			return fmt.Errorf("closing the first inset stroke affected independent native storage")
		}
		return keep.Borrow(func(_ unsafe.Pointer) error { return nil })
	})
}
