//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type windowRender struct {
	host *Host
	err  error
}

// Window creation, rendering and teardown run on the main thread. State
// updates can enqueue an ID from any thread, including after its route has
// been deleted. IDs are never reused, so a late delivery is harmless.
var (
	windowRenders  sync.Map
	mainTasks      sync.Map
	lastDispatchID atomic.Uint64
	mainQueuePost  = sync.OnceValues(openMainQueue)
	windowDelegate = sync.OnceValues(registerWindowDelegate)
)

// RunWindow opens a window, evaluates render on the main thread, and runs
// AppKit until the window closes. Call RunWindow from the main goroutine
// after locking it to its initial OS thread with runtime.LockOSThread.
func RunWindow(title string, width, height float64, render func() Viewable) error {
	if !validWindowSize(width, height) {
		return fmt.Errorf("swiftui: invalid window dimensions")
	}
	if render == nil {
		return fmt.Errorf("swiftui: RunWindow: nil render function")
	}
	resizable := false
	return Run(App{Windows: []WindowConfig{{
		Title: title, Width: width, Height: height, Render: render,
		Resizable: &resizable, Centered: true,
	}}})
}

func sharedApplication() objc.ID {
	return objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
}

type windowFrame struct {
	Origin swiftuibind.CGPoint
	Size   swiftuibind.CGSize
}

func newConfiguredWindow(config WindowConfig, host *Host) (objc.ID, error) {
	controller, err := host.controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return *(*objc.ID)(ptr), nil
	})
	if err != nil {
		return 0, err
	}
	options := host.lib.NSHostingSizingOptions().NewRawValue(0)
	if options == nil {
		if err := host.lib.Err(); err != nil {
			return 0, err
		}
		return 0, fmt.Errorf("swiftui: create hosting sizing options")
	}
	defer options.Close()
	if err := host.controller().SetSizingOptions(options); err != nil {
		return 0, err
	}
	const (
		titled         = 1 << 0
		closable       = 1 << 1
		miniaturizable = 1 << 2
		resizable      = 1 << 3
		utilityWindow  = 1 << 4
		fullSizeView   = 1 << 15
		buffered       = 2
	)
	style := uint(titled | closable | miniaturizable)
	canResize := config.Resizable == nil || *config.Resizable
	if canResize {
		style |= resizable
	}
	if config.HiddenTitleBar {
		style |= fullSizeView
	}
	class := "NSWindow"
	if config.Utility {
		class = "NSPanel"
		style |= utilityWindow
	}
	size := swiftuibind.CGSize{Width: config.Width, Height: config.Height}
	sel := objc.RegisterName
	window := objc.ID(objc.GetClass(class)).Send(sel("alloc")).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		windowFrame{Size: size}, style, uint(buffered), false,
	)
	if window == 0 {
		return 0, fmt.Errorf("swiftui: create AppKit window")
	}
	window.Send(sel("setReleasedWhenClosed:"), false)
	window.Send(sel("setTitle:"), windowString(config.Title))
	window.Send(sel("setIdentifier:"), windowString(config.ID))
	window.Send(sel("setContentViewController:"), controller)
	sendWindowSize()(window, sel("setContentSize:"), size)
	if config.HiddenTitleBar {
		window.Send(sel("setTitlebarAppearsTransparent:"), true)
		window.Send(sel("setTitleVisibility:"), 1)
	}
	if config.Utility {
		window.Send(sel("setFloatingPanel:"), true)
		window.Send(sel("setHidesOnDeactivate:"), true)
	}
	if canResize {
		sendWindowSize()(window, sel("setContentMinSize:"), swiftuibind.CGSize{Width: min(300, size.Width), Height: min(200, size.Height)})
	}
	return window, nil
}

var sendWindowSize = sync.OnceValue(func() func(objc.ID, objc.SEL, swiftuibind.CGSize) {
	var send func(objc.ID, objc.SEL, swiftuibind.CGSize)
	purego.RegisterLibFunc(&send, purego.RTLD_DEFAULT, "objc_msgSend")
	return send
})

func windowString(value string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), value)
}

func registerWindowDelegate() (objc.Class, error) {
	sel := objc.RegisterName
	saveFrame := func(_ objc.ID, _ objc.SEL, notification objc.ID) {
		if app := runningApp.Load(); app != nil {
			app.saveWindowFrame(notification.Send(sel("object")))
		}
	}
	return objc.RegisterClass("TMCPureSwiftUIWindowDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("windowDidMove:"), Fn: saveFrame},
		{Cmd: sel("windowDidResize:"), Fn: saveFrame},
		{Cmd: sel("windowWillClose:"), Fn: func(_ objc.ID, _ objc.SEL, notification objc.ID) {
			if app := runningApp.Load(); app != nil {
				app.windowWillClose(notification.Send(sel("object")))
			}
		}},
		{Cmd: sel("pureOpenSettings:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			if app := runningApp.Load(); app != nil {
				if _, err := app.open(settingsWindowID, true); err != nil {
					app.err = errors.Join(app.err, err)
				}
			}
		}},
	})
}

func stopApplicationLoop() {
	app := sharedApplication()
	app.Send(objc.RegisterName("stop:"), objc.ID(0))

	// A close issued by a dispatch callback can leave AppKit waiting for
	// the next event after stop:. Post a wake event to finish that iteration.
	const applicationDefined = 15 // NSEventTypeApplicationDefined
	event := objc.ID(objc.GetClass("NSEvent")).Send(
		objc.RegisterName("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
		uint(applicationDefined), swiftuibind.CGPoint{}, uint(0), float64(0), 0, objc.ID(0), int16(0), 0, 0,
	)
	if event != 0 {
		app.Send(objc.RegisterName("postEvent:atStart:"), event, true)
	}
}

func openMainQueue() (func(uintptr), error) {
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return nil, fmt.Errorf("swiftui: find main dispatch queue: %w", err)
	}
	pc, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_async_f")
	if err != nil {
		return nil, fmt.Errorf("swiftui: find dispatch_async_f: %w", err)
	}
	var dispatch func(queue, context, callback uintptr)
	purego.RegisterFunc(&dispatch, pc)
	callback := purego.NewCallback(dispatchMain)
	return func(id uintptr) { dispatch(queue, id, callback) }, nil
}

func attachWindowRender(host *Host) (*windowRender, error) {
	if host.closed.Load() || host.windowRenderID != 0 {
		return nil, fmt.Errorf("swiftui: window host is closed or already scheduled")
	}
	post, err := mainQueuePost()
	if err != nil {
		return nil, err
	}
	id, err := newDispatchID()
	if err != nil {
		return nil, err
	}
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

func newDispatchID() (uintptr, error) {
	for {
		old := lastDispatchID.Load()
		if old == uint64(^uintptr(0)) {
			return 0, fmt.Errorf("swiftui: main dispatch IDs exhausted")
		}
		if lastDispatchID.CompareAndSwap(old, old+1) {
			return uintptr(old + 1), nil
		}
	}
}

func dispatchMain(id uintptr) {
	if task, ok := mainTasks.LoadAndDelete(id); ok {
		task.(func())()
		return
	}
	renderWindow(id)
}

func queueAppTask(fn func()) (uintptr, error) {
	post, err := mainQueuePost()
	if err != nil {
		return 0, err
	}
	id, err := newDispatchID()
	if err != nil {
		return 0, err
	}
	mainTasks.Store(id, fn)
	post(id)
	return id, nil
}
