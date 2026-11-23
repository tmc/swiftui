package viewref

import (
	"errors"
	"testing"
)

func TestBorrowCloseAndRejectStale(t *testing.T) {
	released := make(chan uintptr, 1)
	ref, err := AdoptLegacy(16, func(word uintptr) { released <- word })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ref.Clone(); !errors.Is(err, ErrRepresentation) {
		t.Fatalf("clone legacy = %v", err)
	}
	copied := ref
	err = ref.WithLegacy(func(word uintptr) error {
		if word != 16 {
			t.Errorf("legacy pointer = %d, want 16", word)
		}
		done := make(chan struct{})
		go func() {
			copied.Close()
			close(done)
		}()
		<-done
		select {
		case <-released:
			t.Error("destroy ran during a borrow")
		default:
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case word := <-released:
		if word != 16 {
			t.Errorf("destroyed %d, want 16", word)
		}
	default:
		t.Error("destroy did not run after the borrow")
	}
	if err := ref.WithLegacy(func(uintptr) error {
		t.Error("stale pointer reached the native consumer")
		return nil
	}); !errors.Is(err, ErrClosed) {
		t.Errorf("borrow after close = %v", err)
	}
	ref.Close()
	select {
	case <-released:
		t.Error("duplicate close destroyed the value twice")
	default:
	}
}
