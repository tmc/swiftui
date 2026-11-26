//go:build darwin && arm64

package swiftui

import "sync"

// renderTracker records State reads during a Host.Render pass so mutations
// automatically mark the reading Host dirty.
type renderTracker interface {
	trackSub(unsubscribe func())
	notifyDirty()
}

var (
	trackerMu      sync.Mutex
	activeTrackers []renderTracker
)

func pushRenderTracker(t renderTracker) {
	trackerMu.Lock()
	activeTrackers = append(activeTrackers, t)
	trackerMu.Unlock()
}

func popRenderTracker() {
	trackerMu.Lock()
	if n := len(activeTrackers); n > 0 {
		activeTrackers = activeTrackers[:n-1]
	}
	trackerMu.Unlock()
}

func currentRenderTracker() renderTracker {
	if !onAppMainThread() {
		return nil
	}
	trackerMu.Lock()
	defer trackerMu.Unlock()
	if n := len(activeTrackers); n > 0 {
		return activeTrackers[n-1]
	}
	return nil
}

// State is a concurrency-safe reactive cell. Calling [State.Get] during a
// [Host.Render] pass automatically subscribes that host so subsequent
// [State.Set] or [State.Update] calls from any goroutine coalesce a re-render.
type State[T any] struct {
	mu     sync.Mutex
	val    T
	eq     func(a, b T) bool
	nextID uint64
	subs   map[uint64]func()
	hosts  map[renderTracker]uint64
}

// NewState creates a [State] for a comparable type T. Setting a value equal to
// the current value is a no-op and does not trigger a re-render.
func NewState[T comparable](initial T) *State[T] {
	return NewStateFunc(initial, func(a, b T) bool { return a == b })
}

// NewStateFunc creates a [State] with an optional equality predicate.
// If equal is nil, every [State.Set] notifies subscribers.
func NewStateFunc[T any](initial T, equal func(a, b T) bool) *State[T] {
	return &State[T]{
		val:   initial,
		eq:    equal,
		subs:  make(map[uint64]func()),
		hosts: make(map[renderTracker]uint64),
	}
}

// Get returns the current value of s. When called inside [Host.Render], the
// host is subscribed to future updates of s.
func (s *State[T]) Get() T {
	s.mu.Lock()
	v := s.val
	if tr := currentRenderTracker(); tr != nil {
		if s.subs == nil {
			s.subs = make(map[uint64]func())
		}
		if s.hosts == nil {
			s.hosts = make(map[renderTracker]uint64)
		}
		if _, exists := s.hosts[tr]; !exists {
			s.nextID++
			id := s.nextID
			s.subs[id] = tr.notifyDirty
			s.hosts[tr] = id
			tr.trackSub(func() {
				s.unsubscribeHost(tr, id)
			})
		}
	}
	s.mu.Unlock()
	return v
}

// Peek returns the current value of s without subscribing the active render
// tracker.
func (s *State[T]) Peek() T {
	s.mu.Lock()
	v := s.val
	s.mu.Unlock()
	return v
}

func (s *State[T]) unsubscribeHost(tr renderTracker, id uint64) {
	s.mu.Lock()
	delete(s.subs, id)
	delete(s.hosts, tr)
	s.mu.Unlock()
}

// Set replaces the value of s and notifies subscribers if the value changed.
func (s *State[T]) Set(v T) {
	s.mu.Lock()
	if s.eq != nil && s.eq(s.val, v) {
		s.mu.Unlock()
		return
	}
	s.val = v
	subs := s.snapshotSubsLocked()
	s.mu.Unlock()
	for _, fn := range subs {
		fn()
	}
}

// Update atomically transforms the value of s using fn and notifies
// subscribers if the resulting value changed.
func (s *State[T]) Update(fn func(T) T) {
	if fn == nil {
		return
	}
	s.mu.Lock()
	next := fn(s.val)
	if s.eq != nil && s.eq(s.val, next) {
		s.mu.Unlock()
		return
	}
	s.val = next
	subs := s.snapshotSubsLocked()
	s.mu.Unlock()
	for _, fn := range subs {
		fn()
	}
}

// Subscribe registers fn to be called whenever s changes and returns a
// function that removes the subscription.
func (s *State[T]) Subscribe(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	s.mu.Lock()
	if s.subs == nil {
		s.subs = make(map[uint64]func())
	}
	s.nextID++
	id := s.nextID
	s.subs[id] = fn
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.subs, id)
		s.mu.Unlock()
	}
}

func (s *State[T]) snapshotSubsLocked() []func() {
	if len(s.subs) == 0 {
		return nil
	}
	out := make([]func(), 0, len(s.subs))
	for _, fn := range s.subs {
		out = append(out, fn)
	}
	return out
}

// ToggleState atomically inverts the boolean value of s.
// It is a no-op if s is nil.
func ToggleState(s *State[bool]) {
	if s == nil {
		return
	}
	s.Update(func(v bool) bool { return !v })
}

// Binding returns a two-way [Binding] backed by s. Reading the binding inside
// [Host.Render] subscribes the host to s; writing updates s and marks
// subscribed hosts dirty.
func (s *State[T]) Binding() Binding[T] {
	if s == nil {
		return Binding[T]{}
	}
	return NewBinding(s.Get, s.Set)
}

// Binding is a two-way getter/setter lens over a value of type T.
// Construct bindings with [NewBinding], [ConstantBinding], or [State.Binding].
type Binding[T any] struct {
	get func() T
	set func(T)
}

// NewBinding creates a [Binding] backed by custom get and set functions.
func NewBinding[T any](get func() T, set func(T)) Binding[T] {
	return Binding[T]{get: get, set: set}
}

// ConstantBinding creates a read-only [Binding] that always returns v and
// ignores writes.
func ConstantBinding[T any](v T) Binding[T] {
	return Binding[T]{
		get: func() T { return v },
		set: func(T) {},
	}
}

// Get returns the current value of b, or the zero value of T if b has no getter.
func (b Binding[T]) Get() T {
	if b.get == nil {
		var zero T
		return zero
	}
	return b.get()
}

// Set writes v through b's setter, or is a no-op if b has no setter.
func (b Binding[T]) Set(v T) {
	if b.set != nil {
		b.set(v)
	}
}

// MapBinding projects src into a [Binding] of type B using to for reads and
// from for writes. A nil to function yields a binding whose Get returns the
// zero value of B; a nil from function yields a read-only binding whose Set
// is a no-op.
func MapBinding[A, B any](src Binding[A], to func(A) B, from func(B) A) Binding[B] {
	var get func() B
	if to != nil {
		get = func() B { return to(src.Get()) }
	}
	var set func(B)
	if from != nil {
		set = func(v B) { src.Set(from(v)) }
	}
	return Binding[B]{get: get, set: set}
}

// OnChange returns a [Binding] that calls fn with the new value after each
// [Binding.Set] call. If fn is nil, OnChange returns b unchanged.
func (b Binding[T]) OnChange(fn func(T)) Binding[T] {
	if fn == nil {
		return b
	}
	return Binding[T]{
		get: b.get,
		set: func(v T) {
			b.Set(v)
			fn(v)
		},
	}
}
