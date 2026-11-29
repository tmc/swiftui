//go:build darwin && arm64

package main

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	ui "github.com/tmc/swiftui"
)

func TestCounterAnimations(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var steps atomic.Int64
		c := newCounter(func(_ ui.Animation, update func()) error {
			update()
			steps.Add(1)
			return nil
		})
		defer c.close()
		check := func(name string, count int, halo float64, wantSteps int64) {
			t.Helper()
			synctest.Wait()
			gotCount, gotHalo, gotSteps := c.count.Get(), c.halo.Get(), steps.Load()
			if gotCount != count || gotHalo != halo || gotSteps != wantSteps {
				t.Fatalf("%s: count=%d halo=%g steps=%d, want %d %g %d", name, gotCount, gotHalo, gotSteps, count, halo, wantSteps)
			}
		}
		check("initial", 0, 1, 0)
		c.adjust(1, ui.AnimationSpring)
		check("add", 1, 1.04, 2)
		time.Sleep(40 * time.Millisecond)
		c.adjust(-1, ui.AnimationEaseInOut)
		check("rapid return to zero", 0, 1.04, 4)
		time.Sleep(100 * time.Millisecond)
		check("first pulse returns", 0, 1, 5)
		time.Sleep(40 * time.Millisecond)
		check("second pulse returns", 0, 1, 6)
		c.adjust(-1, ui.AnimationEaseInOut)
		check("subtract", -1, 1.04, 8)
		c.reset()
		check("reset", 0, 1.04, 10)
		c.close()
		time.Sleep(haloDelay)
		c.adjust(1, ui.AnimationSpring)
		check("pending pulses canceled on close", 0, 1.04, 10)
	})
}
