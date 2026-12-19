//go:build darwin && arm64

package main

import (
	"fmt"
	"github.com/tmc/swiftui/internal/hosttest"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui"
)

var (
	applicationWork = make(chan func())
	importOpenCount int64
)

func TestMain(m *testing.M) {
	importOpenCount = swiftcall.OpenCount()
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-applicationWork:
			work()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func TestNativeControls(t *testing.T) {
	if got := importOpenCount; got != 0 {
		t.Fatalf("Swift images opened on import: %d", got)
	}
	done := make(chan error, 1)
	applicationWork <- func() { done <- exerciseNativeForm() }
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func exerciseNativeForm() error {
	f := newForm()
	h, err := swiftui.NewHost(f.view)
	if err != nil {
		return err
	}
	defer h.Close()

	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", int(1))
	send(app, "finishLaunching")
	hosttest.EnableAccessibility()
	view, err := h.NSView()
	if err != nil {
		return err
	}
	rect := struct{ X, Y, Width, Height float64 }{Width: formWidth, Height: formHeight}
	w := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", rect, uint(1), uint(2), false)
	if w == 0 || view == 0 {
		return fmt.Errorf("create native window or obtain hosting view")
	}
	send(w, "setReleasedWhenClosed:", false)
	defer send(w, "release")
	defer send(w, "close")
	send(w, "setContentView:", view)
	send(w, "makeKeyAndOrderFront:", objc.ID(0))
	pumpAppKit()
	if err := h.Render(); err != nil {
		return err
	}
	pumpAppKit()

	editors := findViews(view, "NSSecureTextField")
	native := findViews(view, "NSPopUpButton")
	pickerControl := func() (objc.ID, error) {
		if len(native) == 0 {
			return hosttest.Control(view, "AXPopUpButton")
		}
		buttons := findViews(view, "NSPopUpButton")
		if len(buttons) != 1 {
			return 0, fmt.Errorf("found %d popup buttons, want 1", len(buttons))
		}
		return buttons[0], nil
	}
	picker, err := pickerControl()
	if err != nil {
		return err
	}
	if len(native) == 0 && pickerValue(picker) != frequencies[0] {
		return fmt.Errorf("initial picker value = %q, want %q", pickerValue(picker), frequencies[0])
	}
	if len(editors) != 1 {
		return fmt.Errorf("found %d secure fields, want 1", len(editors))
	}
	field := editors[0]
	if !objc.Send[bool](w, objc.RegisterName("makeFirstResponder:"), field) {
		return fmt.Errorf("secure field did not become first responder")
	}
	editor := send(field, "currentEditor")
	if editor == 0 {
		return fmt.Errorf("secure field did not create a field editor")
	}
	wantPassword := "pässwörd"
	send(editor, "selectAll:", objc.ID(0))
	send(editor, "insertText:", send(class("NSString"), "stringWithUTF8String:", wantPassword))
	if f.password.Get() != wantPassword || !h.Dirty() {
		return fmt.Errorf("native secure edit did not update and invalidate the Go form")
	}
	if rendered, err := h.RenderIfDirty(); err != nil || !rendered {
		return fmt.Errorf("render after secure edit: rendered=%v err=%v", rendered, err)
	}
	if send(field, "currentEditor") != editor {
		return fmt.Errorf("rerender replaced active secure editor")
	}
	send(w, "makeFirstResponder:", objc.ID(0))

	var menu objc.ID
	if len(native) == 0 {
		menu, err = pressPicker(picker)
		if err != nil {
			return err
		}
		defer send(menu, "release")
	} else {
		menu = send(picker, "menu")
	}
	if got := objc.Send[int](menu, objc.RegisterName("numberOfItems")); got != len(frequencies) {
		return fmt.Errorf("native picker has %d items, want %d", got, len(frequencies))
	}
	send(menu, "performActionForItemAtIndex:", int(1))
	pumpAppKit()
	if f.frequency.Get() != 1 || !h.Dirty() {
		return fmt.Errorf("native Picker action selected %d, want 1 with invalidation", f.frequency.Get())
	}
	f.frequency.Set(2)
	f.password.Set("Go update")
	if rendered, err := h.RenderIfDirty(); err != nil || !rendered {
		return fmt.Errorf("render after Go update: rendered=%v err=%v", rendered, err)
	}
	pumpAppKit()
	current, err := pickerControl()
	if err != nil {
		return err
	}
	editors = findViews(view, "NSSecureTextField")
	if current != picker || len(editors) != 1 || editors[0] != field {
		return fmt.Errorf("rerender replaced native form controls")
	}
	if len(native) == 0 {
		if got := pickerValue(current); got != frequencies[2] {
			return fmt.Errorf("picker after Go update = %q, want %q", got, frequencies[2])
		}
	} else if got := objc.Send[int](picker, objc.RegisterName("indexOfSelectedItem")); got != 2 {
		return fmt.Errorf("native Picker selected %d after Go update, want 2", got)
	}
	value := send(field, "stringValue")
	if objc.Send[string](value, objc.RegisterName("UTF8String")) != "Go update" {
		return fmt.Errorf("native SecureField did not reflect Go update")
	}
	return nil
}

func send(id objc.ID, selector string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(selector), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func findViews(root objc.ID, name string) []objc.ID {
	var views []objc.ID
	if objc.Send[bool](root, objc.RegisterName("isKindOfClass:"), class(name)) {
		views = append(views, root)
	}
	children := send(root, "subviews")
	for i := range objc.Send[uint](children, objc.RegisterName("count")) {
		views = append(views, findViews(send(children, "objectAtIndex:", i), name)...)
	}
	return views
}

func pumpAppKit() {
	deadline := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.1)
	send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", deadline)
}

func pickerValue(picker objc.ID) string {
	return objc.Send[string](send(picker, "accessibilityValue"), objc.RegisterName("UTF8String"))
}

// The form test runs on the AppKit main thread. Capture the menu opened by
// the accessibility press so both picker implementations use the same action.
var openedMenu objc.ID
var menuObserver = sync.OnceValues(func() (objc.Class, error) {
	return objc.RegisterClass("TMCPureControlsMenuObserver", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("menuOpened:"),
		Fn: func(_ objc.ID, _ objc.SEL, n objc.ID) {
			menu := send(n, "object")
			openedMenu = send(menu, "retain")
			// Tracking has not started yet. Cancel inside the menu's tracking loop.
			modes := send(class("NSArray"), "arrayWithObject:", send(class("NSString"), "stringWithUTF8String:", "NSEventTrackingRunLoopMode"))
			send(menu, "performSelector:withObject:afterDelay:inModes:", objc.RegisterName("cancelTracking"), objc.ID(0), 0.01, modes)
		},
	}})
})

func pressPicker(picker objc.ID) (objc.ID, error) {
	cls, err := menuObserver()
	if err != nil {
		return 0, err
	}
	obs := send(objc.ID(cls), "new")
	defer send(obs, "release")
	center := send(class("NSNotificationCenter"), "defaultCenter")
	name := send(class("NSString"), "stringWithUTF8String:", "NSMenuDidBeginTrackingNotification")
	send(center, "addObserver:selector:name:object:", obs, objc.RegisterName("menuOpened:"), name, objc.ID(0))
	defer send(center, "removeObserver:", obs)
	if !objc.Send[bool](picker, objc.RegisterName("accessibilityPerformPress")) {
		return 0, fmt.Errorf("picker press failed")
	}
	pumpAppKit()
	menu := openedMenu
	openedMenu = 0
	if menu == 0 {
		return 0, fmt.Errorf("picker press did not open a menu")
	}
	return menu, nil
}
