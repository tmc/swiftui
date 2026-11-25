//go:build darwin && arm64

package swiftui_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestNavigationPathVisible(t *testing.T) {
	// AppKit owns process-wide focus and window state. Keep the visible
	// fixture's application session separate from the package test runner.
	const child = "SWIFTUI_TEST_NAVIGATION_PATH_VISIBLE_CHILD"
	if os.Getenv(child) != "1" {
		bin, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), bin, "-test.run=^TestNavigationPathVisible$", "-test.v", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), child+"=1")
		// Inherit dyld's stderr so the package image gate sees the child.
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("fresh NavigationPath process: %v\n%s", err, out)
		}
		t.Logf("fresh NavigationPath process:\n%s", out)
		return
	}
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "finishLaunching")
		before := swiftclosure.EscapingContextsLive()
		defer func() {
			if after := swiftclosure.EscapingContextsLive(); after != before {
				t.Errorf("native closure contexts after app teardown = %d, want %d", after, before)
			}
		}()
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		path, err := ui.NewNavigationPath()
		if err != nil {
			return err
		}
		defer path.Close()
		want := "First seeded route — 雨☂"
		if err := path.Append(want); err != nil {
			return err
		}
		call, err := lib.SwiftLibrary().Bind(swiftcall.Plan{
			Symbol: "$s7SwiftUI13DismissActionV14callAsFunctionyyF",
			Self:   swiftcall.SelfPointer,
		})
		if err != nil {
			return err
		}
		var dismiss *swiftgo.Value
		var bodyErr, clickErr error
		var got string
		var clicks int
		navBack := func() {
			clicks++
			copy, err := dismiss.Clone()
			if err != nil {
				clickErr = err
				return
			}
			defer copy.Close()
			_, clickErr = call.ExecuteOn(copy, 0, nil)
		}
		targetClass, err := navigationBackTarget()
		if err != nil {
			return err
		}
		target := send(objc.ID(targetClass), "new")
		defer send(target, "release")
		navigationBackActions.Store(target, navBack)
		defer navigationBackActions.Delete(target)
		backButton, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
			Make: func() (objc.ID, error) {
				title := send(class("NSString"), "stringWithUTF8String:", "Back")
				button := send(class("NSButton"), "buttonWithTitle:target:action:", title, target, objc.RegisterName("navigateBack:"))
				return send(button, "retain"), nil
			},
		})
		if err != nil {
			return err
		}
		defer backButton.Close()
		destination, err := ui.NewGoViewWithLib(lib, func(c *ui.BodyContext) ui.Viewable {
			env, err := ui.BodyContextEnvironment(c)
			if err != nil {
				bodyErr = err
				return ui.Empty()
			}
			action := env.Dismiss()
			if action == nil {
				bodyErr = errors.New("native destination has no dismiss action")
				return ui.Empty()
			}
			defer action.Close()
			copy, err := action.SwiftValue().Clone()
			if err != nil {
				bodyErr = err
				return ui.Empty()
			}
			_ = dismiss.Close()
			dismiss = copy
			return ui.VStack(
				ui.TextField("Destination", ui.ConstantBinding(got)).FrameSize(240, 30),
				ui.VStack(backButton).FrameSize(220, 40),
			).Spacing(10).FrameSize(360, 240)
		})
		if err != nil {
			return err
		}
		defer destination.Close()
		defer func() { _ = dismiss.Close() }()
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			return ui.NavigationStackPath(path, ui.Text("Native root").NavigationDestination(func(route string) ui.Viewable {
				got = route
				return destination
			}))
		})
		if err != nil {
			return err
		}
		defer host.Close()
		options := lib.NSHostingSizingOptions().NewRawValue(0)
		if options == nil {
			return lib.Err()
		}
		defer options.Close()
		if err := ui.HostController(host).SetSizingOptions(options); err != nil {
			return err
		}
		controller, err := ui.HostController(host).SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
			return *(*objc.ID)(ptr), nil
		})
		if err != nil {
			return err
		}
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{120, 120, 360, 240}, uint(1|2|4), uint(2), false)
		if win == 0 {
			return errors.New("could not create native window")
		}
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentViewController:", controller)
		defer send(win, "setContentViewController:", objc.ID(0))
		send(win, "setContentSize:", swiftuibind.CGSize{Width: 360, Height: 240})
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		if !objc.Send[bool](win, objc.RegisterName("isVisible")) {
			return errors.New("native window not visible")
		}

		fieldValue := func() string {
			for _, field := range findViews(root, "NSTextField") {
				text := send(field, "stringValue")
				return objc.Send[string](text, objc.RegisterName("UTF8String"))
			}
			return ""
		}
		wait := func(ok func() bool) bool {
			for range 20 {
				send(root, "layoutSubtreeIfNeeded")
				pumpAppKit()
				if ok() {
					return true
				}
			}
			return false
		}
		back := func(n int) error {
			if !wait(func() bool { return got == want && fieldValue() == want && dismiss != nil }) {
				return fmt.Errorf("native destination got %q, text field %q, body error %v", got, fieldValue(), bodyErr)
			}
			t.Logf("native destination displayed %q, path depth %d", got, path.Count())
			var button objc.ID
			for _, v := range findViews(root, "NSButton") {
				title := send(v, "title")
				if objc.Send[string](title, objc.RegisterName("UTF8String")) == "Back" {
					button = v
					break
				}
			}
			if button == 0 {
				return errors.New("native Back NSButton was not mounted")
			}
			send(button, "performClick:", objc.ID(0))
			if !wait(func() bool { return path.Count() == 0 && fieldValue() == "" }) {
				return fmt.Errorf("native DismissAction left path depth %d and field %q (clicks=%d err=%v)", path.Count(), fieldValue(), clicks, clickErr)
			}
			if clicks != n || clickErr != nil {
				return fmt.Errorf("native Back click %d, error %v", clicks, clickErr)
			}
			t.Log("AppKit Back click invoked SDK DismissAction and SwiftUI wrote an empty path to Go")
			return nil
		}
		if err := back(1); err != nil {
			return err
		}
		want = "Second live Go append — 東京"
		if err := path.Append(want); err != nil {
			return err
		}
		if _, err := host.RenderIfDirty(); err != nil {
			return err
		}
		return back(2)
	})
}

var navigationBackActions sync.Map

var navigationBackTarget = sync.OnceValues(func() (objc.Class, error) {
	return objc.RegisterClass("TMCPureNavigationBackTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("navigateBack:"),
		Fn: func(target objc.ID, _ objc.SEL, _ objc.ID) {
			if action, ok := navigationBackActions.Load(target); ok {
				action.(func())()
			}
		},
	}})
})
