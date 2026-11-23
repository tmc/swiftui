//go:build darwin && arm64

package pure

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

type windowRender struct {
	host *Host
	err  error
}

// Window creation, rendering and teardown run on the main thread. State
// updates can enqueue an ID from any thread, including after its route has
// been deleted. IDs are never reused, so a late delivery is harmless.
var (
	windowRenders    sync.Map
	lastWindowRender uintptr
	mainQueuePost    = sync.OnceValues(openMainQueue)
	windowDelegate   = sync.OnceValues(registerWindowDelegate)
)

// RunWindow opens a window, evaluates render on the main thread, and runs
// AppKit until the window closes. Call RunWindow from the main goroutine
// after locking it to its initial OS thread with runtime.LockOSThread.
func RunWindow(title string, width, height float64, render func() Viewable) (err error) {
	if !(width > 0 && height > 0) || math.IsInf(width, 0) || math.IsInf(height, 0) {
		return fmt.Errorf("pure: invalid window dimensions")
	}
	if strings.IndexByte(title, 0) >= 0 {
		return fmt.Errorf("pure: window title contains NUL")
	}

	// Opening SwiftUI also loads AppKit so the class lookups below succeed.
	lib, err := swiftui.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lib.Close()) }()
	if !objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		return fmt.Errorf("pure: RunWindow requires the macOS main thread")
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	app := sharedApplication()
	if app == 0 {
		return fmt.Errorf("pure: get shared AppKit application")
	}
	objc.Send[bool](app, objc.RegisterName("setActivationPolicy:"), int(0))

	host, err := NewHost(lib, render)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, host.Close()) }()
	size := swiftui.CGSize{Width: width, Height: height}
	window, err := newWindow(title, size, host)
	if err != nil {
		return err
	}
	defer window.Send(objc.RegisterName("release"))
	class, err := windowDelegate()
	if err != nil {
		return err
	}
	delegate := objc.ID(class).Send(objc.RegisterName("new"))
	if delegate == 0 {
		return fmt.Errorf("pure: create AppKit window delegate")
	}
	defer delegate.Send(objc.RegisterName("release"))
	window.Send(objc.RegisterName("setDelegate:"), delegate)
	defer func() {
		window.Send(objc.RegisterName("setDelegate:"), objc.ID(0))
		window.Send(objc.RegisterName("close"))
	}()

	route, err := attachWindowRender(host)
	if err != nil {
		return err
	}
	defer host.detachWindowRender()
	window.Send(objc.RegisterName("center"))
	window.Send(objc.RegisterName("makeKeyAndOrderFront:"), objc.ID(0))
	app.Send(objc.RegisterName("activateIgnoringOtherApps:"), true)
	app.Send(objc.RegisterName("run"))
	return errors.Join(route.err, host.Err())
}

func sharedApplication() objc.ID {
	return objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
}

func newWindow(title string, size swiftui.CGSize, host *Host) (objc.ID, error) {
	controller, err := host.Controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return *(*objc.ID)(ptr), nil
	})
	if err != nil {
		return 0, err
	}
	const (
		titled   = 1 << 0
		closable = 1 << 1
		buffered = 2
	)
	frame := struct {
		Origin swiftui.CGPoint
		Size   swiftui.CGSize
	}{Size: size}
	window := objc.ID(objc.GetClass("NSWindow")).Send(objc.RegisterName("alloc")).Send(
		objc.RegisterName("initWithContentRect:styleMask:backing:defer:"),
		frame, uint(titled|closable), uint(buffered), false,
	)
	if window == 0 {
		return 0, fmt.Errorf("pure: create AppKit window")
	}
	window.Send(objc.RegisterName("setReleasedWhenClosed:"), false)
	label := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), title)
	window.Send(objc.RegisterName("setTitle:"), label)
	window.Send(objc.RegisterName("setContentViewController:"), controller)
	window.Send(objc.RegisterName("setContentSize:"), size)
	return window, nil
}

func registerWindowDelegate() (objc.Class, error) {
	return objc.RegisterClass("TMCPureSwiftUIWindowDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("windowWillClose:"),
		Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			stopApplicationLoop()
		},
	}})
}

func stopApplicationLoop() {
	app := sharedApplication()
	app.Send(objc.RegisterName("stop:"), objc.ID(0))

	// A close issued by a dispatch callback can leave AppKit waiting for
	// the next event after stop:. Post a wake event to finish that iteration.
	const applicationDefined = 15 // NSEventTypeApplicationDefined
	event := objc.ID(objc.GetClass("NSEvent")).Send(
		objc.RegisterName("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
		uint(applicationDefined), swiftui.CGPoint{}, uint(0), float64(0), 0, objc.ID(0), int16(0), 0, 0,
	)
	if event != 0 {
		app.Send(objc.RegisterName("postEvent:atStart:"), event, true)
	}
}

func openMainQueue() (func(uintptr), error) {
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return nil, fmt.Errorf("pure: find main dispatch queue: %w", err)
	}
	pc, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_async_f")
	if err != nil {
		return nil, fmt.Errorf("pure: find dispatch_async_f: %w", err)
	}
	var dispatch func(queue, context, callback uintptr)
	purego.RegisterFunc(&dispatch, pc)
	callback := purego.NewCallback(renderWindow)
	return func(id uintptr) { dispatch(queue, id, callback) }, nil
}

func attachWindowRender(host *Host) (*windowRender, error) {
	if host.closed.Load() || host.windowRenderID != 0 {
		return nil, fmt.Errorf("pure: window host is closed or already scheduled")
	}
	post, err := mainQueuePost()
	if err != nil {
		return nil, err
	}
	if lastWindowRender == ^uintptr(0) {
		return nil, fmt.Errorf("pure: window render IDs exhausted")
	}
	lastWindowRender++
	id := lastWindowRender
	route := &windowRender{host: host}
	windowRenders.Store(id, route)
	host.windowRenderID = id
	host.SetOnDirty(func() { post(id) })
	// A state write may have occurred before SetOnDirty took effect.
	if host.Dirty() {
		post(id)
	}
	return route, nil
}

func (h *Host) detachWindowRender() {
	if id := h.windowRenderID; id != 0 {
		h.SetOnDirty(nil)
		windowRenders.Delete(id)
		h.windowRenderID = 0
	}
}

func renderWindow(id uintptr) {
	value, ok := windowRenders.Load(id)
	if !ok {
		return
	}
	route := value.(*windowRender)
	if _, err := route.host.RenderIfDirty(); err != nil && route.err == nil {
		route.err = err
	}
}
