//go:build darwin && arm64

package native

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/viewref"
)

type systemSymbols struct {
	retain       func(uintptr) uintptr
	release      func(uintptr)
	emptyInit    uintptr
	emptyType    uintptr
	emptyWitness uintptr
	anyInit      uintptr
	hostMetadata uintptr
	hostInit     uintptr
	fittingSize  objc.SEL
}

var system = sync.OnceValues(loadSystem)

var mainThread = sync.OnceValues(func() (func() int32, error) {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		return nil, fmt.Errorf("resolve pthread_main_np: %w", err)
	}
	var check func() int32
	purego.RegisterFunc(&check, addr)
	return check, nil
})

func checkMainThread() error {
	check, err := mainThread()
	if err != nil {
		return err
	}
	if check() == 0 {
		return ErrMainThread
	}
	return nil
}

func checkVersion(version string) error {
	part, _, _ := strings.Cut(version, ".")
	major, err := strconv.Atoi(part)
	if err != nil || major < 26 {
		return fmt.Errorf("%w: running %q", ErrUnavailable, version)
	}
	return nil
}

func loadSystem() (symbols systemSymbols, err error) {
	version, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return systemSymbols{}, fmt.Errorf("read macOS version: %w", err)
	}
	if err := checkVersion(version); err != nil {
		return systemSymbols{}, err
	}
	ui, err := purego.Dlopen("/System/Library/Frameworks/SwiftUI.framework/SwiftUI", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return systemSymbols{}, fmt.Errorf("open SwiftUI: %w", err)
	}
	defer func() {
		if err != nil {
			_ = purego.Dlclose(ui)
		}
	}()
	core, err := purego.Dlopen("/usr/lib/swift/libswiftCore.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return systemSymbols{}, fmt.Errorf("open Swift Core: %w", err)
	}
	defer func() {
		if err != nil {
			_ = purego.Dlclose(core)
		}
	}()
	resolve := func(image uintptr, name string) uintptr {
		if err != nil {
			return 0
		}
		var addr uintptr
		addr, err = purego.Dlsym(image, name)
		if err != nil {
			err = fmt.Errorf("resolve %s: %w", name, err)
		}
		return addr
	}

	anyType := resolve(ui, "$s7SwiftUI7AnyViewVN")
	anyWitness := resolve(ui, "$s7SwiftUI7AnyViewVAA0D0AAWP")
	hostAccessor := resolve(ui, "$s7SwiftUI13NSHostingViewCMa")
	symbols.emptyInit = resolve(ui, "$s7SwiftUI9EmptyViewVACycfC")
	symbols.emptyType = resolve(ui, "$s7SwiftUI9EmptyViewVN")
	symbols.emptyWitness = resolve(ui, "$s7SwiftUI9EmptyViewVAA0D0AAWP")
	symbols.anyInit = resolve(ui, "$s7SwiftUI7AnyViewVyACxcAA0D0RzlufC")
	symbols.hostInit = resolve(ui, "$s7SwiftUI13NSHostingViewC04rootD0ACyxGx_tcfC")
	retain := resolve(core, "swift_retain")
	release := resolve(core, "swift_release")
	if err != nil {
		return systemSymbols{}, err
	}
	purego.RegisterFunc(&symbols.retain, retain)
	purego.RegisterFunc(&symbols.release, release)
	// Complete generic metadata request followed by AnyView metadata and
	// its View witness. These arguments and the result use x0–x2/x0–x1.
	meta, state, _ := purego.SyscallN(hostAccessor, 0, anyType, anyWitness)
	if meta == 0 || state != 0 {
		return systemSymbols{}, fmt.Errorf("resolve complete NSHostingView<AnyView> metadata")
	}
	symbols.hostMetadata = meta
	symbols.fittingSize = objc.RegisterName("fittingSize")
	return symbols, nil
}

// Host owns an AppKit NSHostingView. Call Close on the main thread. A Go copy
// shares the same host and close state.
type Host struct{ state *hostState }

type hostState struct {
	view        objc.ID
	borrows     int
	fittingSize objc.SEL
}

// NewARView creates an NSHostingView for ARKit's empty macOS placeholder.
// Call it on the macOS main thread. The caller owns the returned Host.
func NewARView() (*Host, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// A wrong-thread first call must not poison the process-wide cache.
	if err := checkMainThread(); err != nil {
		return nil, err
	}
	symbols, err := system()
	if err != nil {
		return nil, err
	}

	// These three direct calls mirror the checked-in EmptyView, AnyView,
	// and NSHostingView generated plans. EmptyView has zero-size storage.
	purego.SyscallN(symbols.emptyInit)
	var root uintptr
	var pin runtime.Pinner
	pin.Pin(&root)
	defer pin.Unpin()
	slot := uintptr(unsafe.Pointer(&root))
	word, _, _ := purego.SyscallN(symbols.anyInit, slot, symbols.emptyType, symbols.emptyWitness)
	erased, err := viewref.AdoptValue(word, func(word uintptr) (uintptr, error) {
		return symbols.retain(word), nil
	}, symbols.release)
	if err != nil {
		return nil, fmt.Errorf("adopt native AnyView: %w", err)
	}
	defer erased.Close()
	var view uintptr
	err = erased.WithValue(func(word uintptr) error {
		// The host initializer consumes the indirect AnyView. Retain its
		// one storage reference so the owned source can still be closed.
		root = symbols.retain(word)
		view, _, _ = purego.SyscallN(hostInitTrampolinePC, symbols.hostInit, slot, symbols.hostMetadata)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if view == 0 {
		return nil, fmt.Errorf("initialize NSHostingView<AnyView>")
	}
	return &Host{&hostState{view: objc.ID(view), fittingSize: symbols.fittingSize}}, nil
}

// WithNSView lends the AppKit NSView address during fn. Call on the main
// thread. The value is an NSView, suitable for AppKit container operations.
func (h *Host) WithNSView(fn func(uintptr) error) error {
	if h == nil || h.state == nil {
		return ErrClosed
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := checkMainThread(); err != nil {
		return err
	}
	s := h.state
	if s.view == 0 {
		return ErrClosed
	}
	if fn == nil {
		return fmt.Errorf("borrow NSView: nil callback")
	}
	s.borrows++
	defer func() { s.borrows-- }()
	return fn(uintptr(s.view))
}

// FittingSize returns the host's intrinsic ideal size in points. Call it on
// the main thread.
func (h *Host) FittingSize() (width, height float64, err error) {
	type size struct{ width, height float64 }
	err = h.WithNSView(func(view uintptr) error {
		s := objc.Send[size](objc.ID(view), h.state.fittingSize)
		width, height = s.width, s.height
		return nil
	})
	return
}

// Close releases the host on the main thread. It is idempotent.
func (h *Host) Close() error {
	if h == nil || h.state == nil {
		return nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := checkMainThread(); err != nil {
		return err
	}
	s := h.state
	if s.borrows != 0 {
		return ErrInUse
	}
	if s.view != 0 {
		view := s.view
		s.view = 0
		view.Send(objc.RegisterName("release"))
	}
	return nil
}

var hostInitTrampolinePC uintptr
