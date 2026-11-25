//go:build darwin && arm64

package swiftui

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Host owns a SwiftUI [swiftui.NSHostingController] whose root view is a
// single [GoView] evaluating a Go render function.
//
// The hosting controller's root view is set once, so SwiftUI keeps view
// identity (AppKit views, focus, scroll offsets) across renders: [Host.Render]
// invalidates the GoView and flushes the SwiftUI graph instead of replacing
// the root view.
//
// All methods that touch SwiftUI ([NewHost], [NewHostForWindow], [Host.Render],
// [Host.RenderIfDirty], [Host.FittingSize], [Host.SizeThatFits], and [Host.Close])
// must be called on the
// macOS main thread. [Host.MarkDirty], [Host.Dirty], [Host.BindChan], and
// [Host.BindStream] are safe for concurrent use from any goroutine.
type Host struct {
	lib      *swiftuibind.Library
	ownsLib  bool
	renderFn func() Viewable
	root     *GoView
	ctrl     *swiftuibind.NSHostingController[*swiftuibind.AnyView]

	dirty    atomic.Bool
	closeMu  sync.Mutex
	closed   atomic.Bool
	onDirty  atomic.Pointer[func()]
	renderMu sync.Mutex

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	subMu         sync.Mutex
	unsubs        []func()
	closeCleanups []func()

	// Outcome of the latest body evaluation; main thread only.
	windowRenderID uintptr
	bodyErr        error
	panicked       bool
	panicVal       any
}

// NewHost creates a [Host] backed by NSHostingController<AnyView> and performs
// the initial render.
// A panic in render propagates to the caller.
// Call NewHost on the macOS main thread.
func NewHost(render func() Viewable) (*Host, error) {
	return newHost(nil, render, hostLayout)
}

// NewHostForWindow creates a [Host] that measures the initial render and
// defers AppKit layout until its hosting controller is attached to a window.
// Use it when embedding a host in a window. Call it on the macOS main thread.
func NewHostForWindow(render func() Viewable) (*Host, error) {
	return newHost(nil, render, hostMeasure)
}

func newHostWithLib(lib *swiftuibind.Library, render func() Viewable) (*Host, error) {
	return newHost(lib, render, hostLayout)
}

type hostPreparation int

const (
	hostLayout hostPreparation = iota
	hostMeasure
	hostDefer
)

