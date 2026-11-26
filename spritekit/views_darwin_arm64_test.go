//go:build darwin && arm64

package spritekit_test

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/spritekit"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func send(id objc.ID, sel string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(sel), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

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
		if v, err := spritekit.NewView(0); v != nil || err == nil {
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
			make func(scene objc.ID) (*spritekit.SpriteView, error)
		}{
			{"scene", spritekit.NewView},
			{"transition", func(scene objc.ID) (*spritekit.SpriteView, error) {
				transition := send(class("SKTransition"), "fadeWithDuration:", 0.25)
				if transition == 0 {
					return nil, fmt.Errorf("SKTransition.fade returned nil")
				}
				storeWeak(&weak[1], transition)
				return spritekit.NewViewWithTransition(scene, transition)
			}},
			{"options", func(scene objc.ID) (*spritekit.SpriteView, error) {
				return spritekit.NewViewWithOptions(scene, true, 24)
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
				host, err := swiftui.NewHost(func() swiftui.Viewable {
					return swiftui.VStack(swiftui.Text("SpriteKit"), v.View())
				})
				if err != nil {
					return err
				}
				defer host.Close()
				root, err := host.NSView()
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
