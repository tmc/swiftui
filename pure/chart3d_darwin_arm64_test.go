//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"sync/atomic"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestChart3DPoint(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.VStack(ui.Text("Point clouds"), ui.PointChart3D("X", 1, "Y", 2, "Z", 3).FrameSize(240, 180))
		host, err := ui.NewHost(nil, func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width < 240 || size.Height <= 180 {
			return fmt.Errorf("point chart fitting size = %v", size)
		}
		t.Logf("point %.1fx%.1f", size.Width, size.Height)
		return nil
	})
}

func TestChart3DSurface(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		pool := send(class("NSAutoreleasePool"), "new")
		defer func() {
			if pool != 0 {
				send(pool, "drain")
			}
		}()
		var calls, nonzero atomic.Uint64
		before := swiftclosure.EscapingContextsLive()
		view := ui.SurfaceChart3D("X", "Y", "Z", func(x, z float64) float64 {
			calls.Add(1)
			if x != 0 && z != 0 && !math.IsNaN(x) && !math.IsNaN(z) && !math.IsInf(x, 0) && !math.IsInf(z, 0) {
				nonzero.Add(1)
			}
			return x * z
		}).FrameSize(240, 180)
		host, err := ui.NewHost(lib, func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width < 240 || size.Height < 180 || calls.Load() == 0 || nonzero.Load() == 0 {
			return fmt.Errorf("surface fitting size = %v, callback calls=%d nonzero=%d", size, calls.Load(), nonzero.Load())
		}
		t.Logf("surface %.1fx%.1f samples %d nonzero %d", size.Width, size.Height, calls.Load(), nonzero.Load())
		if live := swiftclosure.EscapingContextsLive(); live <= before {
			return fmt.Errorf("surface did not retain its Go sampling closure")
		}
		if err := host.Close(); err != nil {
			return err
		}
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05)
		send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		send(pool, "drain")
		pool = 0
		if live := swiftclosure.EscapingContextsLive(); live != before {
			return fmt.Errorf("surface closure count after close = %d, want %d", live, before)
		}
		return nil
	})
}
