//go:build darwin && arm64

package swiftui

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftkeypath"
	"github.com/tmc/swiftgo/swiftproto"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// GoView is a SwiftUI view whose body is evaluated by Go inside SwiftUI's
// attribute graph.
//
// Every GoView is a value of one runtime-synthesized Swift struct
//
//	struct GoView: View {
//		var id: Int
//		@State var _rev: Int
//		@Environment(\.self) var _env: EnvironmentValues
//		var body: AnyView { /* calls Go */ }
//	}
//
// registered once per process with [swiftproto]. SwiftUI discovers the
// State and Environment fields as dynamic properties and installs their
// storage before each body evaluation, so the body function can read the live
// [swiftui.EnvironmentValues] and [GoView.Invalidate] can re-evaluate the body
// without replacing the hosting view's root.
//
// Create a GoView with [NewGoView], host it like any [swiftui.View], and call
// [GoView.Close] when done. Methods other than Close and Err must be called on
// the macOS main thread.
type GoView struct {
	lib *swiftuibind.Library
	rt  *goViewRuntime
	id  int64
	fn  func(*BodyContext) Viewable
	val *swiftgo.Value

	mu     sync.Mutex
	closed bool
	err    error
	rev    *swiftruntime.ManagedValue // copy of SwiftUI's installed State<Int>
}

// BodyContext is passed to a [GoView] body function. It is valid only for the
// duration of the call.
type BodyContext struct {
	g     *GoView
	self  uintptr
	rev   int
	scope *Scope
}

// Revision returns the GoView's SwiftUI State revision, which
// [GoView.Invalidate] increments.
func (c *BodyContext) Revision() int { return c.rev }

// environment returns a copy of the SwiftUI environment the view is evaluated
// in. The value is closed when the body function returns.
func (c *BodyContext) environment() (*swiftuibind.EnvironmentValues, error) {
	r := c.g.rt
	tmp, err := swiftruntime.NewManagedValue(r.envValues)
	if err != nil {
		return nil, fmt.Errorf("swiftui: allocate EnvironmentValues: %w", err)
	}
	args := [7]uintptr{r.env.Pointer()}
	if _, _, _, _, err := swiftcall.CallIndirect(r.envGet, c.self+r.envOff, uintptr(tmp.Pointer()), &args, 1); err != nil {
		return nil, fmt.Errorf("swiftui: Environment.wrappedValue: %w", err)
	}
	tmp.SetInitialized()
	ev := c.g.lib.EnvironmentValues().New()
	if ev == nil {
		_ = tmp.Destroy()
		err := c.g.lib.Err()
		if err == nil {
			err = swiftgo.ErrClosed
		}
		return nil, fmt.Errorf("swiftui: EnvironmentValues.New: %w", err)
	}
	err = ev.SwiftValue().Mutate(func(p unsafe.Pointer) error {
		if err := r.envValues.Destroy(p); err != nil {
			return err
		}
		return r.envValues.Take(p, tmp.Pointer())
	})
	if err != nil {
		_ = tmp.Destroy()
		_ = ev.Close()
		return nil, fmt.Errorf("swiftui: EnvironmentValues: %w", err)
	}
	tmp.Discard()
	c.scope.Track(ev)
	return ev, nil
}

// ColorScheme reports the environment's color scheme.
func (c *BodyContext) ColorScheme() (ColorScheme, error) {
	ev, err := c.environment()
	if err != nil {
		return 0, err
	}
	return colorSchemeFromBind(ev.ColorScheme()), nil
}

var goViewIDs atomic.Int64

// goViews maps a GoView id field to its *GoView.
var goViews sync.Map

// NewGoView returns a GoView whose SwiftUI body is body(ctx).
func NewGoView(body func(*BodyContext) Viewable) (*GoView, error) {
	return newGoViewWithLib(nil, body)
}

func newGoViewWithLib(lib *swiftuibind.Library, body func(*BodyContext) Viewable) (*GoView, error) {
	if body == nil {
		return nil, errors.New("swiftui: NewGoView: nil body")
	}
	if lib == nil {
		lib = swiftuibind.Default()
	}
	r, err := loadGoViewRuntime()
	if err != nil {
		return nil, err
	}
	g := &GoView{lib: lib, rt: r, id: goViewIDs.Add(1), fn: body}
	g.val, err = lib.SwiftLibrary().NewValue(r.typ, r.initValue(g.id))
	if err != nil {
		return nil, fmt.Errorf("swiftui: NewGoView: %w", err)
	}
	goViews.Store(g.id, g)
	return g, nil
}

