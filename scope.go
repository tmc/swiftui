//go:build darwin && arm64

package swiftui

import (
	"io"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Scope is a per-render arena owned by a [GoView] body evaluation.
//
// Intermediate Swift values created while materializing a [View] tree are
// registered via [Scope.Track] and closed in LIFO order once the body's
// AnyView has copied them. Escaping Go closures that Swift took (such as a
// [*swiftui.Button] action) are owned by Swift ARC, not the scope: closing a
// tracked value releases only what Swift never took.
type Scope struct {
	lib     *swiftuibind.Library
	closers []io.Closer
}

func (s *Scope) valueError() error {
	if err := s.lib.Err(); err != nil {
		return err
	}
	return swiftgo.ErrClosed
}

// newScope creates a standalone render scope bound to lib.
func newScope(lib *swiftuibind.Library) *Scope {
	return &Scope{lib: lib}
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
	s.closers = append(s.closers, c)
}

// Close closes all tracked values in LIFO order and returns the first error.
// Close is idempotent.
func (s *Scope) Close() error {
	if s == nil {
		return nil
	}
	var firstErr error
	for i := len(s.closers) - 1; i >= 0; i-- {
		if err := s.closers[i].Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	s.closers = nil
	return firstErr
}

// swiftValue adapts a raw *swiftgo.Value to swiftui.View / swiftui.SwiftValue
// while preserving its exact runtime swiftruntime.Type metadata.
type swiftValue struct {
	*swiftgo.Value
}

func (v swiftValue) SwiftValue() *swiftgo.Value { return v.Value }

func (v swiftValue) SwiftType() (swiftruntime.Type, error) {
	if v.Value == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	typ := v.Value.Type()
	if !typ.Valid() {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return typ, nil
}
