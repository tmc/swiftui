//go:build darwin && arm64

package swiftui

import (
	"math"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ScrollViewPosition requests a native vertical scroll offset for content.
// A negative or non-finite offset leaves the current position alone.
// Use NewStateFunc with a nil equality function to deliver repeated requests.
func ScrollViewPosition(offset *State[float64], content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		value, err := materializeChildren(s, []Viewable{content})
		if err != nil {
			return nil, err
		}
		position, err := scrollPositionFor(s, offset)
		if err != nil {
			return nil, err
		}
		storage := position.value
		seed, err := storage.Clone()
		if err != nil {
			return nil, err
		}
		defer seed.Close()
		wide, err := s.lib.Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
			Fallback: swiftValue{seed},
			BuildOwned: func() (swiftuibind.SwiftValue, error) {
				copy, err := storage.Clone()
				return swiftValue{copy}, err
			},
		}, func(src unsafe.Pointer) error {
			typ := storage.Type()
			return storage.Mutate(func(dst unsafe.Pointer) error {
				return typ.Assign(dst, src)
			})
		})
		if err != nil {
			return nil, err
		}
		defer wide.Close()
		owned, err := wide.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		binding, err := s.lib.BindingScrollPosition().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer binding.Close()
		view, err := s.lib.ScrollPositionDefault(value, binding)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

type scrollPositionKey struct {
	host   renderTracker
	offset *State[float64]
}

type scrollPositionState struct {
	value   *swiftgo.Value
	plan    *swiftgo.BoundPlan
	request atomic.Uint64
	applied uint64
}

var scrollPositions sync.Map // scrollPositionKey -> *scrollPositionState

func scrollPositionFor(s *Scope, offset *State[float64]) (*scrollPositionState, error) {
	host := currentRenderTracker()
	key := scrollPositionKey{host, offset}
	var position *scrollPositionState
	if host != nil && offset != nil {
		if existing, ok := scrollPositions.Load(key); ok {
			position = existing.(*scrollPositionState)
		}
	}
	if position == nil {
		seed, err := newScrollPosition(s)
		if err != nil {
			return nil, err
		}
		value, err := scrollBindingStorage(seed)
		if err != nil {
			return nil, err
		}
		lib, err := scrollBindingLibrary()
		if err != nil {
			value.Close()
			return nil, err
		}
		call, err := lib.Bind(scrollPositionToY)
		if err != nil {
			value.Close()
			return nil, err
		}
		position = &scrollPositionState{value: value, plan: call}
		position.request.Store(1)
		if host != nil && offset != nil {
			unsubscribe := offset.Subscribe(func() {
				position.request.Add(1)
				host.notifyDirty()
			})
			scrollPositions.Store(key, position)
			cleanup := func() {
				unsubscribe()
				scrollPositions.Delete(key)
				value.Close()
			}
			if h, ok := host.(*Host); ok {
				h.trackClose(cleanup)
			} else {
				host.trackSub(cleanup)
			}
		}
	}
	if offset != nil {
		version := position.request.Load()
		if version != position.applied {
			y := offset.Get()
			if y >= 0 && !math.IsInf(y, 0) {
				err := position.value.Mutate(func(ptr unsafe.Pointer) error {
					_, err := position.plan.Execute(uintptr(ptr), 0, []swiftcall.Arg{swiftcall.Float64(y)})
					return err
				})
				if err != nil {
					return nil, err
				}
			}
			position.applied = version
		}
	}
	return position, nil
}

// Swift can keep its Binding callbacks after the render Scope closes.
// Keep the owned binding value in one process-lifetime Swift runtime so its
// cleanup can release Swift storage even after the hosting library closes.
var scrollBindingLibrary = sync.OnceValues(func() (*swiftgo.Library, error) {
	lib, err := swiftuibind.Open(swiftgo.WithAutoClose())
	if err != nil {
		return nil, err
	}
	return lib.SwiftLibrary(), nil
})

func scrollBindingStorage(seed swiftValue) (*swiftgo.Value, error) {
	lib, err := scrollBindingLibrary()
	if err != nil {
		return nil, err
	}
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeFromPointer(seed.Type().Pointer())
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return seed.Borrow(func(src unsafe.Pointer) error {
			return typ.Copy(dst, src)
		})
	})
}

// SwiftGen extracted this plan from Swift's ScrollPosition() call. The
// default metatype is Never. Only the Hashable witness has an ABI word.
var scrollPositionInit = swiftcall.Plan{
	Symbol:         "$s7SwiftUI14ScrollPositionV6idTypeACxm_tcSHRzs8SendableRzlufC",
	IndirectResult: true,
	Args:           []swiftcall.ArgSpec{{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1}},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var scrollPositionToY = swiftcall.Plan{
	Symbol: "$s7SwiftUI14ScrollPositionV8scrollTo1yy12CoreGraphics7CGFloatV_tF",
	Self:   swiftcall.SelfPointer,
	Args:   []swiftcall.ArgSpec{{Kind: swiftcall.KindFloat, Width: 8, Align: 8, Reg: 0, Stack: -1}},
}

func newScrollPosition(s *Scope) (swiftValue, error) {
	lib := s.lib.SwiftLibrary()
	typ, err := s.lib.ScrollPosition().SwiftType()
	if err != nil {
		return swiftValue{}, err
	}
	never, err := lib.TypeByMangledName("s5NeverO")
	if err != nil {
		return swiftValue{}, err
	}
	hashable, err := s.lib.Protocol("$sSHMp")
	if err != nil {
		return swiftValue{}, err
	}
	witness, err := never.WitnessTable(hashable)
	if err != nil {
		return swiftValue{}, err
	}
	args := []swiftcall.Arg{swiftcall.Int(never.Pointer())}
	call, err := lib.Bind(scrollPositionInit)
	if err != nil {
		return swiftValue{}, err
	}
	pos, err := lib.NewValue(typ, func(ptr unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(ptr), args, never.Pointer(), witness)
		return err
	})
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(pos)
	return swiftValue{pos}, nil
}
