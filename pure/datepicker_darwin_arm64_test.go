//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestDatePickerNativeBinding(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		const initial = 1704106800.25
		date := ui.NewState(float64(initial))
		host, err := ui.NewHost(lib, func() ui.Viewable {
			return ui.DatePicker("Réunion", date.Binding()).FrameSize(320, 80)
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
			nsRect{0, 0, 320, 80}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentView:", root)
		defer send(win, "setContentView:", objc.ID(0))
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		pumpAppKit()
		if err := checkNativeTab("Réunion", ""); err != nil {
			return fmt.Errorf("native date picker title: %w", err)
		}

		pickers := findViews(root, "NSDatePicker")
		if len(pickers) != 1 {
			return fmt.Errorf("found %d native NSDatePicker views, want one", len(pickers))
		}
		picker := pickers[0]
		zone := send(picker, "timeZone")
		locale := send(picker, "locale")
		if zone == 0 || locale == 0 {
			return fmt.Errorf("native date picker did not resolve its time zone and locale")
		}
		read := func() float64 {
			return objc.Send[float64](send(picker, "dateValue"), objc.RegisterName("timeIntervalSince1970"))
		}
		if got := read(); math.Abs(got-initial) > 0.001 {
			return fmt.Errorf("initial absolute instant is %g, want %g", got, initial)
		}
		const selected = 1730615400.5 // A different Unix instant near the US fall DST transition.
		next := send(class("NSDate"), "dateWithTimeIntervalSince1970:", selected)
		send(picker, "setDateValue:", next)
		target := send(picker, "target")
		action := objc.Send[objc.SEL](picker, objc.RegisterName("action"))
		if target == 0 || action == 0 || !objc.Send[bool](picker, objc.RegisterName("sendAction:to:"), action, target) {
			return fmt.Errorf("native date picker did not dispatch its action")
		}
		pumpAppKit()
		if got := date.Get(); math.Abs(got-selected) > 0.001 {
			return fmt.Errorf("native date edit set absolute instant %g, want %g", got, selected)
		}
		const revised = 1729996200.75
		date.Set(revised)
		if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
			return fmt.Errorf("date picker rerender = (%v, %v)", rendered, err)
		}
		pumpAppKit()
		if got := read(); math.Abs(got-revised) > 0.001 {
			return fmt.Errorf("native date picker after Go update = %g, want %g", got, revised)
		}
		return nil
	})
}
