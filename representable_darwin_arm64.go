//go:build darwin && arm64

package swiftui

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftmainloop"
	"github.com/tmc/swiftgo/swiftproto"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// NativeViewCallbacks configures an AppKit view hosted by SwiftUI. SwiftUI
// calls all callbacks on the macOS main thread. Make transfers a +1 reference
// on success. Update and Dismantle borrow the view for the duration of the call.
type NativeViewCallbacks[T ~uintptr] struct {
	Make      func() (T, error)
	Update    func(T) error
	Dismantle func(T)
}

// NativeView hosts an AppKit view under SwiftUI. Call Close after unmounting it.
type NativeView struct {
	id       uint64
	revision uint64
	makeView func() (objc.ID, error)
	update   func(objc.ID) error
	remove   func(objc.ID)
	mounted  map[objc.ID]bool
	err      error
	closed   bool
}

var nativeViews sync.Map
var nativeViewID atomic.Uint64
var nativeViewABI = sync.OnceValues(newNativeViewABI)

// NewNativeView provides a representable description of an AppKit NSView or
// subclass. Call NewNativeView, render, Err and Close on the macOS main thread.
func NewNativeView[T ~uintptr](cb NativeViewCallbacks[T]) (*NativeView, error) {
	if cb.Make == nil {
		return nil, fmt.Errorf("swiftui: native view requires a make callback")
	}
	if !swiftmainloop.OnMainThread() {
		return nil, fmt.Errorf("swiftui: native view: %w", ErrMainThread)
	}
	if _, err := nativeViewABI(); err != nil {
		return nil, err
	}
	v := &NativeView{
		id: nativeViewID.Add(1), mounted: make(map[objc.ID]bool),
		makeView: func() (objc.ID, error) {
			obj, err := cb.Make()
			return objc.ID(obj), err
		},
	}
	if cb.Update != nil {
		v.update = func(obj objc.ID) error { return cb.Update(T(obj)) }
	}
	if cb.Dismantle != nil {
		v.remove = func(obj objc.ID) { cb.Dismantle(T(obj)) }
	}
	nativeViews.Store(v.id, v)
	return v, nil
}

func (v *NativeView) view() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if v.closed {
			return nil, swiftgo.ErrClosed
		}
		r, err := nativeViewABI()
		if err != nil {
			return nil, err
		}
		lib := s.lib.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		// The conformance is process-wide. The host must see its metadata
		// through the same runtime as the other views in the render scope.
		typ, err := rt.TypeFromPointer(r.typ.Pointer())
		if err != nil {
			return nil, err
		}
		v.revision++
		val, err := lib.NewValue(typ, func(p unsafe.Pointer) error {
			*(*uint64)(unsafe.Add(p, r.idOffset)) = v.id
			*(*uint64)(unsafe.Add(p, r.revisionOffset)) = v.revision
			return nil
		})
		if err != nil {
			return nil, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	}}
}

// Err returns the first error from the native lifecycle.
func (v *NativeView) Err() error { return v.err }

func (v *NativeView) fail(err error) {
	if v.err == nil {
		v.err = err
	}
}

// Close releases callbacks after SwiftUI has dismantled every mounted view.
// If any view is still mounted, Close returns an error and can be retried.
func (v *NativeView) Close() error {
	if v == nil || v.closed {
		return nil
	}
	if len(v.mounted) != 0 {
		return fmt.Errorf("swiftui: native view is still mounted")
	}
	v.closed = true
	nativeViews.Delete(v.id)
	v.makeView, v.update, v.remove = nil, nil, nil
	return nil
}

type representableABI struct {
	typ, context             swiftruntime.Type
	idOffset, revisionOffset uintptr
	readCoordinator          uintptr
	child                    *swiftproto.Conformance
}