// SwiftValue returns the GoView struct value. It implements [swiftui.View].
func (g *GoView) SwiftValue() *swiftgo.Value {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.val
}

// SwiftType returns the synthesized GoView struct metadata.
func (g *GoView) SwiftType() (swiftruntime.Type, error) {
	if g.SwiftValue() == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return g.rt.typ, nil
}

// view lets a GoView be used as a [Viewable] child of other ui views.
func (g *GoView) view() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if g.SwiftValue() == nil {
			return nil, swiftgo.ErrClosed
		}
		return g, nil
	}}
}

// Err returns the first error recorded while SwiftUI evaluated the body.
func (g *GoView) Err() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.err
}

func (g *GoView) fail(err error) {
	g.mu.Lock()
	if g.err == nil {
		g.err = err
	}
	g.mu.Unlock()
}

// Invalidate increments the view's SwiftUI State revision so SwiftUI
// re-evaluates its body on the next graph update. It is a no-op until SwiftUI
// has evaluated the body once.
func (g *GoView) Invalidate() error {
	// Set through a private copy without holding g.mu: SwiftUI may re-enter
	// the body, which replaces g.rev.
	r := g.rt
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return swiftgo.ErrClosed
	}
	if g.rev == nil {
		g.mu.Unlock()
		return nil
	}
	st, err := swiftruntime.NewManagedValue(r.state)
	if err == nil {
		err = st.InitializeCopy(g.rev.Pointer())
	}
	g.mu.Unlock()
	if err != nil {
		return fmt.Errorf("swiftui: copy State: %w", err)
	}
	defer st.Destroy()

	self := uintptr(st.Pointer())
	rev, err := r.readState(self)
	if err != nil {
		return err
	}
	next := int64(rev + 1)
	args := [7]uintptr{uintptr(unsafe.Pointer(&next)), r.state.Pointer()}
	_, _, _, _, err = swiftcall.Call(r.stateSet, self, &args, 2)
	if err != nil {
		return fmt.Errorf("swiftui: State.wrappedValue set: %w", err)
	}
	return nil
}

// Close unregisters the body function and releases the view's Swift values.
// SwiftUI copies that outlive Close render an empty view. Close is idempotent.
func (g *GoView) Close() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return nil
	}
	g.closed = true
	goViews.Delete(g.id)
	rev, val := g.rev, g.val
	g.rev, g.val = nil, nil
	g.mu.Unlock()

	var errs []error
	if rev != nil {
		errs = append(errs, rev.Destroy())
	}
	errs = append(errs, val.Close())
	return errors.Join(errs...)
}

// body evaluates g's body for the GoView value at self and returns a +1
// AnyView storage reference. The body's intermediate Swift values are closed
// before body returns, including when the body function panics.
func (g *GoView) body(self uintptr) (storage uintptr, err error) {
	r := g.rt
	stateAddr := self + r.revOff
	rev, err := r.readState(stateAddr)
	if err != nil {
		return 0, err
	}
	if err := g.captureState(stateAddr); err != nil {
		return 0, err
	}

	scope := newScope(g.lib)
	defer func() {
		if cerr := scope.Close(); err == nil {
			err = cerr
		}
	}()
	ctx := &BodyContext{g: g, self: self, rev: rev, scope: scope}
	var root View
	if v := g.fn(ctx); v != nil {
		root = v.view()
	}
	concrete, err := root.materialize(scope)
	if err != nil {
		return 0, err
	}
	av, err := g.lib.AnyView().New(concrete)
	if err != nil {
		return 0, fmt.Errorf("swiftui: AnyView.New: %w", err)
	}
	err = av.SwiftValue().Borrow(func(p unsafe.Pointer) error {
		storage = *(*uintptr)(p)
		return nil
	})
	if err != nil {
		_ = av.Close()
		return 0, err
	}
	av.SwiftValue().Discard() // the +1 storage reference moves to SwiftUI
	return storage, nil
}

// captureState replaces g's copy of SwiftUI's installed State<Int>.
func (g *GoView) captureState(addr uintptr) error {
	r := g.rt
	mv, err := swiftruntime.NewManagedValue(r.state)
	if err != nil {
		return err
	}
	if err := mv.InitializeCopy(unsafe.Add(nil, addr)); err != nil {
		return err
	}
	g.mu.Lock()
	old := g.rev
	g.rev = mv
	g.mu.Unlock()
	if old != nil {
		return old.Destroy()
	}
	return nil
}

