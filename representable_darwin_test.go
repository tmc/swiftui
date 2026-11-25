//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestNativeViewRegistration(t *testing.T) {
	runOnMain(t, func() error {
		v, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
			Make: func() (objc.ID, error) { return 0, fmt.Errorf("unexpected native call") },
		})
		if err != nil {
			return err
		}
		return v.Close()
	})
}

var trackedNativeViewDeallocs int
var trackedNativeViewClass = sync.OnceValues(func() (objc.Class, error) {
	return objc.RegisterClass("TMCPureTrackedRepresentableView", objc.GetClass("NSTextField"), nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("dealloc"),
		Fn: func(obj objc.ID, cmd objc.SEL) {
			trackedNativeViewDeallocs++
			obj.SendSuper(cmd)
		},
	}})
})

func TestNativeViewSwiftUILifecycle(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		if send(class("NSApplication"), "sharedApplication") == 0 {
			return fmt.Errorf("AppKit application unavailable")
		}
		trackedClass, err := trackedNativeViewClass()
		if err != nil {
			return err
		}
		pool := send(class("NSAutoreleasePool"), "new")
		defer func() {
			if pool != 0 {
				send(pool, "drain")
			}
		}()
		deallocs := trackedNativeViewDeallocs
		var made, updates, dismantled int
		var identity objc.ID
		v, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
			Make: func() (objc.ID, error) {
				made++
				identity = send(objc.ID(trackedClass), "new")
				return identity, nil
			},
			Update: func(view objc.ID) error {
				if view != identity {
					return fmt.Errorf("update changed native identity: %x vs %x", view, identity)
				}
				updates++
				return nil
			},
			Dismantle: func(view objc.ID) {
				if view == identity {
					dismantled++
				}
			},
		})
		if err != nil {
			return err
		}
		defer v.Close()
		show := true
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			if show {
				return ui.VStack(ui.Text("Native view"), v)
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
		if err := host.Render(); err != nil {
			return err
		}
		if made != 1 || updates == 0 || !contains(findViews(root, "NSTextField"), identity) {
			return fmt.Errorf("native NSView absent from SwiftUI graph: made=%d updates=%d identity=%x", made, updates, identity)
		}
		if err := v.Close(); err == nil {
			return fmt.Errorf("closed a mounted native view")
		}
		before := updates
		if err := host.Render(); err != nil {
			return err
		}
		if made != 1 || updates <= before || !contains(findViews(root, "NSTextField"), identity) {
			return fmt.Errorf("SwiftUI update did not preserve native identity: made=%d updates=%d previous=%d", made, updates, before)
		}
		show = false
		if err := host.Render(); err != nil {
			return err
		}
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", (50 * time.Millisecond).Seconds())
		send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		if dismantled != 1 || contains(findViews(root, "NSTextField"), identity) {
			return fmt.Errorf("unmount did not dismantle native view once: dismantled=%d", dismantled)
		}
		if err := v.Err(); err != nil {
			return err
		}
		if err := host.Close(); err != nil {
			return err
		}
		send(pool, "drain")
		pool = 0
		if trackedNativeViewDeallocs != deallocs+1 {
			return fmt.Errorf("native view deallocation count = %d, want one", trackedNativeViewDeallocs-deallocs)
		}
		return v.Close()
	})
}

func TestNativeViewIndependentMounts(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		if send(class("NSApplication"), "sharedApplication") == 0 {
			return fmt.Errorf("AppKit application unavailable")
		}
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		type mount struct {
			view *ui.NativeView
			host *ui.Host
			id   objc.ID
			show bool
			done int
		}
		var views [2]mount
		for i := range views {
			m := &views[i]
			m.show = true
			view, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
				Make: func() (objc.ID, error) {
					m.id = send(class("NSTextField"), "new")
					return m.id, nil
				},
				Update: func(obj objc.ID) error {
					if obj != m.id {
						return fmt.Errorf("update dispatched to wrong mount")
					}
					return nil
				},
				Dismantle: func(obj objc.ID) {
					if obj == m.id {
						m.done++
					}
				},
			})
			if err != nil {
				return err
			}
			m.view = view
			defer m.view.Close()
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				if m.show {
					return view
				}
				return ui.Text("Unmounted")
			})
			if err != nil {
				return err
			}
			m.host = host
			defer m.host.Close()
		}
		if views[0].id == 0 || views[1].id == 0 || views[0].id == views[1].id {
			return fmt.Errorf("distinct hosts did not mount distinct NSViews")
		}
		for i := range views {
			m := &views[i]
			m.show = false
			if err := m.host.Render(); err != nil {
				return err
			}
			until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05)
			send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
			if m.done != 1 || views[1-i].done != i {
				return fmt.Errorf("coordinator dispatched dismantle to wrong mount")
			}
			if err := m.view.Err(); err != nil {
				return err
			}
		}
		return nil
	})
}
