//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"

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
	Width, Height           float64
	PixelWidth, PixelHeight int
	ColorSpace              string
	AccessibilityTree       string
	AccessibilityNodes      []AccessibilityNode
	ViewHierarchy           string
	GraphProfile            *GraphProfile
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
	cs, err := normalizeColorSpace(opts.ColorSpace)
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
	}, nil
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

type hostingSession struct {
	host         *Host
	window       objc.ID
	view         objc.ID
	nsColorSpace objc.ID
	width        float64
	height       float64
	opts         normalizedRenderOptions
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
		borderless = uint64(0) // NSWindowStyleMaskBorderless
		buffered   = uint64(2) // NSBackingStoreBuffered
	)
	rect := appkitbind.CGRect{
		Origin: appkitbind.CGPoint{X: -10000, Y: -10000},
		Size:   appkitbind.CGSize{Width: w, Height: h},
	}
	window := appkitbind.InitWindow(objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")), rect, borderless, buffered, false)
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

	appearance := hostingNSAppearance(opts.dark, opts.accessibilityMode)
	if appearance != 0 {
		window.Send(sel("setAppearance:"), appearance)
	}
	nsColorSpace := hostingNSColorSpace(opts.colorSpace)
	if nsColorSpace != 0 {
		window.Send(sel("setColorSpace:"), nsColorSpace)
	}

	window.Send(sel("setContentViewController:"), controller)
	appkitbind.SetWindowContentSize(window, appkitbind.CGSize{Width: w, Height: h})

	view, err := host.NSView()
	if err != nil {
		return nil, err
	}
	if appearance != 0 {
		view.Send(sel("setAppearance:"), appearance)
	}

	view.Send(sel("layoutSubtreeIfNeeded"))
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
		host:         host,
		window:       window,
		view:         view,
		nsColorSpace: nsColorSpace,
		width:        w,
		height:       h,
		opts:         opts,
	}
	if opts.fit {
		sess.fitToContent()
	}
	cleanupHost = false
	cleanupWindow = false
	return sess, nil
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
	if s.window != 0 {
		closeHostingWindow(s.window)
		s.window = 0
	}
	if s.host != nil {
		err := s.host.Close()
		s.host = nil
		return err
	}
	return nil
}

func (s *hostingSession) fitToContent() {
	s.width, s.height = measureAndResizeHostingView(s.host, s.window, s.view, s.width, s.height)
}

func (s *hostingSession) prepareForCapture() {
	if s.host != nil && s.host.Dirty() {
		_ = s.host.Render()
	}
	sel := objc.RegisterName
	s.view.Send(sel("layoutSubtreeIfNeeded"))
	s.window.Send(sel("displayIfNeeded"))
	s.view.Send(sel("displayIfNeeded"))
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
			if i == 0 && offset == 0 {
				pumpRunLoop(defaultHostingWait)
			} else if remaining := time.Until(t0.Add(offset)); remaining > 0 {
				pumpRunLoop(remaining)
			} else {
				pumpRunLoop(5 * time.Millisecond)
			}
			if opts.fit && i == 0 {
				sess.fitToContent()
			}
			sess.prepareForCapture()

			res, err := captureHostingViewPNG(sess.view, outPaths[i], sess.width, sess.height, opts.scale, opts.colorSpace, sess.nsColorSpace)
			if err != nil {
				return err
			}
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
				sess.prepareForCapture()
				res, err := captureHostingViewPNG(sess.view, act.OutPath, sess.width, sess.height, opts.scale, opts.colorSpace, sess.nsColorSpace)
				if err != nil {
					return fmt.Errorf("action %d (snapshot): %w", i, err)
				}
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

func measureAndResizeHostingView(host *Host, window, view objc.ID, curW, curH float64) (float64, float64) {
	sel := objc.RegisterName
	sz, err := host.FittingSize()
	if err != nil || sz.Width <= 0 || sz.Height <= 0 {
		if fit, fitErr := host.SizeThatFits(Size{Width: curW, Height: curH}); fitErr == nil && fit.Width > 0 && fit.Height > 0 {
			sz = fit
		}
	}
	newW, newH := curW, curH
	if sz.Width > 0 && !math.IsNaN(sz.Width) && !math.IsInf(sz.Width, 0) {
		newW = max(minHostingFitSize, math.Ceil(sz.Width))
	}
	if sz.Height > 0 && !math.IsNaN(sz.Height) && !math.IsInf(sz.Height, 0) {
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

func captureHostingViewPNG(view objc.ID, path string, width, height, scale float64, colorSpace string, nsColorSpace objc.ID) (RenderResult, error) {
	sel := objc.RegisterName
	pixelW := max(1, int(math.Round(width*scale)))
	pixelH := max(1, int(math.Round(height*scale)))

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
		return RenderResult{}, fmt.Errorf("allocate bitmap image rep")
	}
	defer rep.Send(sel("release"))

	target := rep
	if nsColorSpace != 0 {
		if retagged := rep.Send(sel("bitmapImageRepByRetaggingWithColorSpace:"), nsColorSpace); retagged != 0 {
			target = retagged
		}
	}
	target.Send(sel("setSize:"), appkitbind.CGSize{Width: width, Height: height})

	bounds := objc.Send[appkitbind.CGRect](view, sel("bounds"))
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		bounds = appkitbind.CGRect{Size: appkitbind.CGSize{Width: width, Height: height}}
	}
	view.Send(sel("cacheDisplayInRect:toBitmapImageRep:"), bounds, target)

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
	return RenderResult{
		Width:       width,
		Height:      height,
		PixelWidth:  pixelW,
		PixelHeight: pixelH,
		ColorSpace:  colorSpace,
	}, nil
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
