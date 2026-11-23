//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
)

func TestColorPickerNativeBinding(t *testing.T) {
	runOnMain(t, func() error {
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		color := ui.NewState(ui.RGBA{Red: 1, Alpha: 1})
		host, err := ui.NewHost(nil, func() ui.Viewable {
			return ui.ColorPicker("Accent", color.Binding(), true).FrameSize(250, 100)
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
			nsRect{0, 0, 250, 100}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentView:", root)
		defer send(win, "setContentView:", objc.ID(0))
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		pumpAppKit()
		wells := findViews(root, "NSColorWell")
		if len(wells) != 1 {
			return fmt.Errorf("found %d native color wells, want one", len(wells))
		}
		well := wells[0]
		native := send(class("NSColor"), "colorWithSRGBRed:green:blue:alpha:", 0.2, 0.4, 0.6, 0.8)
		send(well, "setColor:", native)
		target := send(well, "target")
		action := objc.Send[objc.SEL](well, objc.RegisterName("action"))
		if target == 0 || action == 0 || !objc.Send[bool](well, objc.RegisterName("sendAction:to:"), action, target) {
			return fmt.Errorf("native color well did not dispatch its action")
		}
		pumpAppKit()
		got := color.Get()
		if math.Abs(got.Red-0.2) > 0.01 || math.Abs(got.Green-0.4) > 0.01 ||
			math.Abs(got.Blue-0.6) > 0.01 || math.Abs(got.Alpha-0.8) > 0.01 {
			return fmt.Errorf("native color edit set %+v", got)
		}
		return nil
	})
}
