//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestNavigationContainersNative(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		send(class("NSApplication"), "sharedApplication")
		before := swiftclosure.EscapingContextsLive()
		defer func() {
			if after := swiftclosure.EscapingContextsLive(); after != before {
				t.Errorf("Swift closure contexts after host teardown = %d, want %d", after, before)
			}
		}()
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		expanded := ui.NewState(false)
		content := ui.Text("Content").FrameSize(84, 100)
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			return ui.GroupBox("Device Profiles", ui.DisclosureGroupView(
				ui.Text("Display Options"), expanded.Binding(), content,
			))
		})
		if err != nil {
			return err
		}
		root, err := hostingView(host)
		if err != nil {
			host.Close()
			return err
		}
		collapsed := objc.Send[swiftuibind.CGSize](root, objc.RegisterName("fittingSize"))
		expanded.Set(true)
		if err := host.Render(); err != nil {
			host.Close()
			return err
		}
		open := objc.Send[swiftuibind.CGSize](root, objc.RegisterName("fittingSize"))
		if closedErr := host.Close(); closedErr != nil {
			return closedErr
		}
		if open.Height <= collapsed.Height+60 {
			return fmt.Errorf("opening native disclosure did not reveal content: %+v -> %+v", collapsed, open)
		}

		stack, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			return ui.NavigationStack(ui.NavigationLink("Details", ui.Text("Destination")))
		})
		if err != nil {
			return err
		}
		defer stack.Close()
		return stack.Render()
	})
}
