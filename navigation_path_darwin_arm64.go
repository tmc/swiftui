//go:build darwin && arm64

package swiftui

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// NavigationPath owns a native SwiftUI navigation path. Use it on the macOS
// main thread, and close it after the stack that observes it has unmounted.
type NavigationPath struct {
	mu       sync.Mutex
	lib      *swiftuibind.Library
	value    *swiftuibind.NavigationPath
	revision *State[uint64]
}

// NewNavigationPath opens an empty native navigation path.
func NewNavigationPath() (*NavigationPath, error) {
	if !onAppMainThread() {
		return nil, ErrMainThread
	}
	lib, err := swiftuibind.Open(swiftgo.WithAutoClose())
	if err != nil {
		return nil, err
	}
	path := lib.NavigationPath().New()
	if path == nil {
		err := lib.Err()
		if err == nil {
			err = swiftgo.ErrClosed
		}
		return nil, errors.Join(err, lib.Close())
	}
	return &NavigationPath{lib: lib, value: path, revision: NewState(uint64(0))}, nil
}

// Append pushes a string on the native path. Register string destinations
// on the stack's content with [View.NavigationDestination].
func (p *NavigationPath) Append(value string) error {
	if !onAppMainThread() {
		return ErrMainThread
	}
	return p.update(func() (bool, error) {
		s := newScope(p.lib)
		defer s.Close()
		id, err := boxSwiftString(s, value)
		if err != nil {
			return false, err
		}
		if err := p.value.Append(id); err != nil {
			return false, err
		}
		return true, nil
	})
}

// Pop removes the last path entry. An empty path stays empty.
func (p *NavigationPath) Pop() error {
	if !onAppMainThread() {
		return ErrMainThread
	}
	return p.update(func() (bool, error) {
		empty := p.value.IsEmpty()
		if err := p.lib.Err(); err != nil || empty {
			return false, err
		}
		p.value.RemoveLastDefault()
		return true, p.lib.Err()
	})
}

// Count returns the number of native path entries and subscribes a rendering
// Host to changes. A closed path is empty.
func (p *NavigationPath) Count() int {
	if p == nil || p.revision == nil {
		return 0
	}
	p.revision.Get()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.value == nil || !onAppMainThread() {
		return 0
	}
	return p.value.Count()
}

// Close releases the path's storage. Close is idempotent.
func (p *NavigationPath) Close() error {
	if !onAppMainThread() {
		return ErrMainThread
	}
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.value == nil {
		return nil
	}
	value, lib := p.value, p.lib
	p.value, p.lib = nil, nil
	return errors.Join(value.Close(), lib.Close())
}

func (p *NavigationPath) update(fn func() (bool, error)) error {
	if p == nil {
		return swiftgo.ErrClosed
	}
	changed, err := func() (bool, error) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.value == nil {
			return false, swiftgo.ErrClosed
		}
		return fn()
	}()
	if changed && err == nil {
		p.revision.Update(func(n uint64) uint64 { return n + 1 })
	}
	return err
}

func (p *NavigationPath) copyValue() (swiftuibind.SwiftValue, error) {
	if p == nil {
		return nil, swiftgo.ErrClosed
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.value == nil {
		return nil, swiftgo.ErrClosed
	}
	v, err := p.value.SwiftValue().Clone()
	if err != nil {
		return nil, err
	}
	return swiftValue{v}, nil
}

func (p *NavigationPath) setValue(src unsafe.Pointer) error {
	return p.update(func() (bool, error) {
		current := p.value.SwiftValue()
		typ := current.Type()
		replacement, err := p.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
		if err != nil {
			return false, err
		}
		defer replacement.Close()
		path, err := p.lib.NavigationPath().AdoptSwiftValue(replacement)
		if err != nil {
			return false, err
		}
		equal, err := p.value.Equal(path)
		if err != nil || equal {
			return false, err
		}
		err = current.Mutate(func(dst unsafe.Pointer) error {
			return typ.Assign(dst, src)
		})
		return err == nil, err
	})
}

// NavigationStackPath displays content in a native stack bound to path.
// SwiftUI writes back stack changes through the binding.
func NavigationStackPath(path *NavigationPath, content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if path == nil || path.revision == nil {
			return nil, swiftgo.ErrClosed
		}
		path.revision.Get()
		root, err := materializeChildren(s, []Viewable{content})
		if err != nil {
			return nil, err
		}
		seed, err := path.copyValue()
		if err != nil {
			return nil, err
		}
		defer seed.SwiftValue().Close()
		wide, err := s.lib.Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
			Fallback: seed, BuildOwned: path.copyValue,
		}, path.setValue)
		if err != nil {
			return nil, err
		}
		defer wide.Close()
		owned, err := wide.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		binding, err := s.lib.BindingNavigationPath().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer binding.Close()
		stack, err := s.lib.NavigationStack().NewPath(binding, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: root})
		if err != nil {
			return nil, err
		}
		s.Track(stack)
		return stack, nil
	}}
}
