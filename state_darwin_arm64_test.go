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

func TestStatePeekDoesNotSubscribeHost(t *testing.T) {
	runOnMain(t, func() error {
		peeked := ui.NewState("initial-peek")
		tracked := ui.NewState("initial-tracked")

		var sawPeek string
		host, err := ui.NewHost(func() ui.Viewable {
			sawPeek = peeked.Peek()
			return ui.Text(tracked.Get())
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()

		if sawPeek != "initial-peek" {
			return fmt.Errorf("Peek() = %q, want %q", sawPeek, "initial-peek")
		}
		if host.Dirty() {
			return fmt.Errorf("host dirty immediately after initial render")
		}
		peeked.Set("updated-peek")
		if got := peeked.Peek(); got != "updated-peek" {
			return fmt.Errorf("after Set, Peek() = %q, want %q", got, "updated-peek")
		}
		if host.Dirty() {
			return fmt.Errorf("State.Peek subscribed Host to updates")
		}
		tracked.Set("updated-tracked")
		if !host.Dirty() {
			return fmt.Errorf("tracked State.Set did not mark Host dirty")
		}
		return nil
	})
}

func TestStateToggleState(t *testing.T) {
	// Nil state must be a safe no-op.
	ui.ToggleState(nil)

	s := ui.NewState(false)
	notified := 0
	unsub := s.Subscribe(func() { notified++ })
	defer unsub()

	ui.ToggleState(s)
	if !s.Get() {
		t.Fatalf("after first ToggleState, Get() = false, want true")
	}
	if notified != 1 {
		t.Fatalf("after first ToggleState, notified = %d, want 1", notified)
	}

	ui.ToggleState(s)
	if s.Get() {
		t.Fatalf("after second ToggleState, Get() = true, want false")
	}
	if notified != 2 {
		t.Fatalf("after second ToggleState, notified = %d, want 2", notified)
	}
}

func TestBindingMapBinding(t *testing.T) {
	cents := ui.NewState(250)
	dollars := ui.MapBinding(
		cents.Binding(),
		func(c int) float64 { return float64(c) / 100 },
		func(d float64) int { return int(d * 100) },
	)

	if got := dollars.Get(); got != 2.5 {
		t.Fatalf("MapBinding.Get() = %v, want 2.5", got)
	}
	dollars.Set(4.75)
	if got := cents.Get(); got != 475 {
		t.Fatalf("after MapBinding.Set(4.75), cents = %d, want 475", got)
	}
	if got := dollars.Get(); got != 4.75 {
		t.Fatalf("after MapBinding.Set(4.75), dollars = %v, want 4.75", got)
	}

	// Nil from creates a read-only projection.
	readOnly := ui.MapBinding(cents.Binding(), func(c int) int { return c * 2 }, nil)
	if got := readOnly.Get(); got != 950 {
		t.Fatalf("readOnly.Get() = %d, want 950", got)
	}
	readOnly.Set(10)
	if got := cents.Get(); got != 475 {
		t.Fatalf("readOnly.Set mutated source: cents = %d, want 475", got)
	}

	// Nil to returns zero value without panicking.
	writeOnly := ui.MapBinding(cents.Binding(), nil, func(v int) int { return v })
	if got := writeOnly.Get(); got != 0 {
		t.Fatalf("writeOnly.Get() = %d, want 0", got)
	}
	writeOnly.Set(123)
	if got := cents.Get(); got != 123 {
		t.Fatalf("writeOnly.Set(123) did not update source: cents = %d, want 123", got)
	}
}

func TestBindingOnChange(t *testing.T) {
	s := ui.NewState("init")
	var seen []string
	var stateAtCallback string

	b := s.Binding().OnChange(func(v string) {
		seen = append(seen, v)
		stateAtCallback = s.Peek()
	})
	if got := b.Get(); got != "init" {
		t.Fatalf("OnChange.Get() = %q, want %q", got, "init")
	}

	b.Set("first")
	if got := s.Get(); got != "first" {
		t.Fatalf("after Set(first), state = %q, want %q", got, "first")
	}
	if stateAtCallback != "first" {
		t.Fatalf("state during OnChange callback = %q, want %q", stateAtCallback, "first")
	}

	b.Set("second")
	if len(seen) != 2 || seen[0] != "first" || seen[1] != "second" {
		t.Fatalf("OnChange saw %v, want [first second]", seen)
	}

	// Nil callback returns equivalent binding without panicking.
	noop := s.Binding().OnChange(nil)
	noop.Set("third")
	if got := s.Get(); got != "third" {
		t.Fatalf("OnChange(nil).Set(third) = %q, want %q", got, "third")
	}
}