func newNativeViewABI() (*representableABI, error) {
	rt, err := swiftruntime.Open()
	if err != nil {
		return nil, err
	}
	if err := rt.Load(swiftuibind.DefaultImage); err != nil {
		return nil, err
	}
	intType, err := rt.TypeByMangledName("Si")
	if err != nil {
		return nil, err
	}
	st, err := swiftproto.DefineStruct(rt, swiftproto.StructSpec{
		Module: "SwiftGo", Name: "NativeView",
		Fields: []swiftproto.Field{
			{Name: "id", Type: intType, ReadOnly: true},
			{Name: "revision", Type: intType, ReadOnly: true},
		},
	})
	if err != nil {
		return nil, err
	}
	idOffset, okID := st.FieldOffset("id")
	revisionOffset, okRevision := st.FieldOffset("revision")
	if !okID || !okRevision {
		return nil, fmt.Errorf("swiftui: native view metadata has missing field offsets")
	}
	r := &representableABI{typ: st.Type(), idOffset: idOffset, revisionOffset: revisionOffset}
	var symbolErr error
	symbol := func(name string) uintptr {
		if symbolErr != nil {
			return 0
		}
		var addr uintptr
		addr, symbolErr = rt.Symbol(name)
		return addr
	}
	baseProto := symbol("$s7SwiftUI4ViewMp")
	childProto := symbol("$s7SwiftUI19NSViewRepresentableMp")
	reqBase := symbol("$s7SwiftUI19NSViewRepresentablePAA4ViewTb")
	reqBodyConf := symbol("$s7SwiftUI4ViewP4BodyAC_AaBTn")
	reqBodyType := symbol("$s4Body7SwiftUI4ViewPTl")
	reqBody := symbol("$s7SwiftUI4ViewP4body4BodyQzvgTq")
	reqGraph := symbol("$s7SwiftUI4ViewP05_makeC04view6inputsAA01_C7OutputsVAA11_GraphValueVyxG_AA01_C6InputsVtFZTq")
	reqGraphList := symbol("$s7SwiftUI4ViewP05_makeC4List4view6inputsAA01_cE7OutputsVAA11_GraphValueVyxG_AA01_cE6InputsVtFZTq")
	reqViewType := symbol("$s10NSViewType7SwiftUI0A13RepresentablePTl")
	reqCoordinator := symbol("$s11Coordinator7SwiftUI19NSViewRepresentablePTl")
	reqMake := symbol("$s7SwiftUI19NSViewRepresentableP04makeC07context0C4TypeQzAA0cD7ContextVyxG_tFTq")
	reqUpdate := symbol("$s7SwiftUI19NSViewRepresentableP06updateC0_7contexty0C4TypeQz_AA0cD7ContextVyxGtFTq")
	reqDismantle := symbol("$s7SwiftUI19NSViewRepresentableP09dismantleC0_11coordinatory0C4TypeQz_11CoordinatorQztFZTq")
	reqMakeCoordinator := symbol("$s7SwiftUI19NSViewRepresentableP15makeCoordinator0F0QzyFTq")
	neverWT := symbol("$ss5NeverO7SwiftUI4ViewACWP")
	neverMn := symbol("$ss5NeverOMn")
	makeGraph := symbol("$s7SwiftUI19NSViewRepresentablePAAE9_makeView4view6inputsAA01_F7OutputsVAA11_GraphValueVyxG_AA01_F6InputsVtFZ")
	makeGraphList := symbol("$s7SwiftUI19NSViewRepresentablePAAE13_makeViewList4view6inputsAA01_fG7OutputsVAA11_GraphValueVyxG_AA01_fG6InputsVtFZ")
	contextType := symbol("$s7SwiftUI26NSViewRepresentableContextVMa")
	r.readCoordinator = symbol("$s7SwiftUI26NSViewRepresentableContextV11coordinator11CoordinatorQzvg")
	if symbolErr != nil {
		return nil, symbolErr
	}
	base, err := swiftproto.RegisterConformance(rt, swiftproto.ConformanceSpec{
		Type: st, Protocol: swiftruntime.ProtocolFromPointer(baseProto),
		Witnesses: []swiftproto.Witness{
			swiftproto.AssociatedConformanceWitness(reqBodyConf, neverWT),
			swiftproto.AssociatedTypeSymbolicWitness(reqBodyType, neverMn, ""),
			swiftproto.MethodWitness(reqBody, func(*swiftproto.Frame) { panic("swiftui: invoked native view body") }),
			swiftproto.MethodWitness(reqGraph, r.forwardGraph(makeGraph)),
			swiftproto.MethodWitness(reqGraphList, r.forwardGraph(makeGraphList)),
		},
	})
	if err != nil {
		return nil, err
	}
	r.child, err = swiftproto.RegisterConformance(rt, swiftproto.ConformanceSpec{
		Type: st, Protocol: swiftruntime.ProtocolFromPointer(childProto),
		Witnesses: []swiftproto.Witness{
			// SwiftGo e8 emits the same resilient record for this compiler-
			// witnessed base protocol slot as for associated conformances.
			swiftproto.AssociatedConformanceWitness(reqBase, base.WitnessTable()),
			swiftproto.AssociatedTypeMangledWitness(reqViewType, "So6NSViewC"),
			swiftproto.AssociatedTypeWitness(reqCoordinator, intType),
			swiftproto.MethodWitness(reqMakeCoordinator, r.makeCoordinator),
			swiftproto.MethodWitnessWithFallback(reqMake, r.make, r.empty),
			swiftproto.MethodWitness(reqUpdate, r.update),
			swiftproto.MethodWitness(reqDismantle, r.dismantle),
		},
	})
	if err != nil {
		return nil, err
	}
	r.context, err = rt.InstantiateGeneric(contextType, r.typ.Pointer(), r.child.WitnessTable())
	if err != nil {
		return nil, fmt.Errorf("swiftui: instantiate representable context: %w", err)
	}
	return r, nil
}

