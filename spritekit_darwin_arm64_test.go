//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestSpriteViewNative(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		if _, err := purego.Dlopen("/System/Library/Frameworks/SpriteKit.framework/SpriteKit", purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return err
		}
		send(class("NSApplication"), "sharedApplication")
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		if v, err := ui.NewSpriteView(0); v != nil || err == nil {
			return fmt.Errorf("nil scene returned %v, %v", v, err)
		}
		objcLib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			return err
		}
		defer purego.Dlclose(objcLib)
		var initWeak, storeWeak func(*uintptr, objc.ID) objc.ID
		var loadWeakRetained func(*uintptr) objc.ID
		var destroyWeak func(*uintptr)
		purego.RegisterLibFunc(&initWeak, objcLib, "objc_initWeak")
		purego.RegisterLibFunc(&storeWeak, objcLib, "objc_storeWeak")
		purego.RegisterLibFunc(&loadWeakRetained, objcLib, "objc_loadWeakRetained")
		purego.RegisterLibFunc(&destroyWeak, objcLib, "objc_destroyWeak")
		weak := new([2]uintptr)
		var pinned runtime.Pinner
		pinned.Pin(weak)
		defer pinned.Unpin()
		for i := range weak {
			initWeak(&weak[i], 0)
			defer destroyWeak(&weak[i])
		}
		for _, tc := range []struct {
			name string
			make func(scene objc.ID) (*ui.SpriteView, error)
		}{
			{"scene", ui.NewSpriteView},
			{"transition", func(scene objc.ID) (*ui.SpriteView, error) {
				transition := send(class("SKTransition"), "fadeWithDuration:", 0.25)
				if transition == 0 {
					return nil, fmt.Errorf("SKTransition.fade returned nil")
				}
				storeWeak(&weak[1], transition)
				return ui.NewSpriteViewWithTransition(scene, transition)
			}},
			{"options", func(scene objc.ID) (*ui.SpriteView, error) {
				return ui.NewSpriteViewWithOptions(scene, true, 24)
			}},
		} {
			casePool := send(class("NSAutoreleasePool"), "new")
			err := func() error {
				defer send(casePool, "drain")
				scene := send(send(class("SKScene"), "alloc"), "initWithSize:", swiftuibind.CGSize{Width: 128, Height: 96})
				if scene == 0 {
					return fmt.Errorf("init SKScene returned nil")
				}
				storeWeak(&weak[0], scene)
				v, err := tc.make(scene)
				send(scene, "release")
				if err != nil {
					return err
				}
				defer v.Close()
				host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
					return ui.VStack(ui.Text("SpriteKit"), v)
				})
				if err != nil {
					return err
				}
				defer host.Close()
				root, err := hostingView(host)
				if err != nil {
					return err
				}
				size := objc.Send[swiftuibind.CGSize](root, objc.RegisterName("fittingSize"))
				if size.Width <= 0 || size.Height <= 0 {
					return fmt.Errorf("invalid host fitting size: %+v", size)
				}
				if err := v.Close(); err != nil {
					return err
				}
				return v.Close()
			}()
			if err != nil {
				return fmt.Errorf("%s: %w", tc.name, err)
			}
			for i, name := range []string{"scene", "transition"} {
				if leaked := loadWeakRetained(&weak[i]); leaked != 0 {
					send(leaked, "release")
					return fmt.Errorf("%s: SpriteView kept %s alive after host close", tc.name, name)
				}
			}
		}
		return nil
	})
}
