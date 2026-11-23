//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
)

func TestFormTextEditorNative(t *testing.T) {
	runOnMain(t, func() error {
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		text := ui.NewState("Initial note")
		host, err := ui.NewHost(nil, func() ui.Viewable {
			return ui.Form(
				ui.Text("Notes"),
				ui.TextEditor(text.Binding()).FrameSize(280, 90),
			).FrameSize(360, 160)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 360, 160}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentView:", root)
		defer send(win, "setContentView:", objc.ID(0))
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		pumpAppKit()

		var editor objc.ID
		for _, view := range findViews(root, "NSTextView") {
			if objc.Send[bool](view, objc.RegisterName("isEditable")) {
				editor = view
				break
			}
		}
		if editor == 0 {
			return fmt.Errorf("native form has no editable NSTextView")
		}
		read := func() string {
			return objc.Send[string](send(editor, "string"), objc.RegisterName("UTF8String"))
		}
		if got := read(); got != "Initial note" {
			return fmt.Errorf("initial editor value = %q", got)
		}
		if !objc.Send[bool](win, objc.RegisterName("makeFirstResponder:"), editor) {
			return fmt.Errorf("native form editor refused focus")
		}
		const edited = "First native line\nSecond line"
		replaceFieldText(editor, edited)
		pumpAppKit()
		if got := text.Get(); got != edited {
			return fmt.Errorf("native form edit updated binding to %q, want %q", got, edited)
		}
		send(win, "makeFirstResponder:", objc.ID(0))
		const revised = "Go update\nafter edit"
		text.Set(revised)
		if changed, err := host.RenderIfDirty(); err != nil || !changed {
			return fmt.Errorf("form rerender = (%v, %v)", changed, err)
		}
		pumpAppKit()
		if !contains(findViews(root, "NSTextView"), editor) || read() != revised {
			return fmt.Errorf("native text editor lost identity or failed to apply binding update")
		}
		return nil
	})
}
