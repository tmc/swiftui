//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestExternalNativeViewOwnership(t *testing.T) {
	for _, mode := range []string{"transfer", "borrow"} {
		t.Run(mode, func(t *testing.T) {
			runOnMain(t, func() error {
				lib, err := swiftui.Open()
				if err != nil {
					return err
				}
				defer lib.Close()
				viewClass, err := trackedNativeViewClass()
				if err != nil {
					return err
				}
				pool := send(class("NSAutoreleasePool"), "new")
				defer func() {
					if pool != 0 {
						send(pool, "drain")
					}
				}()
				before := trackedNativeViewDeallocs
				raw := send(objc.ID(viewClass), "new")
				owned := raw
				defer func() {
					if owned != 0 {
						send(owned, "release")
					}
				}()
				show := ui.NewState(true)
				var dismantled int
				mounted, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
					Make: func() (objc.ID, error) {
						if mode == "borrow" {
							return send(raw, "retain"), nil
						}
						if owned == 0 {
							return 0, fmt.Errorf("external view was transferred already")
						}
						owned = 0
						return raw, nil
					},
					Dismantle: func(view objc.ID) {
						if view == raw {
							dismantled++
						}
					},
				})
				if err != nil {
					return err
				}
				defer mounted.Close()
				host, err := ui.NewHost(lib, func() ui.Viewable {
					if show.Get() {
						return ui.VStack(ui.Text("External NSView"), mounted)
					}
					return ui.Text("Unmounted")
				})
				if err != nil {
					return err
				}
				defer host.Close()
				root, err := hostingView(host)
				if err != nil {
					return err
				}
				if !contains(findViews(root, "NSTextField"), raw) {
					return fmt.Errorf("original external view not mounted")
				}
				show.Set(false)
				if err := host.Render(); err != nil {
					return err
				}
				until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05)
				send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
				if dismantled != 1 || contains(findViews(root, "NSTextField"), raw) {
					return fmt.Errorf("external view did not dismantle exactly once")
				}
				if err := mounted.Close(); err != nil {
					return err
				}
				if err := host.Close(); err != nil {
					return err
				}
				send(pool, "drain")
				pool = 0
				want := before + 1
				if mode == "borrow" {
					if trackedNativeViewDeallocs != before {
						return fmt.Errorf("SwiftUI released the caller's borrowed view")
					}
					send(owned, "release")
					owned = 0
				}
				if trackedNativeViewDeallocs != want {
					return fmt.Errorf("expected one deallocation, got %d", trackedNativeViewDeallocs-before)
				}
				return nil
			})
		})
	}
}