// forwardGraph forwards a SwiftUI NSViewRepresentable graph witness directly to
// SwiftUI's default implementation. Witness callbacks cannot return an error
// across the FFI boundary, so an unrecoverable dispatch failure panics.
func (r *representableABI) forwardGraph(callee uintptr) func(*swiftproto.Frame) {
	return func(f *swiftproto.Frame) {
		args := [7]uintptr{f.X[0], f.X[1], f.X[2], r.child.WitnessTable()}
		if _, _, _, _, err := swiftcall.CallIndirect(callee, f.Self, f.Ret, &args, 4); err != nil {
			panic(fmt.Errorf("swiftui: representable forwardGraph: %w", err))
		}
	}
}

func (r *representableABI) makeCoordinator(f *swiftproto.Frame) {
	var id [8]byte
	swiftproto.ReadBytes(f.Self+r.idOffset, id[:])
	swiftproto.WriteBytes(f.Ret, id[:])
}

func (r *representableABI) owner(self, context uintptr) *NativeView {
	id := new(uint64)
	var pin runtime.Pinner
	pin.Pin(id)
	defer pin.Unpin()
	args := [7]uintptr{r.context.Pointer()}
	_, _, _, _, err := swiftcall.CallIndirect(r.readCoordinator, context, uintptr(unsafe.Pointer(id)), &args, 1)
	if err != nil || *id != nativeWord(self+r.idOffset) {
		return nil
	}
	return nativeOwner(*id)
}

func nativeWord(addr uintptr) uint64 {
	var bytes [8]byte
	swiftproto.ReadBytes(addr, bytes[:])
	return binary.LittleEndian.Uint64(bytes[:])
}

func nativeOwner(id uint64) *NativeView {
	v, _ := nativeViews.Load(id)
	owner, _ := v.(*NativeView)
	return owner
}

func (r *representableABI) empty(f *swiftproto.Frame) {
	f.X[0] = uintptr(objc.ID(objc.GetClass("NSView")).Send(objc.RegisterName("new")))
}

func (r *representableABI) make(f *swiftproto.Frame) {
	owner := r.owner(f.Self, f.X[0])
	if owner == nil {
		r.empty(f)
		return
	}
	obj, err := owner.makeView()
	if err != nil {
		owner.fail(err)
		r.empty(f)
		return
	}
	if obj == 0 || !objc.Send[bool](obj, objc.RegisterName("isKindOfClass:"), objc.ID(objc.GetClass("NSView"))) {
		if obj != 0 {
			obj.Send(objc.RegisterName("release"))
		}
		owner.fail(fmt.Errorf("swiftui: make callback did not return an NSView"))
		r.empty(f)
		return
	}
	if owner.mounted[obj] {
		obj.Send(objc.RegisterName("release"))
		owner.fail(fmt.Errorf("swiftui: make callback returned an already mounted view"))
		r.empty(f)
		return
	}
	owner.mounted[obj] = true
	f.X[0] = uintptr(obj)
}

func (r *representableABI) update(f *swiftproto.Frame) {
	obj := objc.ID(f.X[0])
	owner := r.owner(f.Self, f.X[1])
	if owner != nil && owner.mounted[obj] && owner.update != nil {
		if err := owner.update(obj); err != nil {
			owner.fail(err)
		}
	}
}

func (r *representableABI) dismantle(f *swiftproto.Frame) {
	obj := objc.ID(f.X[0])
	owner := nativeOwner(nativeWord(f.X[1]))
	if owner != nil && owner.mounted[obj] {
		delete(owner.mounted, obj)
		if owner.remove != nil {
			owner.remove(obj)
		}
	}
}
