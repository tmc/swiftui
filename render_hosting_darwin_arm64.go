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
}

// RenderResult reports the actual dimensions and color space of a rendered PNG.
type RenderResult struct {
	Width, Height           float64
	PixelWidth, PixelHeight int
	ColorSpace              string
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

type normalizedRenderOptions struct {
	width      float64
	height     float64
	scale      float64
	fit        bool
	colorSpace string
	wait       time.Duration
	dark       bool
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
		width:      w,
		height:     h,
		scale:      scale,
		fit:        fit,
		colorSpace: cs,
		wait:       wait,
		dark:       opts.Dark,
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

func renderHostingFrames(root Viewable, opts normalizedRenderOptions, offsets []time.Duration, outPaths []string) (results []RenderResult, err error) {
	lib, err := swiftuibind.Open()
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, lib.Close()) }()

	sel := objc.RegisterName
	results, err = renderHostingFramesInPool(lib, root, opts, offsets, outPaths)
	// Flush CoreAnimation and run one brief runloop tick after the inner
	// autorelease pool drains so AppKit finishes tearing down the closed
	// offscreen window immediately.
	if caTx := objc.ID(objc.GetClass("CATransaction")); caTx != 0 {
		caTx.Send(sel("flush"))
	}
	pumpRunLoop(time.Millisecond)
	return results, err
}

func renderHostingFramesInPool(lib *swiftuibind.Library, root Viewable, opts normalizedRenderOptions, offsets []time.Duration, outPaths []string) (results []RenderResult, err error) {
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))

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
	defer func() { err = errors.Join(err, host.Close()) }()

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
	defer func() {
		window.Send(sel("orderOut:"), objc.ID(0))
		window.Send(sel("setContentViewController:"), objc.ID(0))
		window.Send(sel("setContentView:"), objc.ID(0))
		window.Send(sel("close"))
		window.Send(sel("release"))
	}()

	appearanceName := "NSAppearanceNameAqua"
	if opts.dark {
		appearanceName = "NSAppearanceNameDarkAqua"
	}
	appearance := objc.ID(objc.GetClass("NSAppearance")).Send(sel("appearanceNamed:"), windowString(appearanceName))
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

	if opts.fit {
		w, h = measureAndResizeHostingView(host, window, view, w, h)
	}

	t0 := time.Now()
	results = make([]RenderResult, len(offsets))
	for i, offset := range offsets {
		if i == 0 && offset == 0 {
			pumpRunLoop(defaultHostingWait)
		} else if remaining := time.Until(t0.Add(offset)); remaining > 0 {
			pumpRunLoop(remaining)
		} else {
			pumpRunLoop(5 * time.Millisecond)
		}
		if opts.fit && i == 0 {
			w, h = measureAndResizeHostingView(host, window, view, w, h)
		}
		view.Send(sel("layoutSubtreeIfNeeded"))
		window.Send(sel("displayIfNeeded"))
		view.Send(sel("displayIfNeeded"))

		res, err := captureHostingViewPNG(view, outPaths[i], w, h, opts.scale, opts.colorSpace, nsColorSpace)
		if err != nil {
			return nil, err
		}
		results[i] = res
	}
	return results, nil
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
