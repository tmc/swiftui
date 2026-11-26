//go:build darwin && arm64

package swiftui

import (
	"io"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// Scope is a per-render arena owned by a [GoView] body evaluation.
//
// Intermediate Swift values created while materializing a [View] tree are
// registered via [Scope.Track] and closed in LIFO order once the body's
// AnyView has copied them. Escaping Go closures that Swift took (such as a
// [*swiftui.Button] action) are owned by Swift ARC, not the scope: closing a
// tracked value releases only what Swift never took.
type Scope struct {
	lib  *swiftuibind.Library
	core *viewcore.Scope
}

func (s *Scope) coreScope() *viewcore.Scope {
	if s == nil {
		return nil
	}
	if s.core == nil && s.lib != nil {
		s.core = viewcore.NewScope(s.lib)
	}
	return s.core
}

func scopeFromCore(core *viewcore.Scope) *Scope {
	if core == nil {
		return nil
	}
	return &Scope{lib: core.Lib(), core: core}
}

func (s *Scope) valueError() error {
	if s == nil {
		return swiftgo.ErrClosed
	}
	return s.coreScope().ValueError()
}

// newScope creates a standalone render scope bound to lib.
func newScope(lib *swiftuibind.Library) *Scope {
	return &Scope{lib: lib, core: viewcore.NewScope(lib)}
}

// library returns the underlying SwiftUI library handle for this scope.
func (s *Scope) library() *swiftuibind.Library {
	if s == nil {
		return nil
	}
	return s.lib
}

// Track registers a Swift value closer to be closed in LIFO order when the
// scope closes. Nil closers are ignored.
func (s *Scope) Track(c io.Closer) {
	if s == nil || c == nil {
		return
	}
	s.coreScope().Track(c)
}

// Close closes all tracked values in LIFO order and returns the first error.
// Close is idempotent.
func (s *Scope) Close() error {
	if s == nil || s.core == nil {
		return nil
	}
	return s.core.Close()
}

// swiftValue adapts a raw *swiftgo.Value to swiftui.View / swiftui.SwiftValue
// while preserving its exact runtime swiftruntime.Type metadata.
type swiftValue struct {
	*swiftgo.Value
}

func (v swiftValue) SwiftValue() *swiftgo.Value { return v.Value }

func (v swiftValue) SwiftType() (swiftruntime.Type, error) {
	return viewcore.SwiftValue{Value: v.Value}.SwiftType()
}
