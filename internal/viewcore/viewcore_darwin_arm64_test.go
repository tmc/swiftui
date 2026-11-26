//go:build darwin && arm64

package viewcore

import (
	"errors"
	"slices"
	"testing"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

var (
	viewcoreImportImageOpens   = swiftcall.OpenCount()
	viewcoreImportRuntimeOpens = swiftruntime.OpenCount()
)

type closeFunc func() error

func (f closeFunc) Close() error { return f() }

func TestLazyOpen(t *testing.T) {
	if viewcoreImportImageOpens != 0 || viewcoreImportRuntimeOpens != 0 {
		t.Fatalf("opens on import: image=%d runtime=%d", viewcoreImportImageOpens, viewcoreImportRuntimeOpens)
	}
}

func TestScopeLIFOAndIdempotentClose(t *testing.T) {
	s := NewScope(nil)
	var order []int
	errFirst := errors.New("first")
	errSecond := errors.New("second")

	s.Track(nil)
	s.Track(closeFunc(func() error {
		order = append(order, 1)
		return errSecond
	}))
	s.Track(closeFunc(func() error {
		order = append(order, 2)
		return errFirst
	}))
	s.Track(closeFunc(func() error {
		order = append(order, 3)
		return nil
	}))

	if err := s.Close(); !errors.Is(err, errFirst) {
		t.Fatalf("Close error = %v, want %v", err, errFirst)
	}
	if !slices.Equal(order, []int{3, 2, 1}) {
		t.Fatalf("close order = %v, want [3 2 1]", order)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close = %v, want nil", err)
	}
	if len(order) != 3 {
		t.Fatalf("second Close invoked closers again: %v", order)
	}
}

func TestScopeNilSafety(t *testing.T) {
	var s *Scope
	if s.Lib() != nil {
		t.Fatal("nil Scope.Lib() != nil")
	}
	if s.SwiftLibrary() != nil {
		t.Fatal("nil Scope.SwiftLibrary() != nil")
	}
	if !errors.Is(s.ValueError(), swiftgo.ErrClosed) {
		t.Fatalf("nil Scope.ValueError() = %v, want ErrClosed", s.ValueError())
	}
	s.Track(closeFunc(func() error {
		t.Fatal("nil Scope.Track should ignore closer")
		return nil
	}))
	if err := s.Close(); err != nil {
		t.Fatalf("nil Scope.Close() = %v, want nil", err)
	}
}

func TestSwiftValueNil(t *testing.T) {
	var sv SwiftValue
	if sv.SwiftValue() != nil {
		t.Fatal("zero SwiftValue.SwiftValue() != nil")
	}
	if _, err := sv.SwiftType(); !errors.Is(err, swiftgo.ErrClosed) {
		t.Fatalf("zero SwiftValue.SwiftType() err = %v, want ErrClosed", err)
	}
}

func TestHooksRoundTrip(t *testing.T) {
	prev := registeredHooks.Load()
	t.Cleanup(func() {
		registeredHooks.Store(prev)
	})

	type fakeView struct {
		fn BuildFunc
	}

	called := false
	Register(Hooks{
		WrapView: func(fn BuildFunc) any {
			return fakeView{fn: fn}
		},
		UnwrapView: func(v any) BuildFunc {
			fv, ok := v.(fakeView)
			if !ok {
				return nil
			}
			return fv.fn
		},
	})

	v := NewView[fakeView](func(*Scope) (swiftuibind.View, error) {
		called = true
		return nil, nil
	})
	fn := BuildOf(v)
	if fn == nil {
		t.Fatal("BuildOf returned nil")
	}
	if _, err := fn(nil); err != nil {
		t.Fatalf("BuildOf fn error = %v", err)
	}
	if !called {
		t.Fatal("wrapped BuildFunc was not invoked")
	}
	if BuildOf(nil) != nil {
		t.Fatal("BuildOf(nil) != nil")
	}
	if BuildOf("not-a-view") != nil {
		t.Fatal("BuildOf(string) != nil")
	}
}
