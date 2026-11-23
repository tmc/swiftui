//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestPresentationScopeCollection(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		pool := send(class("NSAutoreleasePool"), "new")
		defer func() {
			if pool != 0 {
				send(pool, "drain")
			}
		}()
		before := swiftclosure.EscapingContextsLive()
		presented := ui.ConstantBinding(false)
		view := ui.Text("Anchor").Sheet(presented, ui.Text("Sheet")).Popover(presented, ui.Text("Popover"))
		host, err := ui.NewHost(lib, func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		for i := 0; i < 12; i++ {
			if err := host.Render(); err != nil {
				return err
			}
		}
		if err := host.Close(); err != nil {
			return err
		}
		send(pool, "drain")
		pool = 0
		if !waitPresentation(func() bool { return swiftclosure.EscapingContextsLive() <= before }) {
			return fmt.Errorf("SwiftUI kept presentation callbacks after tearing down the host")
		}
		return nil
	})
	// The callback snapshots can now be collected. Exercise the pinned
	// value's cleanup explicitly instead of relying on a later test's GC.
	for i := 0; i < 3; i++ {
		runtime.GC()
		runtime.Gosched()
	}
}