func newHost(lib *swiftuibind.Library, render func() Viewable, prepare hostPreparation) (*Host, error) {
	if render == nil {
		return nil, fmt.Errorf("swiftui: NewHost: nil render function")
	}
	ownsLib := false
	if lib == nil {
		var err error
		lib, err = swiftuibind.Open(swiftgo.WithAutoClose())
		if err != nil {
			return nil, fmt.Errorf("swiftui: open SwiftUI: %w", err)
		}
		ownsLib = true
	}

	ctx, cancel := context.WithCancel(context.Background())
	h := &Host{
		lib:      lib,
		ownsLib:  ownsLib,
		renderFn: render,
		ctx:      ctx,
		cancel:   cancel,
	}
	ok := false
	defer func() {
		if !ok {
			_ = h.Close()
		}
	}()

	var err error
	if h.root, err = newGoViewWithLib(lib, h.body); err != nil {
		return nil, err
	}
	rootAny, err := lib.AnyView().New(h.root)
	if err != nil {
		return nil, fmt.Errorf("swiftui: AnyView.New: %w", err)
	}
	h.ctrl, err = lib.NSHostingController().NewRootView(rootAny)
	closeErr := rootAny.Close()
	if err != nil {
		return nil, fmt.Errorf("swiftui: NSHostingController.NewRootView: %w", err)
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if prepare != hostDefer {
		if err := h.flush(prepare == hostLayout); err != nil {
			return nil, err
		}
	}
	ok = true
	return h, nil
}

// controller returns the underlying SwiftUI NSHostingController for embedding
// in an AppKit NSWindow or NSViewController hierarchy.
func (h *Host) controller() *swiftuibind.NSHostingController[*swiftuibind.AnyView] {
	if h == nil {
		return nil
	}
	return h.ctrl
}

// NSView returns the AppKit NSView managed by the host's NSHostingController.
// Call NSView on the macOS main thread.
func (h *Host) NSView() (objc.ID, error) {
	if h == nil || h.closed.Load() || h.ctrl == nil {
		return 0, swiftgo.ErrClosed
	}
	return h.hostingView()
}

// Err reports an error from the latest SwiftUI body evaluation. SwiftUI can
// evaluate the body independently of Render. Call Err on the macOS main thread.
func (h *Host) Err() error {
	if h == nil || h.closed.Load() || h.root == nil {
		return swiftgo.ErrClosed
	}
	if h.bodyErr != nil {
		return h.bodyErr
	}
	return h.root.Err()
}

// SetOnDirty registers an optional callback invoked when the host transitions
// from clean to dirty (coalesced). Typical callers use it to wake their main
// run loop via dispatch_async_f or a channel.
func (h *Host) SetOnDirty(fn func()) {
	if h == nil {
		return
	}
	if fn == nil {
		h.onDirty.Store(nil)
		return
	}
	h.onDirty.Store(&fn)
}

// MarkDirty marks the host as needing a re-render, coalescing repeated calls.
func (h *Host) MarkDirty() {
	if h == nil || h.closed.Load() {
		return
	}
	if h.dirty.CompareAndSwap(false, true) {
		if p := h.onDirty.Load(); p != nil && *p != nil {
			(*p)()
		}
	}
}

// Dirty reports whether state has changed since the last [Host.Render].
func (h *Host) Dirty() bool {
	if h == nil {
		return false
	}
	return h.dirty.Load()
}

func (h *Host) notifyDirty() {
	h.MarkDirty()
}

func (h *Host) trackSub(unsub func()) {
	if unsub == nil {
		return
	}
	h.subMu.Lock()
	h.unsubs = append(h.unsubs, unsub)
	h.subMu.Unlock()
}

func (h *Host) trackClose(cleanup func()) {
	if cleanup == nil {
		return
	}
	h.subMu.Lock()
	h.closeCleanups = append(h.closeCleanups, cleanup)
	h.subMu.Unlock()
}

func (h *Host) clearCloseCleanups() {
	h.subMu.Lock()
	cleanups := h.closeCleanups
	h.closeCleanups = nil
	h.subMu.Unlock()
	for _, fn := range cleanups {
		fn()
	}
}

func (h *Host) clearSubs() {
	h.subMu.Lock()
	unsubs := h.unsubs
	h.unsubs = nil
	h.subMu.Unlock()
	for _, fn := range unsubs {
		fn()
	}
}

// Render invalidates the root [GoView] and flushes the SwiftUI graph, which
// re-evaluates the render function in a fresh [Scope] and closes its
// intermediate Swift values in LIFO order. The hosting controller's root view
// is not replaced. A panic in the render function propagates to the caller.
// Call Render on the macOS main thread.
func (h *Host) Render() error {
	if h == nil || h.closed.Load() {
		return swiftgo.ErrClosed
	}
	h.renderMu.Lock()
	defer h.renderMu.Unlock()
	if h.closed.Load() || h.ctrl == nil {
		return swiftgo.ErrClosed
	}

	h.dirty.Store(false)
	if err := h.root.Invalidate(); err != nil {
		return err
	}
	return h.flush(true)
}

// RenderIfDirty runs [Host.Render] only if the host is marked dirty.
// Call RenderIfDirty on the macOS main thread.
func (h *Host) RenderIfDirty() (bool, error) {
	if h == nil || h.closed.Load() {
		return false, swiftgo.ErrClosed
	}
	if !h.dirty.Load() {
		return false, nil
	}
	return true, h.Render()
}

// flush evaluates the root body if SwiftUI considers it invalid. The
// initial measure avoids installing tracking areas before window attachment.
// Explicit renders still lay out the hosting view and refresh its graph.
func (h *Host) flush(layout bool) error {
	h.bodyErr, h.panicked, h.panicVal = nil, false, nil
	view, err := h.hostingView()
	if err != nil {
		return err
	}
	var layoutErr error
	if layout {
		objc.Send[objc.ID](view, selLayoutSubtreeIfNeeded())
	} else {
		_, layoutErr = h.ctrl.SizeThatFits(swiftuibind.CGSize{})
	}
	return h.renderResult(layoutErr)
}

// measureAttached preserves any result recorded while the controller was
// attached, before asking SwiftUI to evaluate the size.
func (h *Host) measureAttached() error {
	if err := h.renderResult(nil); err != nil {
		return err
	}
	_, err := h.ctrl.SizeThatFits(swiftuibind.CGSize{})
	return h.renderResult(err)
}

func (h *Host) renderResult(layoutErr error) error {
	if h.panicked {
		p := h.panicVal
		h.panicked, h.panicVal = false, nil
		panic(p)
	}
	if h.bodyErr != nil {
		return h.bodyErr
	}
	return layoutErr
}

// body is the root GoView body. It records the outcome for [Host.flush].
func (h *Host) body(*BodyContext) Viewable {
	h.bodyErr = nil
	h.clearSubs()
	defer h.recordPanic()
	var root View
	if v := h.evalRender(); v != nil {
		root = v.view()
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		defer h.recordPanic()
		pushRenderTracker(h)
		defer popRenderTracker()
		v, err := root.materialize(s)
		if err != nil {
			h.bodyErr = err
		}
		return v, err
	}}
}

