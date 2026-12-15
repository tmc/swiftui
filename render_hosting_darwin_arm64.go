//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

const (
	defaultHostingWidth  = 640.0
	defaultHostingHeight = 480.0
	defaultHostingScale  = 2.0
	defaultHostingWait   = 60 * time.Millisecond
	minHostingFitSize    = 16.0
)

// RenderOptions configures host-backed offscreen PNG rendering via
// [RenderHostingPNG] and [RenderHostingFrames].
type RenderOptions struct {
	// Width and Height specify the render dimensions in points.
	// When Fit is true, or when either dimension is non-positive, the
	// view's intrinsic fittingSize is measured instead (falling back
	// to 640x480 if zero).
	Width, Height float64

	// Scale is the display scale factor (pixels per point).
	// A non-positive value defaults to 2.0.
	Scale float64

	// Fit measures the view's intrinsic fittingSize and sizes the
	// offscreen window to match (clamped to at least 16x16 points).
	Fit bool

	// ColorSpace selects the output PNG color space: "p3" (or
	// "display-p3", the default) embeds a Display-P3 ICC profile;
	// "srgb" embeds sRGB.
	ColorSpace string

	// Wait is the runloop pump duration allowing AppKit controls,
	// ScrollView, and SwiftUI animations to settle before capture.
	// A zero value defaults to 60ms.
	Wait time.Duration

	// Dark selects NSAppearanceNameDarkAqua when true and
	// NSAppearanceNameAqua when false.
	Dark bool

	// IncludeAccessibilityTree walks the live offscreen hosting view's
	// in-process NSAccessibility tree and populates
	// [RenderResult.AccessibilityTree].
	IncludeAccessibilityTree bool

	// IncludeViewHierarchy walks the live offscreen hosting view's NSView
	// subview hierarchy and populates [RenderResult.ViewHierarchy].
	IncludeViewHierarchy bool

	// AccessibilityMode enables accessibility mode on the offscreen hosting
	// view (high-contrast accessibility appearance when available) and
	// automatically captures [RenderResult.AccessibilityTree] and
	// [RenderResult.AccessibilityNodes].
	AccessibilityMode bool

	// ProfileGraph samples AttributeGraph counters around the render pass
	// and populates [RenderResult.GraphProfile].
	ProfileGraph bool

	// InactiveWindow disables the active/key offscreen window appearance.
	// By default, the offscreen window reports key and active control
	// state (without stealing desktop focus) so .borderedProminent buttons,
	// toggles, tints, and segmented controls render with active accent colors.
	InactiveWindow bool

	// CaptureMode selects the bitmap capture backend:
	//   - "" or "hosting" (default): NSView.cacheDisplayInRect:toBitmapImageRep:
	//   - "layer": CALayer.renderInContext: into a bitmap graphics context
	//   - "window": CoreGraphics window-server capture (CGWindowListCreateImage)
	//     which composites Metal layers (Chart3D) and vibrancy/selection materials.
	CaptureMode string

	// IncludeWindowChrome hosts the view in a titled NSWindow and captures
	// the window's frame view (including titlebar, navigationTitle, and
	// toolbar chrome) rather than only the content view.
	IncludeWindowChrome bool

	// Settle, when positive, polls consecutive frames up to this maximum
	// duration after the initial wait until two consecutive captures match.
	Settle time.Duration

	// DisableAnimations disables implicit CoreAnimation and AppKit
	// animations during layout and capture for deterministic still renders.
	DisableAnimations bool

	// TransparentBackground configures the offscreen window and hosting view
	// with a transparent background (non-opaque window, clear background color,
	// and clear hosting view/layer backdrop) so floating panels and shapes
	// preserve alpha=0 pixels outside the SwiftUI content bounds.
	TransparentBackground bool
}

