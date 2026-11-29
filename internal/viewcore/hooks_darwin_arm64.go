//go:build darwin && arm64

package viewcore

import (
	"fmt"
	"sync/atomic"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Hooks bridges package swiftui's public view/style types with companion
// packages without creating an import cycle. Package swiftui registers these
// hooks once at package initialization with zero I/O or dynamic library opens.
type Hooks struct {
	WrapView           func(BuildFunc) any
	UnwrapView         func(any) BuildFunc
	MaterializeColor   func(*Scope, any) (*swiftuibind.Color, error)
	MaterializeFont    func(*Scope, any) (*swiftuibind.Font, error)
	MaterializeAlign   func(*Scope, any) (*swiftuibind.Alignment, error)
	ForEachHostingView func(func(uintptr))
}

var registeredHooks atomic.Pointer[Hooks]

// Register installs the swiftui bridge hooks.
func Register(h Hooks) {
	cp := h
	registeredHooks.Store(&cp)
}

func currentHooks() (*Hooks, error) {
	h := registeredHooks.Load()
	if h == nil {
		return nil, fmt.Errorf("viewcore: swiftui hooks not registered")
	}
	return h, nil
}

// NewView wraps fn into a swiftui.View (or other registered view type V).
func NewView[V any](fn BuildFunc) V {
	h, err := currentHooks()
	if err != nil {
		panic(err.Error())
	}
	if h.WrapView == nil {
		panic("viewcore: WrapView hook not registered")
	}
	wrapped := h.WrapView(fn)
	out, ok := wrapped.(V)
	if !ok {
		panic(fmt.Sprintf("viewcore: WrapView returned %T, want %T", wrapped, out))
	}
	return out
}

// BuildOf extracts the BuildFunc for a swiftui.View or swiftui.Viewable.
// It returns nil if hooks are unregistered or viewable is nil or unsupported.
func BuildOf(viewable any) BuildFunc {
	if viewable == nil {
		return nil
	}
	h := registeredHooks.Load()
	if h == nil || h.UnwrapView == nil {
		return nil
	}
	return h.UnwrapView(viewable)
}

// MaterializeView builds a swiftui.View or swiftui.Viewable inside s.
func MaterializeView(s *Scope, viewable any) (swiftuibind.View, error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("viewcore: nil scope")
	}
	if viewable == nil {
		return nil, fmt.Errorf("viewcore: nil view")
	}
	h, err := currentHooks()
	if err != nil {
		return nil, err
	}
	if h.UnwrapView == nil {
		return nil, fmt.Errorf("viewcore: UnwrapView hook not registered")
	}
	fn := h.UnwrapView(viewable)
	if fn == nil {
		return nil, fmt.Errorf("viewcore: unsupported view type %T", viewable)
	}
	return fn(s)
}

// MaterializeColor materializes a swiftui.Color inside s.
func MaterializeColor(s *Scope, color any) (*swiftuibind.Color, error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("viewcore: nil scope")
	}
	h, err := currentHooks()
	if err != nil {
		return nil, err
	}
	if h.MaterializeColor == nil {
		return nil, fmt.Errorf("viewcore: MaterializeColor hook not registered")
	}
	return h.MaterializeColor(s, color)
}

// MaterializeFont materializes a swiftui.Font inside s.
func MaterializeFont(s *Scope, font any) (*swiftuibind.Font, error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("viewcore: nil scope")
	}
	h, err := currentHooks()
	if err != nil {
		return nil, err
	}
	if h.MaterializeFont == nil {
		return nil, fmt.Errorf("viewcore: MaterializeFont hook not registered")
	}
	return h.MaterializeFont(s, font)
}

// MaterializeAlignment materializes a swiftui.Alignment inside s.
func MaterializeAlignment(s *Scope, align any) (*swiftuibind.Alignment, error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("viewcore: nil scope")
	}
	h, err := currentHooks()
	if err != nil {
		return nil, err
	}
	if h.MaterializeAlign == nil {
		return nil, fmt.Errorf("viewcore: MaterializeAlign hook not registered")
	}
	return h.MaterializeAlign(s, align)
}

// ForEachHostingView invokes fn on the macOS main thread for each open
// NSHostingView in the running application.
func ForEachHostingView(fn func(uintptr)) {
	if fn == nil {
		return
	}
	h := registeredHooks.Load()
	if h == nil || h.ForEachHostingView == nil {
		return
	}
	h.ForEachHostingView(fn)
}
