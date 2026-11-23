//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestNavigationPathNativeOwnership(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		send(class("NSApplication"), "sharedApplication")
		before := swiftclosure.EscapingContextsLive()
		defer func() {
			if after := swiftclosure.EscapingContextsLive(); after != before {
				t.Errorf("live Swift closure contexts after host teardown = %d, want %d", after, before)
			}
		}()
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		path, err := ui.NewNavigationPath()
		if err != nil {
			return err
		}
		defer path.Close()
		if err := path.Pop(); err != nil {
			return err
		}
		if got := path.Count(); got != 0 {
			return fmt.Errorf("empty native path had %d elements", got)
		}
		host, err := ui.NewHost(lib, func() ui.Viewable {
			return ui.NavigationStackPath(path, ui.Text("Root").NavigationDestination(func(route string) ui.Viewable {
				return ui.Text(route)
			}))
		})
		if err != nil {
			return err
		}
		defer host.Close()
		if err := path.Append("Document with Unicode: 雨☂"); err != nil {
			return err
		}
		if got := path.Count(); got != 1 || !host.Dirty() {
			return fmt.Errorf("native append count %d or invalidation missing", got)
		}
		if _, err := host.RenderIfDirty(); err != nil {
			return err
		}
		if err := path.Pop(); err != nil {
			return err
		}
		if got := path.Count(); got != 0 {
			return fmt.Errorf("native pop left %d entries", got)
		}
		return host.Render()
	})
}