// AccessibilityNode describes a single element in the rendered view's
// accessibility tree in top-left root-relative points.
type AccessibilityNode struct {
	Role   string  `json:"role"`
	Label  string  `json:"label,omitempty"`
	Title  string  `json:"title,omitempty"`
	Value  string  `json:"value,omitempty"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Depth  int     `json:"depth"`
}

// PreviewAction describes a single step in a headless interaction reel
// executed by [RenderHostingActions].
type PreviewAction struct {
	// Kind selects the action: "snapshot", "click", "drag", or "wait".
	Kind string

	// Label targets an accessibility element by label, title, or value for
	// "click" actions via accessibilityPerformPress.
	Label string

	// X and Y specify top-left root-relative points for coordinate "click"
	// actions or the start of a "drag" action.
	X, Y float64

	// ToX and ToY specify the ending top-left root-relative points for a
	// "drag" action.
	ToX, ToY float64

	// Duration specifies the runloop pump duration for "wait" or "drag"
	// actions.
	Duration time.Duration

	// OutPath specifies the output PNG path for "snapshot" actions.
	OutPath string
}

// RenderResult reports the actual dimensions, color space, and optional
// textual trees, accessibility nodes, and graph profile of a render.
type RenderResult struct {
	Width, Height               float64
	FittingWidth, FittingHeight float64
	PixelWidth, PixelHeight     int
	ColorSpace                  string
	AccessibilityTree       string
	AccessibilityNodes      []AccessibilityNode
	ViewHierarchy           string
	GraphProfile            *GraphProfile
	RequestedOffset         time.Duration
	ActualOffset            time.Duration
	Settled                 bool
}

// RenderHostingPNG renders root into a PNG file using an offscreen
// NSHostingController and NSWindow backing store. Unlike [RenderPNG] (which
// uses SwiftUI's ImageRenderer), RenderHostingPNG faithfully renders AppKit-
// backed controls (Toggle, TextField, Slider, ScrollView, Picker) and respects
// Dark appearance and Display-P3 color profiles.
//
// Call RenderHostingPNG on the macOS main thread via [Main], or while [Run] is
// servicing the main queue.
func RenderHostingPNG(path string, root Viewable, opts RenderOptions) (RenderResult, error) {
	if root == nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting png: nil root view")
	}
	if path == "" {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting png: empty path")
	}
	norm, err := normalizeRenderOptions(opts)
	if err != nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting png: %w", err)
	}
	var results []RenderResult
	if dispatchErr := runOnAppMain(func() {
		results, err = renderHostingFrames(root, norm, []time.Duration{norm.wait}, []string{path})
	}); dispatchErr != nil {
		err = dispatchErr
	}
	if err != nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting png: %w", err)
	}
	return results[0], nil
}

// RenderHostingFrames renders root at multiple animation timestamps from a
// single offscreen window, writing each frame to the corresponding path in
// outPaths. Offsets are elapsed durations from initial window presentation.
//
// Call RenderHostingFrames on the macOS main thread via [Main], or while [Run]
// is servicing the main queue.
func RenderHostingFrames(root Viewable, opts RenderOptions, offsets []time.Duration, outPaths []string) ([]RenderResult, error) {
	if root == nil {
		return nil, fmt.Errorf("swiftui: render hosting frames: nil root view")
	}
	if len(offsets) == 0 {
		return nil, fmt.Errorf("swiftui: render hosting frames: no frames requested")
	}
	if len(offsets) != len(outPaths) {
		return nil, fmt.Errorf("swiftui: render hosting frames: offsets length %d != outPaths length %d", len(offsets), len(outPaths))
	}
	for i, d := range offsets {
		if d < 0 {
			return nil, fmt.Errorf("swiftui: render hosting frames: negative offset at index %d", i)
		}
		if outPaths[i] == "" {
			return nil, fmt.Errorf("swiftui: render hosting frames: empty output path at index %d", i)
		}
	}
	norm, err := normalizeRenderOptions(opts)
	if err != nil {
		return nil, fmt.Errorf("swiftui: render hosting frames: %w", err)
	}
	var results []RenderResult
	if dispatchErr := runOnAppMain(func() {
		results, err = renderHostingFrames(root, norm, offsets, outPaths)
	}); dispatchErr != nil {
		err = dispatchErr
	}
	if err != nil {
		return nil, fmt.Errorf("swiftui: render hosting frames: %w", err)
	}
	return results, nil
}

// RenderHostingActions hosts root in a single offscreen window, executes
// actions in sequence, and returns one [RenderResult] per "snapshot" action.
//
// Call RenderHostingActions on the macOS main thread via [Main], or while
// [Run] is servicing the main queue.
func RenderHostingActions(root Viewable, opts RenderOptions, actions []PreviewAction) ([]RenderResult, error) {
	if root == nil {
		return nil, fmt.Errorf("swiftui: render hosting actions: nil root view")
	}
	if len(actions) == 0 {
		return nil, fmt.Errorf("swiftui: render hosting actions: no actions requested")
	}
	if err := validatePreviewActions(actions); err != nil {
		return nil, fmt.Errorf("swiftui: render hosting actions: %w", err)
	}
	norm, err := normalizeRenderOptions(opts)
	if err != nil {
		return nil, fmt.Errorf("swiftui: render hosting actions: %w", err)
	}
	var results []RenderResult
	if dispatchErr := runOnAppMain(func() {
		results, err = renderHostingActions(root, norm, actions)
	}); dispatchErr != nil {
		err = dispatchErr
	}
	if err != nil {
		return nil, fmt.Errorf("swiftui: render hosting actions: %w", err)
	}
	return results, nil
}

func validatePreviewActions(actions []PreviewAction) error {
	for i, act := range actions {
		switch act.Kind {
		case "snapshot":
			if act.OutPath == "" {
				return fmt.Errorf("action %d (snapshot): empty output path", i)
			}
		case "click":
			if act.Label == "" && (!isFiniteFloat(act.X) || !isFiniteFloat(act.Y)) {
				return fmt.Errorf("action %d (click): coordinates must be finite", i)
			}
		case "drag":
			if !isFiniteFloat(act.X) || !isFiniteFloat(act.Y) || !isFiniteFloat(act.ToX) || !isFiniteFloat(act.ToY) {
				return fmt.Errorf("action %d (drag): coordinates must be finite", i)
			}
			if act.Duration < 0 {
				return fmt.Errorf("action %d (drag): duration must be non-negative", i)
			}
		case "wait":
			if act.Duration < 0 {
				return fmt.Errorf("action %d (wait): duration must be non-negative", i)
			}
		default:
			return fmt.Errorf("action %d: unsupported kind %q", i, act.Kind)
		}
	}
	return nil
}

func isFiniteFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

type normalizedRenderOptions struct {
	width                    float64
	height                   float64
	scale                    float64
	fit                      bool
	colorSpace               string
	wait                     time.Duration
	dark                     bool
	includeAccessibilityTree bool
	includeViewHierarchy     bool
	accessibilityMode        bool
	profileGraph             bool
	inactiveWindow           bool
	captureMode              string
	explicitCaptureMode      bool
	includeWindowChrome      bool
	settle                   time.Duration
	disableAnimations        bool
	transparentBackground    bool
}

func normalizeRenderOptions(opts RenderOptions) (normalizedRenderOptions, error) {
	if math.IsNaN(opts.Width) || math.IsInf(opts.Width, 0) ||
		math.IsNaN(opts.Height) || math.IsInf(opts.Height, 0) {
		return normalizedRenderOptions{}, fmt.Errorf("width and height must be finite")
	}
	if math.IsNaN(opts.Scale) || math.IsInf(opts.Scale, 0) {
		return normalizedRenderOptions{}, fmt.Errorf("scale must be finite")
	}
	if opts.Wait < 0 {
		return normalizedRenderOptions{}, fmt.Errorf("wait duration must be non-negative")
	}
	if opts.Settle < 0 {
		return normalizedRenderOptions{}, fmt.Errorf("settle duration must be non-negative")
	}
	cs, err := normalizeColorSpace(opts.ColorSpace)
	if err != nil {
		return normalizedRenderOptions{}, err
	}
	mode, err := normalizeCaptureMode(opts.CaptureMode)
	if err != nil {
		return normalizedRenderOptions{}, err
	}
	scale := opts.Scale
	if scale <= 0 {
		scale = defaultHostingScale
	}
	wait := opts.Wait
	if wait == 0 {
		wait = defaultHostingWait
	}
	fit := opts.Fit || opts.Width <= 0 || opts.Height <= 0
	w, h := opts.Width, opts.Height
	if w <= 0 {
		w = defaultHostingWidth
	}
	if h <= 0 {
		h = defaultHostingHeight
	}
	return normalizedRenderOptions{
		width:                    w,
		height:                   h,
		scale:                    scale,
		fit:                      fit,
		colorSpace:               cs,
		wait:                     wait,
		dark:                     opts.Dark,
		includeAccessibilityTree: opts.IncludeAccessibilityTree || opts.AccessibilityMode,
		includeViewHierarchy:     opts.IncludeViewHierarchy,
		accessibilityMode:        opts.AccessibilityMode,
		profileGraph:             opts.ProfileGraph,
		inactiveWindow:           opts.InactiveWindow,
		captureMode:              mode,
		explicitCaptureMode:      strings.TrimSpace(opts.CaptureMode) != "",
		includeWindowChrome:      opts.IncludeWindowChrome,
		settle:                   opts.Settle,
		disableAnimations:        opts.DisableAnimations,
		transparentBackground:    opts.TransparentBackground,
	}, nil
}

func normalizeCaptureMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "hosting":
		return "hosting", nil
	case "layer":
		return "layer", nil
	case "window":
		return "window", nil
	default:
		return "", fmt.Errorf("unsupported capture mode %q", mode)
	}
}

func normalizeColorSpace(name string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "p3", "display-p3", "displayp3":
		return "display-p3", nil
	case "srgb":
		return "srgb", nil
	default:
		return "", fmt.Errorf("unsupported color space %q", name)
	}
}

func withHostingPool(fn func(lib *swiftuibind.Library) error) (err error) {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lib.Close()) }()

	err = func() error {
		sel := objc.RegisterName
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
		defer pool.Send(sel("drain"))
		return fn(lib)
	}()

	// Flush CoreAnimation and run one brief runloop tick after the inner
	// autorelease pool drains so AppKit finishes tearing down the closed
	// offscreen window immediately.
	sel := objc.RegisterName
	if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
		caTx.Send(sel("flush"))
	}
	pumpRunLoop(time.Millisecond)
	return err
}

var (
	offscreenAppActiveOnce  sync.Once
	offscreenAppActiveCount atomic.Int32
	offscreenAppActiveOrig  uintptr
	offscreenAppActiveReady atomic.Bool
)

func installOffscreenAppActiveOverride() {
	offscreenAppActiveOnce.Do(func() {
		handle, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		var (
			classGetInstanceMethod func(cls objc.Class, sel objc.SEL) uintptr
			methodGetIMP           func(m uintptr) uintptr
			methodSetIMP           func(m uintptr, imp uintptr) uintptr
		)
		for _, spec := range []struct {
			fn   any
			name string
		}{
			{&classGetInstanceMethod, "class_getInstanceMethod"},
			{&methodGetIMP, "method_getImplementation"},
			{&methodSetIMP, "method_setImplementation"},
		} {
			addr, err := purego.Dlsym(handle, spec.name)
			if err != nil {
				return
			}
			purego.RegisterFunc(spec.fn, addr)
		}
		cls := objc.GetClass("NSApplication")
		if cls == 0 {
			return
		}
		m := classGetInstanceMethod(cls, objc.RegisterName("isActive"))
		if m == 0 {
			return
		}
		offscreenAppActiveOrig = methodGetIMP(m)
		if offscreenAppActiveOrig == 0 {
			return
		}
		imp := objc.NewIMP(func(self objc.ID, cmd objc.SEL) bool {
			if offscreenAppActiveCount.Load() > 0 {
				return true
			}
			r1, _, _ := purego.SyscallN(offscreenAppActiveOrig, uintptr(self), uintptr(cmd))
			return byte(r1) != 0
		})
		methodSetIMP(m, uintptr(imp))
		offscreenAppActiveReady.Store(true)
	})
}

func pushOffscreenAppActive() func() {
	installOffscreenAppActiveOverride()
	if !offscreenAppActiveReady.Load() {
		return func() {}
	}
	offscreenAppActiveCount.Add(1)
	var once sync.Once
	return func() {
		once.Do(func() {
			offscreenAppActiveCount.Add(-1)
		})
	}
}

var offscreenWindowClass = sync.OnceValues(registerOffscreenWindowClass)

func registerOffscreenWindowClass() (objc.Class, error) {
	sel := objc.RegisterName
	alwaysTrue := func(objc.ID, objc.SEL) bool { return true }
	return objc.RegisterClass("TMCPureSwiftUIOffscreenWindow", objc.GetClass("NSWindow"), nil, nil, []objc.MethodDef{
		{Cmd: sel("canBecomeKeyWindow"), Fn: alwaysTrue},
		{Cmd: sel("canBecomeMainWindow"), Fn: alwaysTrue},
		{Cmd: sel("isKeyWindow"), Fn: alwaysTrue},
		{Cmd: sel("isMainWindow"), Fn: alwaysTrue},
		{Cmd: sel("_hasActiveControls"), Fn: alwaysTrue},
		{Cmd: sel("_hasKeyAppearance"), Fn: alwaysTrue},
		{Cmd: sel("_hasMainAppearance"), Fn: alwaysTrue},
	})
}

type cgCaptureSyms struct {
	saveGState               func(ctx uintptr)
	restoreGState            func(ctx uintptr)
	translateCTM             func(ctx uintptr, tx, ty float64)
	scaleCTM                 func(ctx uintptr, sx, sy float64)
	drawImage                func(ctx uintptr, x, y, w, h float64, img uintptr)
	windowListImage          func(x, y, w, h float64, listOpt uint32, windowID uint32, imgOpt uint32) uintptr
	windowListImageFromArray func(x, y, w, h float64, windowArray uintptr, imgOpt uint32) uintptr
	imageGetWidth            func(img uintptr) uintptr
	imageGetHeight           func(img uintptr) uintptr
	imageRelease             func(img uintptr)
	cfArrayCreate            func(allocator uintptr, values *uintptr, numValues int, callbacks uintptr) uintptr
	cfRelease                func(cf uintptr)
}

var (
	cgCaptureOnce sync.Once
	cgCaptureVal  *cgCaptureSyms
	cgCaptureErr  error
)

func loadCGCaptureSyms() (*cgCaptureSyms, error) {
	cgCaptureOnce.Do(func() {
		cgCaptureVal, cgCaptureErr = initCGCaptureSyms()
	})
	return cgCaptureVal, cgCaptureErr
}

func initCGCaptureSyms() (*cgCaptureSyms, error) {
	handle, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("open CoreGraphics: %w", err)
	}
	syms := &cgCaptureSyms{}
	for _, spec := range []struct {
		fn   any
		name string
	}{
		{&syms.saveGState, "CGContextSaveGState"},
		{&syms.restoreGState, "CGContextRestoreGState"},
		{&syms.translateCTM, "CGContextTranslateCTM"},
		{&syms.scaleCTM, "CGContextScaleCTM"},
		{&syms.drawImage, "CGContextDrawImage"},
		{&syms.windowListImage, "CGWindowListCreateImage"},
		{&syms.windowListImageFromArray, "CGWindowListCreateImageFromArray"},
		{&syms.imageGetWidth, "CGImageGetWidth"},
		{&syms.imageGetHeight, "CGImageGetHeight"},
		{&syms.imageRelease, "CGImageRelease"},
	} {
		addr, err := purego.Dlsym(handle, spec.name)
		if err != nil {
			return nil, fmt.Errorf("resolve %s: %w", spec.name, err)
		}
		purego.RegisterFunc(spec.fn, addr)
	}
	cfHandle, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("open CoreFoundation: %w", err)
	}
	for _, spec := range []struct {
		fn   any
		name string
	}{
		{&syms.cfArrayCreate, "CFArrayCreate"},
		{&syms.cfRelease, "CFRelease"},
	} {
		addr, err := purego.Dlsym(cfHandle, spec.name)
		if err != nil {
			return nil, fmt.Errorf("resolve %s: %w", spec.name, err)
		}
		purego.RegisterFunc(spec.fn, addr)
	}
	return syms, nil
}

func withDisabledAnimations(fn func()) {
	sel := objc.RegisterName
	caTx := objc.ID(objc.GetClass("CATransaction"))
	if caTx != 0 {
		caTx.Send(sel("begin"))
		caTx.Send(sel("setDisableActions:"), true)
		caTx.Send(sel("setAnimationDuration:"), float64(0))
	}
	nsAnimCtx := objc.ID(objc.GetClass("NSAnimationContext"))
	if nsAnimCtx != 0 {
		nsAnimCtx.Send(sel("beginGrouping"))
		if cur := nsAnimCtx.Send(sel("currentContext")); cur != 0 {
			cur.Send(sel("setDuration:"), float64(0))
			if objcRespondsTo(cur, sel("setAllowsImplicitAnimation:")) {
				cur.Send(sel("setAllowsImplicitAnimation:"), false)
			}
		}
	}
	defer func() {
		if nsAnimCtx != 0 {
			nsAnimCtx.Send(sel("endGrouping"))
		}
		if caTx != 0 {
			caTx.Send(sel("commit"))
			caTx.Send(sel("flush"))
		}
	}()
	fn()
}

func withDrawingAppearance(appearance objc.ID, fn func()) {
	if appearance == 0 {
		fn()
		return
	}
	sel := objc.RegisterName
	cls := objc.ID(objc.GetClass("NSAppearance"))
	if cls == 0 || !objcRespondsTo(cls, sel("setCurrentDrawingAppearance:")) {
		fn()
		return
	}
	var prev objc.ID
	if objcRespondsTo(cls, sel("currentDrawingAppearance")) {
		prev = cls.Send(sel("currentDrawingAppearance"))
		if prev != 0 {
			prev.Send(sel("retain"))
		}
	}
	cls.Send(sel("setCurrentDrawingAppearance:"), appearance)
	defer func() {
		cls.Send(sel("setCurrentDrawingAppearance:"), prev)
		if prev != 0 {
			prev.Send(sel("release"))
		}
	}()
	fn()
}

type hostingSession struct {
	host              *Host
	app               objc.ID
	prevAppAppearance objc.ID
	appearance        objc.ID
	releaseAppActive  func()
	window            objc.ID
	view              objc.ID
	nsColorSpace      objc.ID
	initWidth         float64
	initHeight        float64
	width             float64
	height            float64
	autoWindowCapture bool
	opts              normalizedRenderOptions
}

func openHostingSession(lib *swiftuibind.Library, root Viewable, opts normalizedRenderOptions, primeAX bool) (*hostingSession, error) {
	sel := objc.RegisterName
	app := sharedApplication()
	if app == 0 {
		return nil, fmt.Errorf("get shared AppKit application")
	}
	// Avoid showing a Dock icon or stealing focus when no App loop is active.
	if runningApp.Load() == nil {
		const prohibited = 2 // NSApplicationActivationPolicyProhibited
		if appkitbind.ActivationPolicy(app) != prohibited {
			appkitbind.SetActivationPolicy(app, prohibited)
		}
	}

	var releaseAppActive func()
	if !opts.inactiveWindow {
		releaseAppActive = pushOffscreenAppActive()
	}
	cleanupAppActive := true
	defer func() {
		if cleanupAppActive && releaseAppActive != nil {
			releaseAppActive()
		}
	}()

	appearance := hostingNSAppearance(opts.dark, opts.accessibilityMode)
	var prevAppAppearance objc.ID
	if appearance != 0 && objcRespondsTo(app, sel("setAppearance:")) {
		if objcRespondsTo(app, sel("appearance")) {
			prevAppAppearance = app.Send(sel("appearance"))
			if prevAppAppearance != 0 {
				prevAppAppearance.Send(sel("retain"))
			}
		}
		app.Send(sel("setAppearance:"), appearance)
	}
	restoreAppAppearance := true
	defer func() {
		if restoreAppAppearance && appearance != 0 && objcRespondsTo(app, sel("setAppearance:")) {
			app.Send(sel("setAppearance:"), prevAppAppearance)
			if prevAppAppearance != 0 {
				prevAppAppearance.Send(sel("release"))
			}
		}
	}()

	host, err := newHost(lib, func() Viewable { return root }, hostDefer)
	if err != nil {
		return nil, err
	}
	cleanupHost := true
	defer func() {
		if cleanupHost {
			_ = host.Close()
		}
	}()

	controller, err := host.controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return *(*objc.ID)(ptr), nil
	})
	if err != nil {
		return nil, err
	}
	sizingOpts := lib.NSHostingSizingOptions().NewRawValue(0)
	if sizingOpts == nil {
		if libErr := lib.Err(); libErr != nil {
			return nil, libErr
		}
		return nil, fmt.Errorf("create hosting sizing options")
	}
	defer sizingOpts.Close()
	if err := host.controller().SetSizingOptions(sizingOpts); err != nil {
		return nil, err
	}

	w, h := opts.width, opts.height
	const (
		borderless = uint64(0)             // NSWindowStyleMaskBorderless
		titledMask = uint64(1 | 2 | 4 | 8) // Titled | Closable | Miniaturizable | Resizable
		buffered   = uint64(2)             // NSBackingStoreBuffered
	)
	styleMask := borderless
	if opts.includeWindowChrome {
		styleMask = titledMask
	}
	rect := appkitbind.CGRect{
		Origin: appkitbind.CGPoint{X: -10000, Y: -10000},
		Size:   appkitbind.CGSize{Width: w, Height: h},
	}
	winCls := objc.GetClass("NSWindow")
	if !opts.inactiveWindow {
		if cls, clsErr := offscreenWindowClass(); clsErr == nil && cls != 0 {
			winCls = cls
		}
	}
	window := appkitbind.InitWindow(objc.ID(winCls).Send(sel("alloc")), rect, styleMask, buffered, false)
	if window == 0 {
		return nil, fmt.Errorf("create offscreen AppKit window")
	}
	window.Send(sel("setReleasedWhenClosed:"), false)
	cleanupWindow := true
	defer func() {
		if cleanupWindow {
			closeHostingWindow(window)
		}
	}()

	if appearance != 0 {
		window.Send(sel("setAppearance:"), appearance)
	}
	nsColorSpace := hostingNSColorSpace(opts.colorSpace)
	if nsColorSpace != 0 {
		window.Send(sel("setColorSpace:"), nsColorSpace)
	}
	if opts.transparentBackground {
		clearColor := objc.ID(objc.GetClass("NSColor")).Send(sel("clearColor"))
		window.Send(sel("setOpaque:"), false)
		window.Send(sel("setBackgroundColor:"), clearColor)
		if !opts.includeWindowChrome {
			window.Send(sel("setHasShadow:"), false)
		}
	}

	window.Send(sel("setContentViewController:"), controller)
	appkitbind.SetWindowContentSize(window, appkitbind.CGSize{Width: w, Height: h})

	view, err := host.NSView()
	if err != nil {
		return nil, err
	}
	if appearance != 0 {
		view.Send(sel("setAppearance:"), appearance)
		if cv := window.Send(sel("contentView")); cv != 0 && cv != view {
			cv.Send(sel("setAppearance:"), appearance)
		}
	}
	if opts.transparentBackground {
		clearHostingViewBackground(window, view)
	}
	if opts.captureMode == "layer" {
		view.Send(sel("setWantsLayer:"), true)
	}
	if opts.captureMode == "window" {
		// Place the window on a screen matching the requested backing scale at
		// below-desktop level so WindowServer allocates a full-resolution
		// backing store and AppKit can present attached sheets/popovers without
		// ever appearing on the user's desktop.
		positionWindowForCapture(window, w, h, opts.scale, opts.includeWindowChrome)
		window.Send(sel("orderBack:"), objc.ID(0))
	} else if !opts.explicitCaptureMode {
		// Order the offscreen window back at (-10000, -10000) so SwiftUI's
		// sheet/popover presenters see a visible host window and populate
		// attachedSheet/childWindows, allowing default capture to auto-promote
		// to window mode only when an overlay is actually presented.
		window.Send(sel("orderBack:"), objc.ID(0))
	}

	if !opts.inactiveWindow {
		// Notify AppKit and SwiftUI's NSHostingView that this offscreen window
		// is key/main without ordering it on-screen or stealing desktop focus.
		window.Send(sel("becomeMainWindow"))
		window.Send(sel("becomeKeyWindow"))
	}

	initialLayout := func() {
		// Give NSHostingView a non-zero initial frame before laying out so
		// lazy containers (LazyVStack / LazyHStack) materialize children.
		view.Send(sel("setFrameSize:"), appkitbind.CGSize{Width: w, Height: h})
		view.Send(sel("layoutSubtreeIfNeeded"))
	}
	withDrawingAppearance(appearance, func() {
		if opts.disableAnimations {
			withDisabledAnimations(initialLayout)
		} else {
			initialLayout()
		}
	})
	if err := host.Err(); err != nil {
		return nil, err
	}
	if primeAX || opts.includeAccessibilityTree {
		// Enable in-process accessibility tree generation on NSApplication
		// (AXEnhancedUserInterface) and prime SwiftUI's lazy accessibility graph.
		if selSetAttr := sel("accessibilitySetValue:forAttribute:"); objcRespondsTo(app, selSetAttr) {
			yes := objc.ID(objc.GetClass("NSNumber")).Send(sel("numberWithBool:"), true)
			app.Send(selSetAttr, yes, windowString("AXEnhancedUserInterface"))
		}
		if selChildren := sel("accessibilityChildren"); objcRespondsTo(view, selChildren) {
			_ = view.Send(selChildren)
		}
		view.Send(sel("layoutSubtreeIfNeeded"))
	}

	sess := &hostingSession{
		host:              host,
		app:               app,
		prevAppAppearance: prevAppAppearance,
		appearance:        appearance,
		releaseAppActive:  releaseAppActive,
		window:            window,
		view:              view,
		nsColorSpace:      nsColorSpace,
		initWidth:         w,
		initHeight:        h,
		width:             w,
		height:            h,
		opts:              opts,
	}
	if opts.fit {
		sess.fitToContent()
	}
	if !sess.opts.explicitCaptureMode && sess.opts.captureMode == "hosting" && viewContainsSplitView(view) {
		// NavigationSplitView / NSSplitView relies on WindowServer compositing
		// for dark-mode material and sidebar appearance; automatically promote
		// default capture to window mode (with hosting fallback if unavailable).
		sess.opts.captureMode = "window"
		sess.autoWindowCapture = true
		positionWindowForCapture(window, sess.width, sess.height, sess.opts.scale, sess.opts.includeWindowChrome)
		window.Send(sel("orderBack:"), objc.ID(0))
	}
	cleanupAppActive = false
	restoreAppAppearance = false
	cleanupHost = false
	cleanupWindow = false
	return sess, nil
}

func clearViewLayerBackground(v objc.ID) {
	if v == 0 {
		return
	}
	sel := objc.RegisterName
	v.Send(sel("setWantsLayer:"), true)
	if layer := v.Send(sel("layer")); layer != 0 {
		if objcRespondsTo(layer, sel("setOpaque:")) {
			layer.Send(sel("setOpaque:"), false)
		}
		if objcRespondsTo(layer, sel("setBackgroundColor:")) {
			layer.Send(sel("setBackgroundColor:"), uintptr(0))
		}
	}
}

func clearHostingViewBackground(window, view objc.ID) {
	sel := objc.RegisterName
	clearViewLayerBackground(view)
	if cv := window.Send(sel("contentView")); cv != 0 && cv != view {
		clearViewLayerBackground(cv)
	}
}

func closeHostingWindow(window objc.ID) {
	sel := objc.RegisterName
	window.Send(sel("orderOut:"), objc.ID(0))
	window.Send(sel("setContentViewController:"), objc.ID(0))
	window.Send(sel("setContentView:"), objc.ID(0))
	window.Send(sel("close"))
	window.Send(sel("release"))
}

func (s *hostingSession) close() error {
	sel := objc.RegisterName
	if s.window != 0 {
		closeHostingWindow(s.window)
		s.window = 0
	}
	if s.releaseAppActive != nil {
		s.releaseAppActive()
		s.releaseAppActive = nil
	}
	if s.app != 0 && s.appearance != 0 && objcRespondsTo(s.app, sel("setAppearance:")) {
		s.app.Send(sel("setAppearance:"), s.prevAppAppearance)
		if s.prevAppAppearance != 0 {
			s.prevAppAppearance.Send(sel("release"))
			s.prevAppAppearance = 0
		}
		s.appearance = 0
	}
	if s.host != nil {
		err := s.host.Close()
		s.host = nil
		return err
	}
	return nil
}

func (s *hostingSession) fitToContent() {
	doFit := func() {
		s.width, s.height = measureAndResizeHostingView(s.host, s.window, s.view, s.width, s.height, s.initWidth, s.initHeight)
	}
	withDrawingAppearance(s.appearance, func() {
		if s.opts.disableAnimations {
			withDisabledAnimations(doFit)
		} else {
			doFit()
		}
	})
}

func (s *hostingSession) prepareForCapture() {
	doPrepare := func() {
		if s.host != nil && s.host.Dirty() {
			_ = s.host.Render()
		}
		sel := objc.RegisterName
		if s.opts.transparentBackground {
			clearHostingViewBackground(s.window, s.view)
		}
		s.view.Send(sel("layoutSubtreeIfNeeded"))
		s.window.Send(sel("displayIfNeeded"))
		s.view.Send(sel("displayIfNeeded"))
		if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
			caTx.Send(sel("flush"))
		}
	}
	withDrawingAppearance(s.appearance, func() {
		if s.opts.disableAnimations {
			withDisabledAnimations(doPrepare)
		} else {
			doPrepare()
		}
	})
}

func (s *hostingSession) captureTarget() (objc.ID, float64, float64) {
	sel := objc.RegisterName
	if s.opts.includeWindowChrome {
		if cv := s.window.Send(sel("contentView")); cv != 0 {
			if super := cv.Send(sel("superview")); super != 0 {
				b := objc.Send[appkitbind.CGRect](super, sel("bounds"))
				if isFiniteRect(b) && b.Size.Width > 0 && b.Size.Height > 0 {
					return super, b.Size.Width, b.Size.Height
				}
				return super, s.width, s.height
			}
		}
	}
	return s.view, s.width, s.height
}

func (s *hostingSession) settleView() bool {
	if s.opts.settle <= 0 {
		return false
	}
	const pollInterval = 30 * time.Millisecond
	deadline := time.Now().Add(s.opts.settle)
	s.prepareForCapture()
	prevHash, ok := s.captureFingerprint()
	if !ok {
		return false
	}
	for {
		rem := time.Until(deadline)
		if rem <= 0 {
			return false
		}
		step := min(pollInterval, rem)
		pumpRunLoop(step)
		s.prepareForCapture()
		curHash, ok := s.captureFingerprint()
		if !ok {
			return false
		}
		if curHash == prevHash {
			return true
		}
		prevHash = curHash
	}
}

func (s *hostingSession) captureFingerprint() (uint64, bool) {
	sel := objc.RegisterName
	targetView, w, h := s.captureTarget()
	rep, err := s.captureBitmapRep(targetView, w, h)
	if err != nil || rep == 0 {
		return 0, false
	}
	defer rep.Send(sel("release"))

	ptr := objc.Send[unsafe.Pointer](rep, sel("bitmapData"))
	if ptr == nil {
		return 0, false
	}
	bpr := objc.Send[int](rep, sel("bytesPerRow"))
	ph := objc.Send[int](rep, sel("pixelsHigh"))
	if bpr <= 0 || ph <= 0 {
		return 0, false
	}
	hasher := fnv.New64a()
	_, _ = hasher.Write(unsafe.Slice((*byte)(ptr), bpr*ph))
	return hasher.Sum64(), true
}

func (s *hostingSession) capturePNG(path string) (RenderResult, error) {
	targetView, w, h := s.captureTarget()
	var res RenderResult
	var err error
	withDrawingAppearance(s.appearance, func() {
		res, err = s.captureViewPNG(targetView, path, w, h)
	})
	return res, err
}

func (s *hostingSession) populateMetadata(res *RenderResult, beforeAG agSample) {
	if s.opts.includeAccessibilityTree {
		res.AccessibilityTree, res.AccessibilityNodes = captureAccessibility(s.view)
	}
	if s.opts.includeViewHierarchy {
		res.ViewHierarchy = captureViewHierarchy(s.view)
	}
	if s.opts.profileGraph {
		afterAG := sampleAGGraph(s.view)
		res.GraphProfile = buildGraphProfile(beforeAG, afterAG)
	}
}

func renderHostingFrames(root Viewable, opts normalizedRenderOptions, offsets []time.Duration, outPaths []string) ([]RenderResult, error) {
	var results []RenderResult
	err := withHostingPool(func(lib *swiftuibind.Library) (err error) {
		sess, err := openHostingSession(lib, root, opts, false)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, sess.close()) }()

		t0 := time.Now()
		results = make([]RenderResult, len(offsets))
		for i, offset := range offsets {
			var beforeAG agSample
			if opts.profileGraph {
				beforeAG = sampleAGGraph(sess.view)
			}
			targetTime := t0.Add(offset)
			if i == 0 && offset == 0 {
				pumpRunLoop(defaultHostingWait)
			} else if remaining := time.Until(targetTime); remaining > 0 {
				pumpRunLoop(remaining)
			} else {
				pumpRunLoop(5 * time.Millisecond)
			}
			if opts.fit && i == 0 {
				sess.fitToContent()
			}
			settled := false
			if opts.settle > 0 {
				settled = sess.settleView()
			}
			sess.prepareForCapture()

			actualOffset := time.Since(t0)
			res, err := sess.capturePNG(outPaths[i])
			if err != nil {
				return err
			}
			res.RequestedOffset = offset
			res.ActualOffset = actualOffset
			res.Settled = settled
			sess.populateMetadata(&res, beforeAG)
			results[i] = res
		}
		return nil
	})
	return results, err
}

func renderHostingActions(root Viewable, opts normalizedRenderOptions, actions []PreviewAction) ([]RenderResult, error) {
	primeAX := opts.includeAccessibilityTree
	for _, act := range actions {
		if act.Kind == "click" && act.Label != "" {
			primeAX = true
			break
		}
	}
	var results []RenderResult
	err := withHostingPool(func(lib *swiftuibind.Library) (err error) {
		sess, err := openHostingSession(lib, root, opts, primeAX)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, sess.close()) }()

		t0 := time.Now()
		var beforeAG agSample
		if opts.profileGraph {
			beforeAG = sampleAGGraph(sess.view)
		}
		pumpRunLoop(opts.wait)
		if opts.fit {
			sess.fitToContent()
		}

		for i, act := range actions {
			switch act.Kind {
			case "wait":
				d := act.Duration
				if d == 0 {
					d = defaultHostingWait
				}
				pumpRunLoop(d)
				if sess.host != nil && sess.host.Dirty() {
					_ = sess.host.Render()
				}
			case "click":
				if err := sess.performClick(act); err != nil {
					return fmt.Errorf("action %d (click): %w", i, err)
				}
			case "drag":
				sess.performDrag(act)
			case "snapshot":
				settled := false
				if opts.settle > 0 {
					settled = sess.settleView()
				}
				sess.prepareForCapture()
				actualOffset := time.Since(t0)
				res, err := sess.capturePNG(act.OutPath)
				if err != nil {
					return fmt.Errorf("action %d (snapshot): %w", i, err)
				}
				res.ActualOffset = actualOffset
				res.Settled = settled
				sess.populateMetadata(&res, beforeAG)
				results = append(results, res)
				if opts.profileGraph {
					beforeAG = sampleAGGraph(sess.view)
				}
			}
		}
		return nil
	})
	return results, err
}

func (s *hostingSession) performClick(act PreviewAction) error {
	sel := objc.RegisterName
	if act.Label != "" {
		s.view.Send(sel("layoutSubtreeIfNeeded"))
		el := findAccessibilityElement(s.view, act.Label)
		if el == 0 {
			return fmt.Errorf("accessibility element %q not found", act.Label)
		}
		pressed := false
		selPress := sel("accessibilityPerformPress")
		if objcRespondsTo(el, selPress) {
			pressed = objc.Send[bool](el, selPress)
		}
		if !pressed {
			// Fall back to a synthetic mouse click at the element's center.
			loc, ok := s.elementCenterInWindow(el)
			if !ok {
				return fmt.Errorf("accessibility element %q does not support press and has no valid frame", act.Label)
			}
			sendMouseClick(s.window, loc)
		}
	} else {
		loc := appkitbind.CGPoint{X: act.X, Y: s.height - act.Y}
		sendMouseClick(s.window, loc)
	}
	pumpRunLoop(10 * time.Millisecond)
	if s.host != nil && s.host.Dirty() {
		_ = s.host.Render()
		pumpRunLoop(10 * time.Millisecond)
	}
	s.view.Send(sel("layoutSubtreeIfNeeded"))
	return nil
}

func (s *hostingSession) elementCenterInWindow(el objc.ID) (appkitbind.CGPoint, bool) {
	selFrame := objc.RegisterName("accessibilityFrame")
	if !objcRespondsTo(s.view, selFrame) || !objcRespondsTo(el, selFrame) {
		return appkitbind.CGPoint{}, false
	}
	rootFrame := objc.Send[appkitbind.CGRect](s.view, selFrame)
	elFrame := objc.Send[appkitbind.CGRect](el, selFrame)
	if !isFiniteRect(rootFrame) || !isFiniteRect(elFrame) || elFrame.Size.Width <= 0 || elFrame.Size.Height <= 0 {
		return appkitbind.CGPoint{}, false
	}
	return appkitbind.CGPoint{
		X: (elFrame.Origin.X - rootFrame.Origin.X) + elFrame.Size.Width/2,
		Y: (elFrame.Origin.Y - rootFrame.Origin.Y) + elFrame.Size.Height/2,
	}, true
}

func (s *hostingSession) performDrag(act PreviewAction) {
	const (
		mouseDown    = uint(1) // NSEventTypeLeftMouseDown
		mouseUp      = uint(2) // NSEventTypeLeftMouseUp
		mouseDragged = uint(6) // NSEventTypeLeftMouseDragged
		dragSteps    = 10
	)
	dur := act.Duration
	if dur == 0 {
		dur = 100 * time.Millisecond
	}
	start := appkitbind.CGPoint{X: act.X, Y: s.height - act.Y}
	end := appkitbind.CGPoint{X: act.ToX, Y: s.height - act.ToY}

	winNum := objc.Send[int](s.window, objc.RegisterName("windowNumber"))
	selSend := objc.RegisterName("sendEvent:")
	now := systemUptime()
	if down := makeMouseEvent(mouseDown, start, now, winNum, 1, 1); down != 0 {
		s.window.Send(selSend, down)
	}
	stepDur := dur / time.Duration(dragSteps)
	for step := 1; step <= dragSteps; step++ {
		t := float64(step) / float64(dragSteps)
		pt := appkitbind.CGPoint{
			X: start.X + (end.X-start.X)*t,
			Y: start.Y + (end.Y-start.Y)*t,
		}
		if stepDur > 0 {
			pumpRunLoop(stepDur)
		}
		if drag := makeMouseEvent(mouseDragged, pt, systemUptime(), winNum, 1, 1); drag != 0 {
			s.window.Send(selSend, drag)
		}
	}
	if up := makeMouseEvent(mouseUp, end, systemUptime(), winNum, 1, 0); up != 0 {
		s.window.Send(selSend, up)
	}
	pumpRunLoop(10 * time.Millisecond)
	if s.host != nil && s.host.Dirty() {
		_ = s.host.Render()
		pumpRunLoop(10 * time.Millisecond)
	}
	s.view.Send(objc.RegisterName("layoutSubtreeIfNeeded"))
}

func systemUptime() float64 {
	procInfo := objc.ID(objc.GetClass("NSProcessInfo")).Send(objc.RegisterName("processInfo"))
	return objc.Send[float64](procInfo, objc.RegisterName("systemUptime"))
}

func makeMouseEvent(kind uint, loc appkitbind.CGPoint, timestamp float64, windowNumber, clickCount int, pressure float32) objc.ID {
	return objc.ID(objc.GetClass("NSEvent")).Send(
		objc.RegisterName("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
		kind,
		loc,
		uint(0),
		timestamp,
		windowNumber,
		objc.ID(0),
		0,
		clickCount,
		pressure,
	)
}

func sendMouseClick(window objc.ID, loc appkitbind.CGPoint) {
	const (
		mouseDown = uint(1) // NSEventTypeLeftMouseDown
		mouseUp   = uint(2) // NSEventTypeLeftMouseUp
	)
	winNum := objc.Send[int](window, objc.RegisterName("windowNumber"))
	now := systemUptime()
	selSend := objc.RegisterName("sendEvent:")
	if down := makeMouseEvent(mouseDown, loc, now, winNum, 1, 1); down != 0 {
		window.Send(selSend, down)
	}
	if up := makeMouseEvent(mouseUp, loc, now+0.01, winNum, 1, 0); up != 0 {
		window.Send(selSend, up)
	}
}

func findAccessibilityElement(root objc.ID, target string) objc.ID {
	if root == 0 || target == "" {
		return 0
	}
	visited := make(map[objc.ID]bool)
	selChildren := objc.RegisterName("accessibilityChildren")
	selNavChildren := objc.RegisterName("accessibilityChildrenInNavigationOrder")
	selPress := objc.RegisterName("accessibilityPerformPress")

	var bestFallback objc.ID
	var walk func(el objc.ID, depth int) objc.ID
	walk = func(el objc.ID, depth int) objc.ID {
		if el == 0 || visited[el] || depth > maxHostingTreeDepth {
			return 0
		}
		visited[el] = true

		label := objcStringProp(el, "accessibilityLabel")
		title := objcStringProp(el, "accessibilityTitle")
		value := objcStringProp(el, "accessibilityValue")
		if label == target || title == target || value == target {
			if objcRespondsTo(el, selPress) {
				return el
			}
			if bestFallback == 0 {
				bestFallback = el
			}
		}

		var children objc.ID
		if objcRespondsTo(el, selChildren) {
			children = el.Send(selChildren)
		}
		n := objcArrayLen(children)
		if n == 0 && objcRespondsTo(el, selNavChildren) {
			children = el.Send(selNavChildren)
			n = objcArrayLen(children)
		}
		for i := range n {
			if found := walk(objcArrayAt(children, i), depth+1); found != 0 {
				return found
			}
		}
		return 0
	}
	if found := walk(root, 0); found != 0 {
		return found
	}
	return bestFallback
}

func measureAndResizeHostingView(host *Host, window, view objc.ID, curW, curH, fallbackW, fallbackH float64) (float64, float64) {
	sel := objc.RegisterName
	if fallbackW <= 0 {
		fallbackW = defaultHostingWidth
	}
	if fallbackH <= 0 {
		fallbackH = defaultHostingHeight
	}
	// Ensure the hosting view has a non-zero layout proposal before measuring
	// so lazy containers (LazyVStack / LazyHStack / ScrollView) can materialize.
	bounds := objc.Send[appkitbind.CGRect](view, sel("bounds"))
	if !isFiniteRect(bounds) || bounds.Size.Width <= 1 || bounds.Size.Height <= 1 {
		propSize := appkitbind.CGSize{Width: max(curW, fallbackW), Height: max(curH, fallbackH)}
		appkitbind.SetWindowContentSize(window, propSize)
		view.Send(sel("setFrameSize:"), propSize)
		view.Send(sel("layoutSubtreeIfNeeded"))
	}

	sz, err := host.FittingSize()
	wBad := err != nil || !isFiniteFloat(sz.Width) || sz.Width <= 1
	hBad := err != nil || !isFiniteFloat(sz.Height) || sz.Height <= 1
	if wBad || hBad {
		if fit, fitErr := host.SizeThatFits(Size{Width: fallbackW, Height: fallbackH}); fitErr == nil {
			if wBad && isFiniteFloat(fit.Width) && fit.Width > 1 {
				sz.Width = fit.Width
				wBad = false
			}
			if hBad && isFiniteFloat(fit.Height) && fit.Height > 1 {
				sz.Height = fit.Height
				hBad = false
			}
		}
	}
	newW, newH := fallbackW, fallbackH
	if !wBad {
		newW = max(minHostingFitSize, math.Ceil(sz.Width))
	}
	if !hBad {
		newH = max(minHostingFitSize, math.Ceil(sz.Height))
	}
	if math.Abs(newW-curW) > 0.5 || math.Abs(newH-curH) > 0.5 {
		size := appkitbind.CGSize{Width: newW, Height: newH}
		appkitbind.SetWindowContentSize(window, size)
		view.Send(sel("setFrameSize:"), size)
		view.Send(sel("layoutSubtreeIfNeeded"))
	}
	return newW, newH
}

func pumpRunLoop(d time.Duration) {
	if d <= 0 {
		return
	}
	sel := objc.RegisterName
	until := objc.ID(objc.GetClass("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), d.Seconds())
	objc.ID(objc.GetClass("NSRunLoop")).Send(sel("currentRunLoop")).Send(sel("runUntilDate:"), until)
}

func hostingNSColorSpace(colorSpace string) objc.ID {
	sel := objc.RegisterName
	cls := objc.ID(objc.GetClass("NSColorSpace"))
	if colorSpace == "srgb" {
		return cls.Send(sel("sRGBColorSpace"))
	}
	return cls.Send(sel("displayP3ColorSpace"))
}

func (s *hostingSession) captureBitmapRep(view objc.ID, width, height float64) (objc.ID, error) {
	if !s.opts.explicitCaptureMode && s.opts.captureMode == "hosting" && windowHasOverlay(s.window) {
		// Presented sheets and popovers live in attachedSheet / childWindows
		// and are invisible to cacheDisplayInRect; promote default capture to
		// window mode (with hosting fallback if WindowServer capture fails).
		s.opts.captureMode = "window"
		s.autoWindowCapture = true
	}
	switch s.opts.captureMode {
	case "layer":
		return s.captureLayerBitmapRep(view, width, height)
	case "window":
		rep, err := s.captureWindowBitmapRep(width, height)
		if err != nil && s.autoWindowCapture {
			fmt.Fprintf(os.Stderr, "swiftui: auto window capture failed (%v); falling back to hosting capture (may require an active WindowServer session or macOS Screen Recording permission)\n", err)
			return s.captureHostingBitmapRep(view, width, height)
		}
		return rep, err
	default:
		return s.captureHostingBitmapRep(view, width, height)
	}
}

func windowHasOverlay(w objc.ID) bool {
	if w == 0 {
		return false
	}
	sel := objc.RegisterName
	if w.Send(sel("attachedSheet")) != 0 {
		return true
	}
	if sheets := w.Send(sel("sheets")); sheets != 0 && objc.Send[int](sheets, sel("count")) > 0 {
		return true
	}
	if children := w.Send(sel("childWindows")); children != 0 && objc.Send[int](children, sel("count")) > 0 {
		return true
	}
	if vc := w.Send(sel("contentViewController")); vc != 0 {
		if presented := vc.Send(sel("presentedViewControllers")); presented != 0 && objc.Send[int](presented, sel("count")) > 0 {
			return true
		}
	}
	return false
}

func viewContainsSplitView(view objc.ID) bool {
	if view == 0 {
		return false
	}
	sel := objc.RegisterName
	splitCls := objc.GetClass("NSSplitView")
	if splitCls == 0 {
		return false
	}
	var walk func(v objc.ID, depth int) bool
	walk = func(v objc.ID, depth int) bool {
		if v == 0 || depth > 32 {
			return false
		}
		if objc.Send[bool](v, sel("isKindOfClass:"), splitCls) {
			return true
		}
		subs := v.Send(sel("subviews"))
		if subs == 0 {
			return false
		}
		n := objc.Send[int](subs, sel("count"))
		for i := 0; i < n; i++ {
			if walk(subs.Send(sel("objectAtIndex:"), i), depth+1) {
				return true
			}
		}
		return false
	}
	return walk(view, 0)
}

func (s *hostingSession) allocBitmapRep(width, height float64) (objc.ID, objc.ID, int, int, error) {
	sel := objc.RegisterName
	pixelW := max(1, int(math.Round(width*s.opts.scale)))
	pixelH := max(1, int(math.Round(height*s.opts.scale)))

	rep := objc.ID(objc.GetClass("NSBitmapImageRep")).Send(sel("alloc")).Send(
		sel("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bitmapFormat:bytesPerRow:bitsPerPixel:"),
		uintptr(0),
		pixelW,
		pixelH,
		8,
		4,
		true,
		false,
		windowString("NSDeviceRGBColorSpace"),
		uint(0),
		0,
		0,
	)
	if rep == 0 {
		return 0, 0, 0, 0, fmt.Errorf("allocate bitmap image rep")
	}
	target := rep
	if s.nsColorSpace != 0 {
		if retagged := rep.Send(sel("bitmapImageRepByRetaggingWithColorSpace:"), s.nsColorSpace); retagged != 0 {
			retagged.Send(sel("retain"))
			rep.Send(sel("release"))
			target = retagged
		}
	}
	target.Send(sel("setSize:"), appkitbind.CGSize{Width: width, Height: height})
	if s.opts.transparentBackground {
		if ptr := objc.Send[unsafe.Pointer](target, sel("bitmapData")); ptr != nil {
			bpr := objc.Send[int](target, sel("bytesPerRow"))
			ph := objc.Send[int](target, sel("pixelsHigh"))
			if bpr > 0 && ph > 0 {
				clear(unsafe.Slice((*byte)(ptr), bpr*ph))
			}
		}
	}
	return target, target, pixelW, pixelH, nil
}

func (s *hostingSession) captureHostingBitmapRep(view objc.ID, width, height float64) (objc.ID, error) {
	sel := objc.RegisterName
	_, target, _, _, err := s.allocBitmapRep(width, height)
	if err != nil {
		return 0, err
	}
	bounds := objc.Send[appkitbind.CGRect](view, sel("bounds"))
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		bounds = appkitbind.CGRect{Size: appkitbind.CGSize{Width: width, Height: height}}
	}
	view.Send(sel("cacheDisplayInRect:toBitmapImageRep:"), bounds, target)
	return target, nil
}

func (s *hostingSession) captureLayerBitmapRep(view objc.ID, width, height float64) (objc.ID, error) {
	sel := objc.RegisterName
	syms, err := loadCGCaptureSyms()
	if err != nil {
		return 0, err
	}
	view.Send(sel("setWantsLayer:"), true)
	view.Send(sel("layoutSubtreeIfNeeded"))
	view.Send(sel("displayIfNeeded"))
	if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
		caTx.Send(sel("flush"))
	}
	layer := view.Send(sel("layer"))
	if layer == 0 || !objcRespondsTo(layer, sel("renderInContext:")) {
		return s.captureHostingBitmapRep(view, width, height)
	}
	_, target, _, _, err := s.allocBitmapRep(width, height)
	if err != nil {
		return 0, err
	}
	nsCtx := objc.ID(objc.GetClass("NSGraphicsContext")).Send(sel("graphicsContextWithBitmapImageRep:"), target)
	if nsCtx == 0 {
		target.Send(sel("release"))
		return 0, fmt.Errorf("create bitmap graphics context")
	}
	cgCtx := objc.Send[uintptr](nsCtx, sel("CGContext"))
	if cgCtx == 0 {
		target.Send(sel("release"))
		return 0, fmt.Errorf("get CGContext from bitmap graphics context")
	}
	syms.saveGState(cgCtx)
	// NSGraphicsContext.graphicsContextWithBitmapImageRep: already installs
	// the pixel/point scale transform matching target.size -> pixelsWide/High,
	// so do not scaleCTM by s.opts.scale a second time.
	if objcRespondsTo(layer, sel("isGeometryFlipped")) && objc.Send[bool](layer, sel("isGeometryFlipped")) {
		syms.translateCTM(cgCtx, 0, height)
		syms.scaleCTM(cgCtx, 1, -1)
	}
	layer.Send(sel("renderInContext:"), cgCtx)
	syms.restoreGState(cgCtx)
	nsCtx.Send(sel("flushGraphics"))
	return target, nil
}

// positionWindowForCapture moves window onto an NSScreen whose
// backingScaleFactor meets scale (or the highest available scale) at
// below-desktop window level so it stays invisible behind the wallpaper while
// receiving a native Retina backing store.
func positionWindowForCapture(window objc.ID, width, height, scale float64, includeChrome bool) {
	sel := objc.RegisterName
	const belowDesktopLevel = int(-2147483624) // kCGDesktopWindowLevel - 1
	window.Send(sel("setLevel:"), belowDesktopLevel)
	if !includeChrome {
		window.Send(sel("setHasShadow:"), false)
	}
	screen := pickCaptureScreen(scale)
	if screen == 0 {
		return
	}
	sf := objc.Send[appkitbind.CGRect](screen, sel("frame"))
	// Place inside the chosen screen's bounds so WindowServer binds the window
	// to this screen's backingScaleFactor.
	ox := sf.Origin.X
	oy := sf.Origin.Y
	if sf.Size.Width > width {
		ox += math.Floor((sf.Size.Width - width) / 2)
	}
	if sf.Size.Height > height {
		oy += math.Floor((sf.Size.Height - height) / 2)
	}
	window.Send(sel("setFrameOrigin:"), appkitbind.CGPoint{X: ox, Y: oy})
}

func pickCaptureScreen(wantScale float64) objc.ID {
	sel := objc.RegisterName
	screens := objc.ID(objc.GetClass("NSScreen")).Send(sel("screens"))
	if screens == 0 {
		return objc.ID(objc.GetClass("NSScreen")).Send(sel("mainScreen"))
	}
	n := objc.Send[int](screens, sel("count"))
	var best objc.ID
	bestScale := 0.0
	for i := 0; i < n; i++ {
		sc := screens.Send(sel("objectAtIndex:"), i)
		if sc == 0 {
			continue
		}
		bsf := objc.Send[float64](sc, sel("backingScaleFactor"))
		if bsf >= wantScale && (best == 0 || bsf < bestScale || bestScale < wantScale) {
			best = sc
			bestScale = bsf
		} else if best == 0 || (bestScale < wantScale && bsf > bestScale) {
			best = sc
			bestScale = bsf
		}
	}
	if best == 0 {
		return objc.ID(objc.GetClass("NSScreen")).Send(sel("mainScreen"))
	}
	return best
}

func primaryScreenHeight() float64 {
	sel := objc.RegisterName
	screens := objc.ID(objc.GetClass("NSScreen")).Send(sel("screens"))
	if screens != 0 && objc.Send[int](screens, sel("count")) > 0 {
		if sc := screens.Send(sel("objectAtIndex:"), 0); sc != 0 {
			sf := objc.Send[appkitbind.CGRect](sc, sel("frame"))
			if sf.Size.Height > 0 {
				return sf.Size.Height
			}
		}
	}
	if sc := objc.ID(objc.GetClass("NSScreen")).Send(sel("mainScreen")); sc != 0 {
		sf := objc.Send[appkitbind.CGRect](sc, sel("frame"))
		return sf.Size.Height
	}
	return 0
}

// collectWindowTreeIDs returns window IDs for window and any attached sheets or
// child windows (such as popovers) in front-to-back order for composited
// WindowServer capture.
func collectWindowTreeIDs(root objc.ID) []uintptr {
	sel := objc.RegisterName
	seen := make(map[int]bool)
	var ids []uintptr
	var visit func(w objc.ID)
	visit = func(w objc.ID) {
		if w == 0 {
			return
		}
		// Visit attached sheets and child windows first so they composite in
		// front of their parent window.
		if sheet := w.Send(sel("attachedSheet")); sheet != 0 {
			visit(sheet)
		}
		if children := w.Send(sel("childWindows")); children != 0 {
			n := objc.Send[int](children, sel("count"))
			for i := n - 1; i >= 0; i-- {
				visit(children.Send(sel("objectAtIndex:"), i))
			}
		}
		num := objc.Send[int](w, sel("windowNumber"))
		if num > 0 && !seen[num] {
			seen[num] = true
			ids = append(ids, uintptr(uint32(num)))
		}
	}
	visit(root)
	return ids
}

func (s *hostingSession) captureWindowBitmapRep(width, height float64) (objc.ID, error) {
	sel := objc.RegisterName
	syms, err := loadCGCaptureSyms()
	if err != nil {
		return 0, err
	}
	// Ensure the window is positioned on a screen matching the requested scale
	// and ordered behind the desktop wallpaper so WindowServer maintains a
	// full-resolution composited backing store without disturbing the desktop.
	wasVisible := objc.Send[bool](s.window, sel("isVisible"))
	positionWindowForCapture(s.window, width, height, s.opts.scale, s.opts.includeWindowChrome)
	if !wasVisible {
		s.window.Send(sel("orderBack:"), objc.ID(0))
		defer s.window.Send(sel("orderOut:"), objc.ID(0))
	}
	s.window.Send(sel("displayIfNeeded"))
	if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
		caTx.Send(sel("flush"))
	}
	if !wasVisible {
		pumpRunLoop(60 * time.Millisecond)
		s.window.Send(sel("displayIfNeeded"))
		if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
			caTx.Send(sel("flush"))
		}
	}
	pumpRunLoop(15 * time.Millisecond)

	winIDs := collectWindowTreeIDs(s.window)
	if len(winIDs) == 0 {
		return 0, fmt.Errorf("offscreen window has no valid windowNumber")
	}

	winFrame := objc.Send[appkitbind.CGRect](s.window, sel("frame"))
	capW, capH := winFrame.Size.Width, winFrame.Size.Height
	if capW <= 0 || capH <= 0 {
		capW, capH = width, height
	}
	cgX := winFrame.Origin.X
	cgY := primaryScreenHeight() - (winFrame.Origin.Y + capH)

	const (
		cgWindowListOptionIncludingWindow = uint32(1 << 3)
		cgWindowImageBestResolution       = uint32(1 << 3)
		cgWindowImageNominalResolution    = uint32(1 << 4)
	)
	imgOpt := cgWindowImageBestResolution
	if s.opts.scale <= 1.0 {
		imgOpt = cgWindowImageNominalResolution
	}

	var cgImg uintptr
	if len(winIDs) > 1 {
		cfArr := syms.cfArrayCreate(0, &winIDs[0], len(winIDs), 0)
		if cfArr != 0 {
			cgImg = syms.windowListImageFromArray(cgX, cgY, capW, capH, cfArr, imgOpt)
			syms.cfRelease(cfArr)
		}
	}
	if cgImg == 0 {
		cgImg = syms.windowListImage(
			cgX, cgY, capW, capH,
			cgWindowListOptionIncludingWindow,
			uint32(winIDs[len(winIDs)-1]),
			imgOpt,
		)
	}
	if cgImg == 0 {
		return 0, fmt.Errorf("CGWindowListCreateImage returned nil for window %d", winIDs[len(winIDs)-1])
	}
	defer syms.imageRelease(cgImg)

	gotW := int(syms.imageGetWidth(cgImg))
	gotH := int(syms.imageGetHeight(cgImg))
	wantW := max(1, int(math.Round(capW*s.opts.scale)))
	wantH := max(1, int(math.Round(capH*s.opts.scale)))

	// If WindowServer captured at the exact requested pixel resolution (e.g. 2x
	// on a Retina display or 1x with NominalResolution), wrap directly.
	// Otherwise resample into a bitmap rep of the exact target pixel size so
	// -scale is always honored even on 1x displays or non-native scales.
	if gotW == wantW && gotH == wantH {
		rep := objc.ID(objc.GetClass("NSBitmapImageRep")).Send(sel("alloc")).Send(sel("initWithCGImage:"), cgImg)
		if rep == 0 {
			return 0, fmt.Errorf("create NSBitmapImageRep from CGImage")
		}
		target := rep
		if s.nsColorSpace != 0 {
			if retagged := rep.Send(sel("bitmapImageRepByRetaggingWithColorSpace:"), s.nsColorSpace); retagged != 0 {
				retagged.Send(sel("retain"))
				rep.Send(sel("release"))
				target = retagged
			}
		}
		target.Send(sel("setSize:"), appkitbind.CGSize{Width: capW, Height: capH})
		return target, nil
	}

	_, target, _, _, err := s.allocBitmapRep(capW, capH)
	if err != nil {
		return 0, err
	}
	nsCtx := objc.ID(objc.GetClass("NSGraphicsContext")).Send(sel("graphicsContextWithBitmapImageRep:"), target)
	if nsCtx == 0 {
		target.Send(sel("release"))
		return 0, fmt.Errorf("create bitmap graphics context for window capture")
	}
	cgCtx := objc.Send[uintptr](nsCtx, sel("CGContext"))
	if cgCtx == 0 {
		target.Send(sel("release"))
		return 0, fmt.Errorf("get CGContext for window capture")
	}
	syms.drawImage(cgCtx, 0, 0, capW, capH, cgImg)
	nsCtx.Send(sel("flushGraphics"))
	return target, nil
}

func (s *hostingSession) captureViewPNG(view objc.ID, path string, width, height float64) (RenderResult, error) {
	sel := objc.RegisterName
	target, err := s.captureBitmapRep(view, width, height)
	if err != nil {
		return RenderResult{}, err
	}
	defer target.Send(sel("release"))

	pixelW := objc.Send[int](target, sel("pixelsWide"))
	pixelH := objc.Send[int](target, sel("pixelsHigh"))
	if pixelW <= 0 {
		pixelW = max(1, int(math.Round(width*s.opts.scale)))
	}
	if pixelH <= 0 {
		pixelH = max(1, int(math.Round(height*s.opts.scale)))
	}

	const pngFileType = uint(4) // NSBitmapImageFileTypePNG
	properties := objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionary"))
	data := target.Send(sel("representationUsingType:properties:"), pngFileType, properties)
	if data == 0 {
		return RenderResult{}, errEncodePNG
	}
	url := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), windowString(renderPath(path)))
	const atomicWrite = uint(1) // NSDataWritingAtomic
	var writeErr objc.ID
	if !objc.Send[bool](data, sel("writeToURL:options:error:"), url, atomicWrite, &writeErr) {
		if desc := writeErr.Send(sel("localizedDescription")); desc != 0 {
			return RenderResult{}, fmt.Errorf("write png: %s", objc.Send[string](desc, sel("UTF8String")))
		}
		return RenderResult{}, fmt.Errorf("write png")
	}
	res := RenderResult{
		Width:       width,
		Height:      height,
		PixelWidth:  pixelW,
		PixelHeight: pixelH,
		ColorSpace:  s.opts.colorSpace,
	}
	if s.host != nil {
		if sz, err := s.host.FittingSize(); err == nil {
			if isFiniteFloat(sz.Width) && sz.Width > 0 {
				res.FittingWidth = sz.Width
			}
			if isFiniteFloat(sz.Height) && sz.Height > 0 {
				res.FittingHeight = sz.Height
			}
		}
	}
	return res, nil
}

const (
	maxHostingTreeDepth = 24
	maxHostingTreeNodes = 256
)

func hostingNSAppearance(dark, accessibilityMode bool) objc.ID {
	sel := objc.RegisterName
	cls := objc.ID(objc.GetClass("NSAppearance"))
	if cls == 0 {
		return 0
	}
	if accessibilityMode {
		hcName := "NSAppearanceNameAccessibilityHighContrastAqua"
		if dark {
			hcName = "NSAppearanceNameAccessibilityHighContrastDarkAqua"
		}
		if app := cls.Send(sel("appearanceNamed:"), windowString(hcName)); app != 0 {
			return app
		}
	}
	name := "NSAppearanceNameAqua"
	if dark {
		name = "NSAppearanceNameDarkAqua"
	}
	return cls.Send(sel("appearanceNamed:"), windowString(name))
}

func objcRespondsTo(obj objc.ID, target objc.SEL) bool {
	if obj == 0 {
		return false
	}
	return objc.Send[bool](obj, objc.RegisterName("respondsToSelector:"), target)
}

func objcObjectString(obj objc.ID) string {
	if obj == 0 {
		return ""
	}
	selUTF8 := objc.RegisterName("UTF8String")
	if objcRespondsTo(obj, selUTF8) {
		return objc.Send[string](obj, selUTF8)
	}
	selStringVal := objc.RegisterName("stringValue")
	if objcRespondsTo(obj, selStringVal) {
		if s := obj.Send(selStringVal); s != 0 && objcRespondsTo(s, selUTF8) {
			return objc.Send[string](s, selUTF8)
		}
	}
	return ""
}

func objcStringProp(obj objc.ID, selName string) string {
	target := objc.RegisterName(selName)
	if !objcRespondsTo(obj, target) {
		return ""
	}
	return objcObjectString(obj.Send(target))
}

func objcArrayLen(arr objc.ID) int {
	if arr == 0 {
		return 0
	}
	selCount := objc.RegisterName("count")
	if !objcRespondsTo(arr, selCount) {
		return 0
	}
	return objc.Send[int](arr, selCount)
}

func objcArrayAt(arr objc.ID, idx int) objc.ID {
	if arr == 0 {
		return 0
	}
	selObjAt := objc.RegisterName("objectAtIndex:")
	if !objcRespondsTo(arr, selObjAt) {
		return 0
	}
	return arr.Send(selObjAt, idx)
}

func isFiniteRect(r appkitbind.CGRect) bool {
	return !math.IsNaN(r.Origin.X) && !math.IsInf(r.Origin.X, 0) &&
		!math.IsNaN(r.Origin.Y) && !math.IsInf(r.Origin.Y, 0) &&
		!math.IsNaN(r.Size.Width) && !math.IsInf(r.Size.Width, 0) &&
		!math.IsNaN(r.Size.Height) && !math.IsInf(r.Size.Height, 0)
}

func formatCoord(v float64) string {
	r := math.Round(v*10) / 10
	if r == 0 {
		r = 0 // avoid "-0"
	}
	return fmt.Sprintf("%g", r)
}

func formatRect(r appkitbind.CGRect) string {
	return fmt.Sprintf("(%s,%s %s×%s)",
		formatCoord(r.Origin.X),
		formatCoord(r.Origin.Y),
		formatCoord(r.Size.Width),
		formatCoord(r.Size.Height),
	)
}

func captureAccessibility(root objc.ID) (string, []AccessibilityNode) {
	if root == 0 {
		return "", nil
	}
	var b strings.Builder
	var axNodes []AccessibilityNode
	visited := make(map[objc.ID]bool)
	nodes := 0
	truncated := false

	selFrame := objc.RegisterName("accessibilityFrame")
	selChildren := objc.RegisterName("accessibilityChildren")
	selNavChildren := objc.RegisterName("accessibilityChildrenInNavigationOrder")

	var originX, originY, rootH float64
	if objcRespondsTo(root, selFrame) {
		if rf := objc.Send[appkitbind.CGRect](root, selFrame); isFiniteRect(rf) {
			originX, originY, rootH = rf.Origin.X, rf.Origin.Y, rf.Size.Height
		}
	}

	var walk func(el objc.ID, depth int)
	walk = func(el objc.ID, depth int) {
		if el == 0 || truncated || visited[el] {
			return
		}
		if nodes >= maxHostingTreeNodes {
			truncated = true
			return
		}
		visited[el] = true
		nodes++

		indent := strings.Repeat("  ", depth)
		role := objcStringProp(el, "accessibilityRole")
		if role == "" {
			role = objcStringProp(el, "className")
		}
		if role == "" {
			role = "AXElement"
		}
		subrole := objcStringProp(el, "accessibilitySubrole")
		title := objcStringProp(el, "accessibilityTitle")
		label := objcStringProp(el, "accessibilityLabel")
		value := objcStringProp(el, "accessibilityValue")

		b.WriteString(indent)
		b.WriteString(role)
		if subrole != "" {
			b.WriteByte('/')
			b.WriteString(subrole)
		}
		if label != "" {
			fmt.Fprintf(&b, " label=%q", label)
		}
		if title != "" && title != label {
			fmt.Fprintf(&b, " title=%q", title)
		}
		if value != "" {
			fmt.Fprintf(&b, " value=%q", value)
		}

		node := AccessibilityNode{
			Role:  role,
			Label: label,
			Title: title,
			Value: value,
			Depth: depth,
		}
		if objcRespondsTo(el, selFrame) {
			if frame := objc.Send[appkitbind.CGRect](el, selFrame); isFiniteRect(frame) {
				relX := frame.Origin.X - originX
				relY := frame.Origin.Y - originY
				node.X = relX
				if rootH > 0 {
					node.Y = rootH - relY - frame.Size.Height
				} else {
					node.Y = relY
				}
				if math.Abs(node.X) < 1e-9 {
					node.X = 0
				}
				if math.Abs(node.Y) < 1e-9 {
					node.Y = 0
				}
				node.Width = frame.Size.Width
				node.Height = frame.Size.Height

				frame.Origin.X = relX
				frame.Origin.Y = relY
				b.WriteByte(' ')
				b.WriteString(formatRect(frame))
			}
		}
		b.WriteByte('\n')
		axNodes = append(axNodes, node)

		var children objc.ID
		if objcRespondsTo(el, selChildren) {
			children = el.Send(selChildren)
		}
		n := objcArrayLen(children)
		if n == 0 && objcRespondsTo(el, selNavChildren) {
			children = el.Send(selNavChildren)
			n = objcArrayLen(children)
		}
		if n == 0 {
			return
		}
		if depth >= maxHostingTreeDepth {
			b.WriteString(indent)
			b.WriteString("  ... (truncated)\n")
			return
		}
		for i := range n {
			if truncated {
				return
			}
			walk(objcArrayAt(children, i), depth+1)
		}
	}

	walk(root, 0)
	if truncated {
		b.WriteString("... (truncated)\n")
	}
	return strings.TrimRight(b.String(), "\n"), axNodes
}

func captureViewHierarchy(root objc.ID) string {
	if root == 0 {
		return ""
	}
	var b strings.Builder
	visited := make(map[objc.ID]bool)
	nodes := 0
	truncated := false

	selFrame := objc.RegisterName("frame")
	selHidden := objc.RegisterName("isHidden")
	selAlpha := objc.RegisterName("alphaValue")
	selLayer := objc.RegisterName("layer")
	selSublayers := objc.RegisterName("sublayers")
	selSubviews := objc.RegisterName("subviews")

	var walk func(v objc.ID, depth int)
	walk = func(v objc.ID, depth int) {
		if v == 0 || truncated || visited[v] {
			return
		}
		if nodes >= maxHostingTreeNodes {
			truncated = true
			return
		}
		visited[v] = true
		nodes++

		indent := strings.Repeat("  ", depth)
		cls := objcStringProp(v, "className")
		if cls == "" {
			cls = "NSView"
		}
		b.WriteString(indent)
		b.WriteString(cls)

		if objcRespondsTo(v, selFrame) {
			if frame := objc.Send[appkitbind.CGRect](v, selFrame); isFiniteRect(frame) {
				b.WriteByte(' ')
				b.WriteString(formatRect(frame))
			}
		}
		if objcRespondsTo(v, selHidden) && objc.Send[bool](v, selHidden) {
			b.WriteString(" hidden")
		}
		if objcRespondsTo(v, selAlpha) {
			if alpha := objc.Send[float64](v, selAlpha); !math.IsNaN(alpha) && !math.IsInf(alpha, 0) && math.Abs(alpha-1.0) > 0.001 {
				fmt.Fprintf(&b, " alpha=%.2f", alpha)
			}
		}
		if objcRespondsTo(v, selLayer) {
			if layer := v.Send(selLayer); layer != 0 && objcRespondsTo(layer, selSublayers) {
				if nSub := objcArrayLen(layer.Send(selSublayers)); nSub > 0 {
					fmt.Fprintf(&b, " sublayers=%d", nSub)
				}
			}
		}
		b.WriteByte('\n')

		if !objcRespondsTo(v, selSubviews) {
			return
		}
		subs := v.Send(selSubviews)
		n := objcArrayLen(subs)
		if n == 0 {
			return
		}
		if depth >= maxHostingTreeDepth {
			b.WriteString(indent)
			b.WriteString("  ... (truncated)\n")
			return
		}
		for i := range n {
			if truncated {
				return
			}
			walk(objcArrayAt(subs, i), depth+1)
		}
	}

	walk(root, 0)
	if truncated {
		b.WriteString("... (truncated)\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
