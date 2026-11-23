//go:build darwin && arm64

package main

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/pure"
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

func TestBridgeFreeForm(t *testing.T) {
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
	h, err := pure.NewHost(nil, f.view)
	if err != nil {
		return err
	}
	defer h.Close()

	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", int(1))
	send(app, "finishLaunching")
	view, err := h.Controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return send(objc.ID(*(*uintptr)(ptr)), "view"), nil
	})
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
	pickers := findViews(view, "NSPopUpButton")
	if len(editors) != 1 || len(pickers) != 1 {
		return fmt.Errorf("native form has %d secure fields and %d popup buttons, want one of each", len(editors), len(pickers))
	}
	field, picker := editors[0], pickers[0]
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

	menu := send(picker, "menu")
	if got := objc.Send[int](menu, objc.RegisterName("numberOfItems")); got != len(frequencies) {
		return fmt.Errorf("native picker has %d items, want %d", got, len(frequencies))
	}
	send(menu, "performActionForItemAtIndex:", int(1))
	if f.frequency.Get() != 1 || !h.Dirty() {
		return fmt.Errorf("native Picker action selected %d, want 1 with invalidation", f.frequency.Get())
	}
	f.frequency.Set(2)
	f.password.Set("Go update")
	if rendered, err := h.RenderIfDirty(); err != nil || !rendered {
		return fmt.Errorf("render after Go update: rendered=%v err=%v", rendered, err)
	}
	pumpAppKit()
	pickers = findViews(view, "NSPopUpButton")
	editors = findViews(view, "NSSecureTextField")
	if len(pickers) != 1 || pickers[0] != picker || len(editors) != 1 || editors[0] != field {
		return fmt.Errorf("rerender replaced native form controls")
	}
	if got := objc.Send[int](picker, objc.RegisterName("indexOfSelectedItem")); got != 2 {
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
