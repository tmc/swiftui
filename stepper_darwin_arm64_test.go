//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestStepperNativeBounds(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		baseline := swiftclosure.EscapingContextsLive()
		pool := send(class("NSAutoreleasePool"), "new")
		err = exerciseStepper(lib)
		send(pool, "drain")
		if err != nil {
			return err
		}
		for i := 0; i < 5 && swiftclosure.EscapingContextsLive() != baseline; i++ {
			pool := send(class("NSAutoreleasePool"), "new")
			pumpAppKit()
			send(pool, "drain")
		}
		if live := swiftclosure.EscapingContextsLive(); live != baseline {
			return fmt.Errorf("native Stepper teardown kept %d closure contexts, want %d", live, baseline)
		}
		return nil
	})
}

func exerciseStepper(lib *swiftuibind.Library) error {
	count := ui.NewState(1)
	setters := 0
	control := ui.Stepper("Count", ui.NewBinding(count.Get, func(value int) {
		setters++
		count.Set(value)
	}), 1, 3)
	host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return control.FrameSize(240, 80) })
	if err != nil {
		return err
	}
	defer host.Close()
	view, err := hostingView(host)
	if err != nil {
		return err
	}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		nsRect{0, 0, 240, 80}, uint(1), uint(2), false)
	send(win, "setReleasedWhenClosed:", false)
	defer send(win, "release")
	defer send(win, "close")
	send(win, "setContentView:", view)
	defer send(win, "setContentView:", objc.ID(0))
	send(win, "makeKeyAndOrderFront:", objc.ID(0))
	pumpAppKit()

	for _, tc := range []struct {
		action         string
		count, setters int
	}{
		{"AXDecrement", 1, 0},
		{"AXIncrement", 2, 1},
		{"AXIncrement", 3, 2},
		{"AXIncrement", 3, 2},
		{"AXDecrement", 2, 3},
		{"AXDecrement", 1, 4},
		{"AXDecrement", 1, 4},
	} {
		changed := tc.count != count.Get()
		if err := performStepperAction(tc.action, changed); err != nil {
			return err
		}
		if got, calls := count.Get(), setters; got != tc.count || calls != tc.setters {
			return fmt.Errorf("%s set %d in %d calls, want %d in %d calls", tc.action, got, calls, tc.count, tc.setters)
		}
		if rendered, err := host.RenderIfDirty(); err != nil || rendered != changed {
			return fmt.Errorf("stepper action %s rendered=%t error=%v, want rendered=%t", tc.action, rendered, err, changed)
		}
	}
	return nil
}

func performStepperAction(name string, enabled bool) error {
	done := make(chan error, 1)
	go func() { done <- stepperAXAction(name, enabled) }()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case err := <-done:
			return err
		case <-deadline:
			return fmt.Errorf("native stepper accessibility query did not finish")
		default:
			pumpAppKit()
		}
	}
}

func stepperAXAction(name string, enabled bool) error {
	sys, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(sys)
	var app func(int32) objc.ID
	var attr func(objc.ID, objc.ID, *objc.ID) int32
	var action func(objc.ID, objc.ID) int32
	var stringRef func(objc.ID, string, uint32) objc.ID
	var release func(objc.ID)
	purego.RegisterLibFunc(&app, sys, "AXUIElementCreateApplication")
	purego.RegisterLibFunc(&attr, sys, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&action, sys, "AXUIElementPerformAction")
	purego.RegisterLibFunc(&stringRef, purego.RTLD_DEFAULT, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CFRelease")
	const utf8 = 0x08000100
	childrenAttr := stringRef(0, "AXChildren", utf8)
	defer release(childrenAttr)
	roleAttr := stringRef(0, "AXRole", utf8)
	defer release(roleAttr)
	actionName := stringRef(0, name, utf8)
	defer release(actionName)
	root := app(int32(os.Getpid()))
	defer release(root)
	var roles []string
	var visit func(objc.ID, int) (bool, int32)
	visit = func(node objc.ID, depth int) (bool, int32) {
		var role objc.ID
		if attr(node, roleAttr, &role) == 0 {
			label := objc.Send[string](role, objc.RegisterName("UTF8String"))
			release(role)
			roles = append(roles, label)
			if label == "AXIncrementor" {
				return true, action(node, actionName)
			}
		}
		if depth == 12 {
			return false, 0
		}
		var children objc.ID
		if attr(node, childrenAttr, &children) != 0 {
			return false, 0
		}
		defer release(children)
		for i, n := uint(0), objc.Send[uint](children, objc.RegisterName("count")); i < n; i++ {
			if found, status := visit(send(children, "objectAtIndex:", i), depth+1); found {
				return true, status
			}
		}
		return false, 0
	}
	found, status := visit(root, 0)
	if !found {
		return fmt.Errorf("native accessibility tree has no Stepper incrementor among %v", roles)
	}
	const unsupported = -25206 // kAXErrorActionUnsupported
	if status != 0 && (enabled || status != unsupported) {
		return fmt.Errorf("native Stepper %s returned AX status %d", name, status)
	}
	return nil
}
