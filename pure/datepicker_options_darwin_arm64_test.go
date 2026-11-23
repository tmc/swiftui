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

func TestDatePickerOptionsNativeBounds(t *testing.T) {
	const min, initial, max = 1704020400.25, 1704106800.25, 1704193200.25
	for _, tt := range []struct {
		name                string
		lower, upper        float64
		date, time          bool
		afterLow, afterHigh float64
	}{
		{"both", min, max, false, false, min, max},
		{"lower", min, 0, true, false, min, max + 86400},
		{"upper", 0, max, false, true, min - 86400, max},
		{"neither", 0, -1, false, false, min - 86400, max + 86400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			runOnMain(t, func() error {
				lib, err := swiftui.Open()
				if err != nil {
					return err
				}
				defer lib.Close()
				app := send(class("NSApplication"), "sharedApplication")
				send(app, "setActivationPolicy:", int(1))
				send(app, "finishLaunching")
				date := ui.NewState(float64(initial))
				host, err := ui.NewHost(lib, func() ui.Viewable {
					return ui.DatePickerOptions("Appointment", date.Binding(), tt.lower, tt.upper, tt.date, tt.time).FrameSize(320, 80)
				})
				if err != nil {
					return err
				}
				defer host.Close()
				root, err := hostingView(host)
				if err != nil {
					return err
				}
				win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", nsRect{0, 0, 320, 80}, uint(1), uint(2), false)
				send(win, "setReleasedWhenClosed:", false)
				defer send(win, "release")
				defer send(win, "close")
				send(win, "setContentView:", root)
				defer send(win, "setContentView:", objc.ID(0))
				send(win, "makeKeyAndOrderFront:", objc.ID(0))
				pumpAppKit()
				pickers := findViews(root, "NSDatePicker")
				if len(pickers) != 1 {
					return fmt.Errorf("found %d native date picker views, want one", len(pickers))
				}
				picker := pickers[0]
				for _, bound := range []struct {
					selector string
					want     float64
				}{{"minDate", tt.lower}, {"maxDate", tt.upper}} {
					if bound.want <= 0 {
						continue
					}
					actual := send(picker, bound.selector)
					if actual == 0 {
						return fmt.Errorf("%s is missing", bound.selector)
					}
					if got := objc.Send[float64](actual, objc.RegisterName("timeIntervalSince1970")); math.Abs(got-bound.want) > .001 {
						return fmt.Errorf("%s = %f, want %f", bound.selector, got, bound.want)
					}
				}
				target := send(picker, "target")
				action := objc.Send[objc.SEL](picker, objc.RegisterName("action"))
				for _, edit := range []struct{ input, want float64 }{{min - 86400, tt.afterLow}, {max + 86400, tt.afterHigh}} {
					send(picker, "setDateValue:", send(class("NSDate"), "dateWithTimeIntervalSince1970:", edit.input))
					if target == 0 || action == 0 || !objc.Send[bool](picker, objc.RegisterName("sendAction:to:"), action, target) {
						return fmt.Errorf("native date picker did not dispatch its action")
					}
					pumpAppKit()
					if got := date.Get(); math.Abs(got-edit.want) > .001 {
						return fmt.Errorf("native date edit %f set %f, want %f", edit.input, got, edit.want)
					}
				}
				return nil
			})
		})
	}
}
