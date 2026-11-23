//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
)

func TestNativeChartXSelectionMount(t *testing.T) {
	runOnMain(t, func() error {
		pool := send(class("NSAutoreleasePool"), "new")
		defer func() {
			if pool != 0 {
				send(pool, "drain")
			}
		}()
		state := ui.NewState(ui.ChartOptionalNumber{})
		var mu sync.Mutex
		var seen []ui.ChartOptionalNumber
		binding := ui.NewBinding(func() ui.ChartOptionalNumber {
			value := state.Get()
			mu.Lock()
			seen = append(seen, value)
			mu.Unlock()
			return value
		}, state.Set)
		before := swiftclosure.EscapingContextsLive()
		host, err := ui.NewHostForWindow(nil, func() ui.Viewable {
			return ui.PointChart("X", 5, "Y", 5).ChartXSelection(binding).FrameSize(320, 220)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		trackingCount := func() uint {
			return objc.Send[uint](send(view, "trackingAreas"), objc.RegisterName("count"))
		}
		if n := trackingCount(); n != 0 {
			return fmt.Errorf("detached zero-size host installed %d tracking areas before attach", n)
		}
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width != 320 || size.Height != 220 {
			return fmt.Errorf("native chart fitting size = %v", size)
		}
		if got := swiftclosure.EscapingContextsLive(); got < before+2 {
			return fmt.Errorf("chart retained %d binding contexts, want at least two", got-before)
		}
		for _, want := range []ui.ChartOptionalNumber{{Value: 6.25, Valid: true}, {}} {
			mu.Lock()
			seen = nil
			mu.Unlock()
			state.Set(want)
			if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
				return fmt.Errorf("render Go selection %v: rendered=%t, err=%v", want, rendered, err)
			}
			mu.Lock()
			var found bool
			for _, got := range seen {
				found = found || got == want
			}
			mu.Unlock()
			if !found {
				return fmt.Errorf("binding did not read Go state %v", want)
			}
		}

		if err := host.Close(); err != nil {
			return err
		}
		send(pool, "drain")
		pool = 0
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("chart contexts after close = %d, want %d", got, before)
		}
		return nil
	})
}