// recordPanic records a panic in the render function or its views for
// [Host.flush] and re-raises it for the GoView to recover. Call it deferred.
func (h *Host) recordPanic() {
	if p := recover(); p != nil {
		h.panicked, h.panicVal = true, p
		panic(p)
	}
}

func (h *Host) evalRender() Viewable {
	pushRenderTracker(h)
	defer popRenderTracker()
	return h.renderFn()
}

var (
	selView        = sync.OnceValue(func() objc.SEL { return objc.RegisterName("view") })
	selFittingSize = sync.OnceValue(func() objc.SEL { return objc.RegisterName("fittingSize") })

	selLayoutSubtreeIfNeeded = sync.OnceValue(func() objc.SEL { return objc.RegisterName("layoutSubtreeIfNeeded") })
)

// hostingView returns the NSHostingController's view.
func (h *Host) hostingView() (objc.ID, error) {
	return h.ctrl.SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		view := objc.Send[objc.ID](objc.ID(*(*uintptr)(ptr)), selView())
		if view == 0 {
			return 0, fmt.Errorf("swiftui: NSHostingController.view returned nil")
		}
		return view, nil
	})
}

// FittingSize returns the ideal intrinsic AppKit fitting size of the hosted
// root view (via NSHostingController.view.fittingSize). Call on the macOS main
// thread.
func (h *Host) FittingSize() (Size, error) {
	if h == nil || h.closed.Load() || h.ctrl == nil {
		return Size{}, swiftgo.ErrClosed
	}
	view, err := h.hostingView()
	if err != nil {
		return Size{}, err
	}
	return sizeFromBind(objc.Send[swiftuibind.CGSize](view, selFittingSize())), nil
}

// SizeThatFits returns the SwiftUI layout size that best fits proposed via
// NSHostingController.sizeThatFits(in:). Call on the macOS main thread.
func (h *Host) SizeThatFits(proposed Size) (Size, error) {
	if h == nil || h.closed.Load() || h.ctrl == nil {
		return Size{}, swiftgo.ErrClosed
	}
	sz, err := h.ctrl.SizeThatFits(proposed.toBind())
	if err != nil {
		return Size{}, err
	}
	return sizeFromBind(sz), nil
}

// BindChan bridges a Go channel into dst for the lifetime of h. The background
// goroutine exits cleanly when ch closes or [Host.Close] is called.
func (h *Host) BindChan[T comparable](ch <-chan T, dst *State[T]) {
	if h == nil || ch == nil || dst == nil {
		return
	}
	h.closeMu.Lock()
	if h.closed.Load() {
		h.closeMu.Unlock()
		return
	}
	h.wg.Add(1)
	h.closeMu.Unlock()
	go func() {
		defer h.wg.Done()
		for {
			select {
			case <-h.ctx.Done():
				return
			case v, ok := <-ch:
				if !ok {
					return
				}
				dst.Set(v)
			}
		}
	}()
}

// BindStream pulls elements from a [swiftasync.Stream] for the lifetime of h,
// invoking onValue for each element and onErr if the stream terminates with a
// non-cancellation error. The pull loop stops cleanly on [Host.Close].
func (h *Host) BindStream[T any](s *swiftasync.Stream[T], onValue func(T), onErr func(error)) {
	if h == nil || s == nil {
		return
	}
	h.closeMu.Lock()
	if h.closed.Load() {
		h.closeMu.Unlock()
		return
	}
	h.wg.Add(1)
	h.closeMu.Unlock()
	go func() {
		defer h.wg.Done()
		for v, err := range s.All(h.ctx) {
			if err != nil {
				if h.ctx.Err() == nil && onErr != nil {
					onErr(err)
				}
				return
			}
			if onValue != nil {
				onValue(v)
			}
		}
	}()
}

// Close cancels bound channels and streams, unsubscribes from tracked states,
// closes the NSHostingController and the root [GoView], and closes the SwiftUI
// library if owned by h. Close is idempotent.
func (h *Host) Close() error {
	if h == nil {
		return nil
	}
	h.closeMu.Lock()
	if h.closed.Load() {
		h.closeMu.Unlock()
		return nil
	}
	h.closed.Store(true)
	h.closeMu.Unlock()
	h.detachWindowRender()
	h.SetOnDirty(nil)
	h.cancel()
	h.wg.Wait()
	h.clearSubs()
	h.clearCloseCleanups()

	h.renderMu.Lock()
	ctrl, root := h.ctrl, h.root
	h.ctrl, h.root = nil, nil
	h.renderMu.Unlock()

	var errs []error
	if ctrl != nil {
		errs = append(errs, ctrl.Close())
	}
	errs = append(errs, root.Close())
	if h.ownsLib {
		errs = append(errs, h.lib.Close())
	}
	return errors.Join(errs...)
}
