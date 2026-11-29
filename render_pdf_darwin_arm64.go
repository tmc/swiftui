//go:build darwin && arm64 && !portableui

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type cgPDFSyms struct {
	createWithURL func(url uintptr, mediaBox *appkitbind.CGRect, auxInfo uintptr) uintptr
	beginPage     func(ctx uintptr, pageInfo uintptr)
	endPage       func(ctx uintptr)
	closeCtx      func(ctx uintptr)
	releaseCtx    func(ctx uintptr)
	saveGState    func(ctx uintptr)
	restoreGState func(ctx uintptr)
	translateCTM  func(ctx uintptr, tx, ty float64)
	scaleCTM      func(ctx uintptr, sx, sy float64)
}

var (
	cgPDFOnce sync.Once
	cgPDFVal  *cgPDFSyms
	cgPDFErr  error
)

func loadCGPDFSyms() (*cgPDFSyms, error) {
	cgPDFOnce.Do(func() {
		cgPDFVal, cgPDFErr = initCGPDFSyms()
	})
	return cgPDFVal, cgPDFErr
}

func initCGPDFSyms() (*cgPDFSyms, error) {
	handle, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("open CoreGraphics: %w", err)
	}
	syms := &cgPDFSyms{}
	bind := func(fnPtr any, name string) error {
		addr, err := purego.Dlsym(handle, name)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", name, err)
		}
		purego.RegisterFunc(fnPtr, addr)
		return nil
	}
	for _, spec := range []struct {
		fn   any
		name string
	}{
		{&syms.createWithURL, "CGPDFContextCreateWithURL"},
		{&syms.beginPage, "CGPDFContextBeginPage"},
		{&syms.endPage, "CGPDFContextEndPage"},
		{&syms.closeCtx, "CGPDFContextClose"},
		{&syms.releaseCtx, "CGContextRelease"},
		{&syms.saveGState, "CGContextSaveGState"},
		{&syms.restoreGState, "CGContextRestoreGState"},
		{&syms.translateCTM, "CGContextTranslateCTM"},
		{&syms.scaleCTM, "CGContextScaleCTM"},
	} {
		if err := bind(spec.fn, spec.name); err != nil {
			return nil, err
		}
	}
	return syms, nil
}

// RenderHostingPDF renders root into a vector PDF file at path using an
// offscreen NSHostingController and NSWindow.
//
// Call RenderHostingPDF on the macOS main thread via [Main], or while [Run] is
// servicing the main queue.
func RenderHostingPDF(path string, root Viewable, opts RenderOptions) (RenderResult, error) {
	if root == nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting pdf: nil root view")
	}
	if path == "" {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting pdf: empty path")
	}
	norm, err := normalizeRenderOptions(opts)
	if err != nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting pdf: %w", err)
	}
	var res RenderResult
	if dispatchErr := runOnAppMain(func() {
		res, err = renderHostingPDF(root, norm, path)
	}); dispatchErr != nil {
		err = dispatchErr
	}
	if err != nil {
		return RenderResult{}, fmt.Errorf("swiftui: render hosting pdf: %w", err)
	}
	return res, nil
}

func renderHostingPDF(root Viewable, opts normalizedRenderOptions, path string) (RenderResult, error) {
	var res RenderResult
	err := withHostingPool(func(lib *swiftuibind.Library) (err error) {
		sess, err := openHostingSession(lib, root, opts, false)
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
		sess.prepareForCapture()

		captured, err := captureHostingViewPDF(sess.view, path, sess.width, sess.height, opts.scale, opts.colorSpace)
		if err != nil {
			return err
		}
		sess.populateMetadata(&captured, beforeAG)
		res = captured
		return nil
	})
	return res, err
}

func captureHostingViewPDF(view objc.ID, path string, width, height, scale float64, colorSpace string) (RenderResult, error) {
	sel := objc.RegisterName
	bounds := objc.Send[appkitbind.CGRect](view, sel("bounds"))
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		bounds = appkitbind.CGRect{Size: appkitbind.CGSize{Width: width, Height: height}}
	}

	outPath := renderPath(path)
	// Layer-backed NSHostingViews draw SwiftUI content through their CALayer
	// tree rather than NSView.drawRect:, so render the layer tree directly into
	// a Quartz CGPDFContext when available.
	if layer := view.Send(sel("layer")); layer != 0 && objcRespondsTo(layer, sel("renderInContext:")) {
		if err := renderLayerToPDF(layer, bounds, outPath); err == nil {
			return RenderResult{
				Width:       width,
				Height:      height,
				PixelWidth:  max(1, int(math.Round(width*scale))),
				PixelHeight: max(1, int(math.Round(height*scale))),
				ColorSpace:  colorSpace,
			}, nil
		}
	}

	// Fallback to AppKit's dataWithPDFInsideRect: -> NSData.bytes/length.
	data := view.Send(sel("dataWithPDFInsideRect:"), bounds)
	if data == 0 {
		return RenderResult{}, fmt.Errorf("generate pdf data")
	}
	length := objc.Send[int](data, sel("length"))
	if length <= 0 {
		return RenderResult{}, fmt.Errorf("empty pdf data")
	}
	bytesPtr := objc.Send[unsafe.Pointer](data, sel("bytes"))
	if bytesPtr == nil {
		return RenderResult{}, fmt.Errorf("nil pdf data bytes")
	}
	pdfBytes := unsafe.Slice((*byte)(bytesPtr), length)
	if err := os.WriteFile(outPath, pdfBytes, 0o644); err != nil {
		return RenderResult{}, fmt.Errorf("write pdf: %w", err)
	}
	return RenderResult{
		Width:       width,
		Height:      height,
		PixelWidth:  max(1, int(math.Round(width*scale))),
		PixelHeight: max(1, int(math.Round(height*scale))),
		ColorSpace:  colorSpace,
	}, nil
}

func renderLayerToPDF(layer objc.ID, bounds appkitbind.CGRect, outPath string) error {
	syms, err := loadCGPDFSyms()
	if err != nil {
		return err
	}
	sel := objc.RegisterName
	url := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), windowString(outPath))
	if url == 0 {
		return fmt.Errorf("create file URL for %q", outPath)
	}
	mediaBox := appkitbind.CGRect{
		Size: bounds.Size,
	}
	ctx := syms.createWithURL(uintptr(url), &mediaBox, 0)
	if ctx == 0 {
		return fmt.Errorf("create CGPDFContext for %q", outPath)
	}
	defer syms.releaseCtx(ctx)

	syms.beginPage(ctx, 0)
	syms.saveGState(ctx)
	if objcRespondsTo(layer, sel("isGeometryFlipped")) && objc.Send[bool](layer, sel("isGeometryFlipped")) {
		syms.translateCTM(ctx, 0, bounds.Size.Height)
		syms.scaleCTM(ctx, 1, -1)
	}
	layer.Send(sel("renderInContext:"), ctx)
	syms.restoreGState(ctx)
	syms.endPage(ctx)
	syms.closeCtx(ctx)
	return nil
}
