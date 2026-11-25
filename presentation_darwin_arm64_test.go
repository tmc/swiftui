//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"

	ui "github.com/tmc/swiftui"
)

func TestPresentationModifiers(t *testing.T) {
	runOnMain(t, func() error {
		sheet := ui.NewState(false)
		alert := ui.NewState(false)
		popover := ui.NewState(false)
		confirm := ui.NewState(false)
		root := ui.VStack(
			ui.Button("Show sheet", func() { sheet.Set(true) }).Sheet(sheet.Binding(), ui.Text("Sheet content")),
			ui.Button("Show popover", func() { popover.Set(true) }).Popover(popover.Binding(), ui.Text("Popover content")),
			ui.Button("Show alert", func() { alert.Set(true) }).Alert("Alert title", "Alert body", alert.Binding()),
			ui.Button("Confirm", func() { confirm.Set(true) }).ConfirmationDialog("Confirm title", confirm.Binding(), ui.Button("Continue", nil)),
			ui.Text("Context menu").ContextMenu(ui.Button("Copy", nil)),
		)
		host, err := ui.NewHost(func() ui.Viewable { return root })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width <= 0 || size.Height <= 0 {
			return fmt.Errorf("presentation anchors fitting size = %v", size)
		}
		return nil
	})
}

func TestPresentationNativeDismiss(t *testing.T) {
	for _, name := range []string{"sheet", "popover"} {
		t.Run(name, func(t *testing.T) {
			runOnMain(t, func() error { return exercisePresentation(name) })
		})
	}
}

func exercisePresentation(name string) error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	send(class("NSApplication"), "sharedApplication")
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	call, err := lib.SwiftLibrary().Bind(swiftcall.Plan{
		Symbol: "$s7SwiftUI13DismissActionV14callAsFunctionyyF",
		Self:   swiftcall.SelfPointer,
	})
	if err != nil {
		return err
	}
	var dismiss *swiftgo.Value
	var dismissErr error
	content, err := ui.NewGoViewWithLib(lib, func(ctx *ui.BodyContext) ui.Viewable {
		env, err := ui.BodyContextEnvironment(ctx)
		if err != nil {
			dismissErr = err
			return ui.Text("Sheet body")
		}
		if !env.IsPresented() {
			dismissErr = fmt.Errorf("native environment did not mark %s as presented", name)
			return ui.Text("Presentation body")
		}
		action := env.Dismiss()
		if action == nil {
			dismissErr = fmt.Errorf("missing native dismissal action")
			return ui.Text("Sheet body")
		}
		defer action.Close()
		copy, err := action.SwiftValue().Clone()
		if err == nil {
			_ = dismiss.Close()
			dismiss = copy
		}
		dismissErr = err
		return ui.Text("Sheet body").Padding(20).FrameSize(220, 120)
	})
	if err != nil {
		return err
	}
	defer content.Close()
	defer func() { _ = dismiss.Close() }()
	state := ui.NewState(false)
	anchor := ui.Text("Presentation anchor").Padding(20)
	view := anchor.Sheet(state.Binding(), content)
	if name == "popover" {
		view = anchor.Popover(state.Binding(), content)
	}
	host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return view })
	if err != nil {
		return err
	}
	defer host.Close()
	root, err := hostingView(host)
	if err != nil {
		return err
	}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		nsRect{X: 160, Y: 160, W: 360, H: 220}, uint(3), uint(2), true)
	if win == 0 {
		return fmt.Errorf("cannot allocate sheet parent")
	}
	defer send(win, "release")
	defer send(win, "close")
	send(win, "setReleasedWhenClosed:", false)
	send(win, "setContentView:", root)
	send(win, "makeKeyAndOrderFront:", objc.ID(0))
	if send(win, "attachedSheet") != 0 {
		return fmt.Errorf("sheet presented while binding was false")
	}
	state.Set(true)
	if err := host.Render(); err != nil {
		return err
	}
	if !waitPresentation(func() bool {
		return dismiss != nil && (name != "sheet" || send(win, "attachedSheet") != 0)
	}) {
		return fmt.Errorf("SwiftUI did not present %s: dismissal action error=%v", name, dismissErr)
	}
	if _, err := call.ExecuteOn(dismiss, 0, nil); err != nil {
		return err
	}
	if !waitPresentation(func() bool { return !state.Get() }) {
		return fmt.Errorf("native %s dismissal did not clear the Go binding", name)
	}
	// The standalone fixture pumps the same render an App window
	// schedules when the native Binding setter marks its host dirty.
	if _, err := host.RenderIfDirty(); err != nil {
		return err
	}
	if !waitPresentation(func() bool { return send(win, "attachedSheet") == 0 }) {
		return fmt.Errorf("native dismissal left sheet %#x after the dirty render", send(win, "attachedSheet"))
	}
	return content.Err()
}

func waitPresentation(ready func() bool) bool {
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			return false
		}
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.015)
		send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
	}
	return true
}
