//go:build darwin && arm64

package charts_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func TestNativeChartXSelectionMount(t *testing.T) {
	runOnMain(t, func() error {
		pool := sendObjC(objc.ID(objc.GetClass("NSAutoreleasePool")), "new")
		defer func() {
			if pool != 0 {
				sendObjC(pool, "drain")
			}
		}()
		state := ui.NewState(charts.ChartOptionalNumber{})
		var mu sync.Mutex
		var seen []charts.ChartOptionalNumber
		binding := ui.NewBinding(func() charts.ChartOptionalNumber {
			value := state.Get()
			mu.Lock()
			seen = append(seen, value)
			mu.Unlock()
			return value
		}, state.Set)
		before := swiftclosure.EscapingContextsLive()
		host, err := ui.NewHostForWindow(func() ui.Viewable {
			return charts.PointChart("X", 5, "Y", 5).View().Apply(charts.XSelection(binding)).FrameSize(320, 220)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		view, err := host.NSView()
		if err != nil {
			return err
		}
		trackingCount := func() uint {
			return objc.Send[uint](sendObjC(view, "trackingAreas"), objc.RegisterName("count"))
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
		for _, want := range []charts.ChartOptionalNumber{{Value: 6.25, Valid: true}, {}} {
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
		sendObjC(pool, "drain")
		pool = 0
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("chart contexts after close = %d, want %d", got, before)
		}
		return nil
	})
}

func sendObjC(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}
