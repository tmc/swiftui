// Package viewref owns view values at the boundary between the root Go
// package and its native backends.
package viewref

import (
	"errors"
	"runtime"
	"sync"
)

var (
	// ErrClosed reports an empty or released view.
	ErrClosed = errors.New("view reference is closed")
	// ErrRepresentation reports a view in a different representation than requested.
	ErrRepresentation = errors.New("incompatible view representation")
)

// Ref shares a single release ticket across Go copies. Clone creates an
// independent ticket for a native value that supports copying.
type Ref struct {
	s *state
}

type state struct {
	mu      sync.Mutex
	word    uintptr
	users   int
	closed  bool
	legacy  bool
	copy    func(uintptr) (uintptr, error)
	destroy func(uintptr)
}

// AdoptValue takes ownership of an erased native Swift value. A failed
// adoption leaves it owned by the caller. The supplied operations must honor
// the native value's copy, destruction, and thread requirements.
func AdoptValue(word uintptr, copy func(uintptr) (uintptr, error), destroy func(uintptr)) (Ref, error) {
	if copy == nil {
		return Ref{}, ErrRepresentation
	}
	return adopt(word, false, copy, destroy)
}

// AdoptLegacy takes ownership of an existing retained bridge box. Its
// destroy function must preserve the legacy release and side-table semantics.
func AdoptLegacy(ptr uintptr, destroy func(uintptr)) (Ref, error) {
	return adopt(ptr, true, nil, destroy)
}

func adopt(word uintptr, legacy bool, copy func(uintptr) (uintptr, error), destroy func(uintptr)) (Ref, error) {
	if word == 0 {
		return Ref{}, ErrClosed
	}
	if destroy == nil {
		return Ref{}, ErrRepresentation
	}
	s := &state{word: word, legacy: legacy, copy: copy, destroy: destroy}
	runtime.SetFinalizer(s, (*state).close)
	return Ref{s}, nil
}

// WithValue borrows the native Swift value for the duration of fn.
func (r Ref) WithValue(fn func(uintptr) error) error {
	return r.borrow(false, fn)
}

// WithLegacy borrows a native bridge box for the duration of fn. It rejects
// an owned Swift value before invoking the legacy consumer.
func (r Ref) WithLegacy(fn func(uintptr) error) error {
	return r.borrow(true, fn)
}

func (r Ref) borrow(legacy bool, fn func(uintptr) error) error {
	if r.s == nil {
		return ErrClosed
	}
	s := r.s
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.legacy != legacy {
		s.mu.Unlock()
		return ErrRepresentation
	}
	s.users++
	word := s.word
	s.mu.Unlock()
	defer s.unborrow()
	return fn(word)
}

func (s *state) unborrow() {
	s.mu.Lock()
	s.users--
	destroy := s.takeIfUnused()
	s.mu.Unlock()
	if destroy != 0 {
		s.destroy(destroy)
	}
}

// Clone copies the native Swift value and returns an independently owned Ref.
func (r Ref) Clone() (Ref, error) {
	var out Ref
	err := r.WithValue(func(word uintptr) error {
		copy, err := r.s.copy(word)
		if err != nil {
			return err
		}
		out, err = AdoptValue(copy, r.s.copy, r.s.destroy)
		return err
	})
	return out, err
}

// Close marks the shared ticket closed. A current borrower delays native
// destruction until its call returns.
func (r Ref) Close() {
	if r.s != nil {
		r.s.close()
	}
}

func (s *state) close() {
	s.mu.Lock()
	s.closed = true
	destroy := s.takeIfUnused()
	s.mu.Unlock()
	if destroy != 0 {
		s.destroy(destroy)
	}
}

// takeIfUnused claims the address for destruction. The caller holds s.mu.
func (s *state) takeIfUnused() uintptr {
	if !s.closed || s.users != 0 {
		return 0
	}
	word := s.word
	s.word = 0
	return word
}
