//go:build darwin && arm64

package viewcore

import (
	"io"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Scope owns intermediate Swift values for a single view materialization pass.
// Tracked values are closed in LIFO order when Close is called.
type Scope struct {
	lib     *swiftuibind.Library
	closers []io.Closer
}

// NewScope creates a standalone render scope bound to lib.
func NewScope(lib *swiftuibind.Library) *Scope {
	return &Scope{lib: lib}
}

// Lib returns the underlying SwiftUI library handle for s, or nil if s is nil.
func (s *Scope) Lib() *swiftuibind.Library {
	if s == nil {
		return nil
	}
	return s.lib
}

// SwiftLibrary returns the underlying swiftgo.Library for s, or nil if s or
// its SwiftUI library is nil.
func (s *Scope) SwiftLibrary() *swiftgo.Library {
	if s == nil || s.lib == nil {
		return nil
	}
	return s.lib.SwiftLibrary()
}

// ValueError returns the library's last error, or swiftgo.ErrClosed if none is
// recorded or s is nil.
func (s *Scope) ValueError() error {
	if s != nil && s.lib != nil {
		if err := s.lib.Err(); err != nil {
			return err
		}
	}
	return swiftgo.ErrClosed
}

// Track registers a closer to be closed in LIFO order when the scope closes.
// Nil scopes and nil closers are ignored.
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

// BuildFunc materializes a concrete SwiftUI view inside a Scope.
type BuildFunc func(*Scope) (swiftuibind.View, error)

// SwiftValue adapts a raw *swiftgo.Value to swiftuibind.View and
// swiftuibind.SwiftValue while preserving its runtime swiftruntime.Type.
type SwiftValue struct {
	*swiftgo.Value
}

// SwiftValue returns the underlying *swiftgo.Value.
func (v SwiftValue) SwiftValue() *swiftgo.Value { return v.Value }

// SwiftType returns the runtime Swift type metadata for v.
func (v SwiftValue) SwiftType() (swiftruntime.Type, error) {
	if v.Value == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	typ := v.Value.Type()
	if !typ.Valid() {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return typ, nil
}
