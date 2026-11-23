//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestNativeMixedChart3D(t *testing.T) {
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

		p := func(label string, v float64) ui.Chart3DValue {
			return ui.Chart3DValue{Label: label, Value: v}
		}
		marks := []ui.Chart3DMark{
			ui.PointMark3D(p("X", 0.25), p("Y", 0.5), p("Z", 0.95)),
			ui.RectangleMark3D(ui.Chart3DRange("X", 0.1, 0.4), ui.Chart3DRange("Y", 0.4, 0.9), p("Z", 0.2)),
			ui.RuleMark3D(ui.Chart3DRange("X", 0.1, 0.9), p("Y", 0.25), p("Z", 0.75)),
		}
		var mu sync.Mutex
		var calls, nonzero int
		minX, maxX, minZ, maxZ := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		before := swiftclosure.EscapingContextsLive()
		surface := &ui.Chart3DSurface{
			XLabel: "X", YLabel: "Y", ZLabel: "Z",
			Function: func(x, z float64) float64 {
				mu.Lock()
				defer mu.Unlock()
				calls++
				minX, maxX = min(minX, x), max(maxX, x)
				minZ, maxZ = min(minZ, z), max(maxZ, z)
				if x != 0 && z != 0 && !math.IsNaN(x) && !math.IsNaN(z) && !math.IsInf(x, 0) && !math.IsInf(z, 0) {
					nonzero++
				}
				return x * z
			},
		}
		mixed := ui.MixedChart3D(marks, surface)
		// Mutating caller-owned storage after construction must leave the
		// materialized chart and its callback intact.
		marks[1] = ui.RectangleMark3D(p("X", 1), p("Y", 2), p("Z", 3))
		surface.Function = nil
		host, err := ui.NewHost(lib, func() ui.Viewable { return mixed.FrameSize(240, 180) })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		live := swiftclosure.EscapingContextsLive()
		mu.Lock()
		gotCalls, gotNonzero := calls, nonzero
		gotBounds := [4]float64{minX, maxX, minZ, maxZ}
		mu.Unlock()
		if size.Width != 240 || size.Height != 180 || gotCalls == 0 || gotNonzero == 0 || live < before+2 {
			return fmt.Errorf("mixed Chart3D fitting = %v, samples=%d nonzero=%d live=%d baseline=%d", size, gotCalls, gotNonzero, live, before)
		}
		// The extrema come from different marks: Rule extends x to 0.9,
		// Rectangle reaches z=0.2, and Point reaches z=0.95. Charts samples
		// beyond the nominal endpoints by roughly half a grid cell.
		wantBounds := [4]float64{0.1, 0.9, 0.2, 0.95}
		for i, want := range wantBounds {
			if math.Abs(gotBounds[i]-want) > 0.01 {
				return fmt.Errorf("surface bounds %v, want near %v", gotBounds, wantBounds)
			}
		}
		t.Logf("mixed %.1fx%.1f samples %d nonzero %d live %d bounds %v", size.Width, size.Height, gotCalls, gotNonzero, live-before, gotBounds)
		if err := host.Close(); err != nil {
			return err
		}
		until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05)
		send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		send(pool, "drain")
		pool = 0
		if live := swiftclosure.EscapingContextsLive(); live != before {
			return fmt.Errorf("mixed Chart3D closure count after close = %d, want %d", live, before)
		}
		return nil
	})
}
