//go:build darwin && arm64

package pure

import (
	"sync"

	"github.com/tmc/swiftgo"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Namespace coordinates Liquid Glass identifiers within a hosted view tree.
// A single native ID is reused across renders in each hosting library.
// Its zero value is ready to use. Call Close when the namespace is no longer
// needed. A Namespace must not be copied after it has been used.
type Namespace struct {
	mu     sync.Mutex
	ids    map[*swiftui.Library]*swiftui.NamespaceID
	closed bool
}

// NewNamespace allocates a namespace for glass effect IDs and unions.
func NewNamespace() *Namespace { return new(Namespace) }

// Release closes the namespace. It is safe to call more than once.
func (ns *Namespace) Release() { _ = ns.Close() }

// Close releases any native IDs held by ns.
func (ns *Namespace) Close() error {
	if ns == nil {
		return nil
	}
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ns.closed = true
	var firstErr error
	for _, id := range ns.ids {
		if err := id.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	ns.ids = nil
	return firstErr
}

// GlassEffectID assigns id to the Liquid Glass effect in ns.
func (v View) GlassEffectID(id string, ns *Namespace) View {
	return glassNamespaceView(v, id, ns, false)
}

// GlassEffectUnion groups Liquid Glass effects with the same id in ns.
func (v View) GlassEffectUnion(id string, ns *Namespace) View {
	return glassNamespaceView(v, id, ns, true)
}

func glassNamespaceView(v View, id string, ns *Namespace, union bool) View {
	name := "GlassEffectID"
	if union {
		name = "GlassEffectUnion"
	}
	return glassView(v, name, func(s *Scope, base *swiftui.AnyView) (swiftui.View, error) {
		if ns == nil {
			return nil, swiftgo.ErrClosed
		}
		ns.mu.Lock()
		defer ns.mu.Unlock()
		nsID, err := ns.id(s)
		if err != nil {
			return nil, err
		}
		value, err := boxSwiftString(s, id)
		if err != nil {
			return nil, err
		}
		optional := swiftui.SwiftOptional[swiftValue]{Value: value, Present: true}
		var out *swiftui.SwiftOpaqueValue
		if union {
			out, err = s.lib.GlassEffectUnion(base, optional, nsID)
		} else {
			out, err = s.lib.GlassEffectID(base, optional, nsID)
		}
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	})
}

// id returns the native namespace for the receiving library. The caller holds
// mu through its borrowed Swift call.
func (ns *Namespace) id(s *Scope) (*swiftui.NamespaceID, error) {
	if ns.closed {
		return nil, swiftgo.ErrClosed
	}
	if id := ns.ids[s.lib]; id != nil {
		return id, nil
	}
	for lib, id := range ns.ids {
		if lib.Closed() {
			_ = id.Close()
			delete(ns.ids, lib)
		}
	}
	value := s.lib.Namespace().New()
	if value == nil {
		return nil, s.valueError()
	}
	defer value.Close()
	id := value.WrappedValue()
	if id == nil {
		return nil, s.valueError()
	}
	if ns.ids == nil {
		ns.ids = make(map[*swiftui.Library]*swiftui.NamespaceID)
	}
	ns.ids[s.lib] = id
	return id, nil
}