// goViewRuntime holds the process-lifetime GoView struct type and the SwiftUI
// entry points it uses. Swift cannot unregister a conformance, so it is never
// released.
type goViewRuntime struct {
	rt   *swiftruntime.Runtime
	typ  swiftruntime.Type
	conf *swiftproto.Conformance

	idOff, revOff, envOff uintptr

	intType   swiftruntime.Type
	state     swiftruntime.Type // State<Int>
	env       swiftruntime.Type // Environment<EnvironmentValues>
	envValues swiftruntime.Type

	stateInit, stateGet, stateSet uintptr
	envInit, envGet               uintptr
	selfPath                      *swiftkeypath.Path // \EnvironmentValues.self

	emptyBody uintptr // AnyView(EmptyView()) storage, never released
}

var loadGoViewRuntime = sync.OnceValues(func() (*goViewRuntime, error) {
	r, err := newGoViewRuntime()
	if err != nil {
		return nil, fmt.Errorf("swiftui: register GoView: %w", err)
	}
	return r, nil
})

func newGoViewRuntime() (*goViewRuntime, error) {
	rt, err := swiftruntime.Open()
	if err != nil {
		return nil, err
	}
	if err := rt.Load(swiftuibind.DefaultImage); err != nil {
		return nil, err
	}
	var firstErr error
	sym := func(name string) uintptr {
		if firstErr != nil {
			return 0
		}
		addr, err := rt.Symbol(name)
		if err != nil {
			firstErr = err
		}
		return addr
	}
	typeOf := func(accessor string, args ...uintptr) swiftruntime.Type {
		fn := sym(accessor)
		if firstErr != nil {
			return swiftruntime.Type{}
		}
		t, err := rt.InstantiateGeneric(fn, args...)
		if err != nil {
			firstErr = fmt.Errorf("%s: %w", accessor, err)
		}
		return t
	}

	r := &goViewRuntime{rt: rt}
	if r.intType, err = rt.TypeByMangledName("Si"); err != nil {
		return nil, err
	}
	r.envValues = typeOf("$s7SwiftUI17EnvironmentValuesVMa")
	r.state = typeOf("$s7SwiftUI5StateVMa", r.intType.Pointer())
	r.env = typeOf("$s7SwiftUI11EnvironmentVMa", r.envValues.Pointer())
	r.stateInit = sym("$s7SwiftUI5StateV12wrappedValueACyxGx_tcfC")
	r.stateGet = sym("$s7SwiftUI5StateV12wrappedValuexvg")
	r.stateSet = sym("$s7SwiftUI5StateV12wrappedValuexvs")
	r.envInit = sym("$s7SwiftUI11EnvironmentVyACyxGs7KeyPathCyAA0C6ValuesVxGcfC")
	r.envGet = sym("$s7SwiftUI11EnvironmentV12wrappedValuexvg")
	stateMn := sym("$s7SwiftUI5StateVMn")
	envMn := sym("$s7SwiftUI11EnvironmentVMn")
	anyViewMn := sym("$s7SwiftUI7AnyViewVMn")
	anyViewWT := sym("$s7SwiftUI7AnyViewVAA0D0AAWP")
	viewProto := sym("$s7SwiftUI4ViewMp")
	reqBodyConf := sym("$s7SwiftUI4ViewP4BodyAC_AaBTn")
	reqBodyType := sym("$s4Body7SwiftUI4ViewPTl")
	reqBody := sym("$s7SwiftUI4ViewP4body4BodyQzvgTq")
	anyViewInit := sym("$s7SwiftUI7AnyViewVyACxcAA0D0RzlufC")
	emptyView := sym("$s7SwiftUI9EmptyViewVN")
	emptyViewWT := sym("$s7SwiftUI9EmptyViewVAA0D0AAWP")
	if firstErr != nil {
		return nil, firstErr
	}

	kp, err := swiftkeypath.New(rt)
	if err != nil {
		return nil, err
	}
	if r.selfPath, err = kp.Identity(r.envValues); err != nil {
		return nil, err
	}

	st, err := swiftproto.DefineStruct(rt, swiftproto.StructSpec{
		Module: "SwiftGo",
		Name:   "GoView",
		Fields: []swiftproto.Field{
			{Name: "id", Type: r.intType, ReadOnly: true},
			{Name: "_rev", Type: r.state, TypeDescriptor: stateMn, MangledType: "ySiG"},
			{Name: "_env", Type: r.env, TypeDescriptor: envMn, MangledType: "y7SwiftUI17EnvironmentValuesVG"},
		},
	})
	if err != nil {
		return nil, err
	}
	r.typ = st.Type()
	for _, f := range []struct {
		name string
		off  *uintptr
	}{
		{"id", &r.idOff},
		{"_rev", &r.revOff},
		{"_env", &r.envOff},
	} {
		off, ok := st.FieldOffset(f.name)
		if !ok {
			return nil, fmt.Errorf("GoView field %s has no offset", f.name)
		}
		*f.off = off
	}

	// The fallback body for unknown, closed, or failing views.
	var empty byte
	args := [7]uintptr{uintptr(unsafe.Pointer(&empty)), emptyView, emptyViewWT}
	r.emptyBody, _, _, _, err = swiftcall.Call(anyViewInit, 0, &args, 3)
	if err != nil {
		return nil, fmt.Errorf("AnyView(EmptyView()): %w", err)
	}

	r.conf, err = swiftproto.RegisterConformance(rt, swiftproto.ConformanceSpec{
		Type:     st,
		Protocol: swiftruntime.ProtocolFromPointer(viewProto),
		Witnesses: []swiftproto.Witness{
			swiftproto.AssociatedConformanceWitness(reqBodyConf, anyViewWT),
			swiftproto.AssociatedTypeSymbolicWitness(reqBodyType, anyViewMn, ""),
			swiftproto.MethodWitnessWithFallback(reqBody, r.body, r.emptyBodyTo),
		},
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

// initValue returns a [swiftgo.Library.NewValue] initializer for a GoView
// value with the given id, State(wrappedValue: 0), and Environment(\.self).
func (r *goViewRuntime) initValue(id int64) func(unsafe.Pointer) error {
	return func(dst unsafe.Pointer) error {
		base := uintptr(dst)
		*(*int64)(unsafe.Add(dst, r.idOff)) = id

		var zero int64
		args := [7]uintptr{uintptr(unsafe.Pointer(&zero)), r.intType.Pointer()}
		if _, _, _, _, err := swiftcall.CallIndirect(r.stateInit, 0, base+r.revOff, &args, 2); err != nil {
			return fmt.Errorf("State.init(wrappedValue:): %w", err)
		}
		if err := r.selfPath.Retain(); err != nil { // consumed by Environment.init
			_ = r.state.Destroy(unsafe.Add(dst, r.revOff))
			return err
		}
		args = [7]uintptr{r.selfPath.Object(), r.envValues.Pointer()}
		if _, _, _, _, err := swiftcall.CallIndirect(r.envInit, 0, base+r.envOff, &args, 2); err != nil {
			_ = r.state.Destroy(unsafe.Add(dst, r.revOff))
			r.rt.Release(r.selfPath.Object())
			return fmt.Errorf("Environment.init(_:): %w", err)
		}
		return nil
	}
}

// readState returns the wrappedValue of the State<Int> at addr. Reading it in
// the body registers the dependency SwiftUI uses to re-evaluate the body.
func (r *goViewRuntime) readState(addr uintptr) (int, error) {
	out := new(int64)
	var pin runtime.Pinner
	pin.Pin(out)
	defer pin.Unpin()
	args := [7]uintptr{r.state.Pointer()}
	if _, _, _, _, err := swiftcall.CallIndirect(r.stateGet, addr, uintptr(unsafe.Pointer(out)), &args, 1); err != nil {
		return 0, fmt.Errorf("swiftui: State.wrappedValue: %w", err)
	}
	return int(*out), nil
}

// body is the GoView.body getter witness: x20 holds the GoView value address
// and x8 the AnyView result address. A failing or panicking body renders an
// empty view and records the error for [GoView.Err].
func (r *goViewRuntime) body(f *swiftproto.Frame) {
	var buf [8]byte
	swiftproto.ReadBytes(f.Self+r.idOff, buf[:])
	id := int64(binary.LittleEndian.Uint64(buf[:]))
	v, ok := goViews.Load(id)
	if !ok {
		r.emptyBodyTo(f)
		return
	}
	g := v.(*GoView)
	storage, err := func() (storage uintptr, err error) {
		defer func() {
			if p := recover(); p != nil {
				storage, err = 0, fmt.Errorf("swiftui: GoView body panicked: %v", p)
			}
		}()
		return g.body(f.Self)
	}()
	if err != nil {
		g.fail(err)
	}
	if storage == 0 {
		r.emptyBodyTo(f)
		return
	}
	binary.LittleEndian.PutUint64(buf[:], uint64(storage))
	swiftproto.WriteBytes(f.Ret, buf[:])
}

// emptyBodyTo writes a +1 AnyView(EmptyView()) to the body result.
func (r *goViewRuntime) emptyBodyTo(f *swiftproto.Frame) {
	r.rt.Retain(r.emptyBody) // r.rt is never closed
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], uint64(r.emptyBody))
	swiftproto.WriteBytes(f.Ret, buf[:])
}
