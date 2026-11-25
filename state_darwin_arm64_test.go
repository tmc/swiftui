//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"sync"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestStateZeroValue(t *testing.T) {
	var s ui.State[int]
	if got := s.Get(); got != 0 {
		t.Fatalf("zero State.Get() = %d, want 0", got)
	}
	notified := 0
	unsub := s.Subscribe(func() { notified++ })
	s.Set(7)
	if got := s.Get(); got != 7 {
		t.Fatalf("after Set(7), Get() = %d, want 7", got)
	}
	if notified != 1 {
		t.Fatalf("after Set(7), notified = %d, want 1", notified)
	}
	s.Update(func(v int) int { return v + 3 })
	if got := s.Get(); got != 10 {
		t.Fatalf("after Update(+3), Get() = %d, want 10", got)
	}
	if notified != 2 {
		t.Fatalf("after Update(+3), notified = %d, want 2", notified)
	}
	unsub()
	s.Set(11)
	if notified != 2 {
		t.Fatalf("after unsub, notified = %d, want 2", notified)
	}

	// Zero-value State[T] read during Host render must not panic and must subscribe the host.
	runOnMain(t, func() error {
		var rendered ui.State[string]
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.Text(rendered.Get())
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()
		if host.Dirty() {
			return fmt.Errorf("host dirty immediately after NewHost")
		}
		rendered.Set("updated")
		if !host.Dirty() {
			return fmt.Errorf("host not marked dirty after zero-value State.Set")
		}
		return nil
	})
}

func TestStateBackgroundGetDoesNotSubscribeHost(t *testing.T) {
	runOnMain(t, func() error {
		bgState := ui.NewState("background")
		fgState := ui.NewState("foreground")

		bgDone := make(chan struct{})
		var wg sync.WaitGroup

		host, err := ui.NewHost(func() ui.Viewable {
			// While this main-thread render is active, a background goroutine
			// reads bgState. It must NOT subscribe host to bgState.
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = bgState.Get()
				close(bgDone)
			}()
			<-bgDone
			return ui.Text(fgState.Get())
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()
		wg.Wait()

		if host.Dirty() {
			return fmt.Errorf("host dirty immediately after initial render")
		}
		bgState.Set("changed-in-background")
		if host.Dirty() {
			return fmt.Errorf("background State.Get leaked subscription into active Host")
		}
		fgState.Set("changed-in-foreground")
		if !host.Dirty() {
			return fmt.Errorf("foreground State.Set did not mark Host dirty")
		}
		return nil
	})
}

func TestStateHostPrunesStaleSubscriptions(t *testing.T) {
	runOnMain(t, func() error {
		showDetail := ui.NewState(true)
		detail := ui.NewState("initial-detail")

		host, err := ui.NewHost(func() ui.Viewable {
			if showDetail.Get() {
				return ui.Text(detail.Get())
			}
			return ui.Text("hidden")
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()

		// While detail branch is active, detail.Set marks host dirty.
		detail.Set("second-detail")
		if !host.Dirty() {
			return fmt.Errorf("host not dirty while detail branch is active")
		}
		if err := host.Render(); err != nil {
			return fmt.Errorf("Render 1: %w", err)
		}

		// Switch off the detail branch and re-render.
		showDetail.Set(false)
		if err := host.Render(); err != nil {
			return fmt.Errorf("Render 2: %w", err)
		}
		if host.Dirty() {
			return fmt.Errorf("host still dirty after Render 2")
		}

		// Mutating detail must no longer mark host dirty because its
		// subscription was pruned on Render 2.
		detail.Set("stale-update")
		if host.Dirty() {
			return fmt.Errorf("stale subscription retained after branch stopped reading detail")
		}

		// showDetail must still be subscribed.
		showDetail.Set(true)
		if !host.Dirty() {
			return fmt.Errorf("active subscription showDetail lost after Render 2")
		}
		return nil
	})
}
