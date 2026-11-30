//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// RenderPNG renders root into a PNG file via SwiftUI's ImageRenderer without
// opening a window. Width and height are in points. A non-positive scale
// defaults to 1. The file is written atomically. Call RenderPNG on the macOS
// main thread via [Main], or while [Run] is servicing the main queue.
//
// For views containing AppKit-backed controls (such as Form, Picker, TextField,
// or ScrollView), prefer [RenderHostingPNG].
func RenderPNG(path string, root Viewable, width, height, scale float64) error {
	switch {
	case root == nil:
		return fmt.Errorf("swiftui: render png: nil root view")
	case path == "":
		return fmt.Errorf("swiftui: render png: empty path")
	case !validWindowSize(width, height):
		return fmt.Errorf("swiftui: render png: width and height must be positive and finite")
	case math.IsInf(scale, 1):
		return fmt.Errorf("swiftui: render png: scale must be finite")
	case !(scale > 0):
		scale = 1
	}
	var err error
	if dispatchErr := runOnAppMain(func() {
		err = renderPNG(path, root.view(), width, height, scale)
	}); dispatchErr != nil {
		err = dispatchErr
	}
	if err != nil {
		return fmt.Errorf("swiftui: render png: %w", err)
	}
	return nil
}

func renderPNG(path string, root View, width, height, scale float64) (err error) {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lib.Close()) }()

	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	if sharedApplication() == 0 {
		return fmt.Errorf("get shared AppKit application")
	}

	s := newScope(lib)
	defer func() { err = errors.Join(err, s.Close()) }()
	view, err := root.materialize(s)
	if err != nil {
		return err
	}
	content, err := lib.AnyView().New(view)
	if err != nil {
		return err
	}
	s.Track(content)
	align, err := AlignTopLeading.materialize(s)
	if err != nil {
		return err
	}
	frame, err := lib.FrameWidth(content, &width, &height, align)
	if err != nil {
		return err
	}
	s.Track(frame)
	sized, err := lib.AnyView().New(frame)
	if err != nil {
		return err
	}
	s.Track(sized)

	renderer, err := lib.ImageRenderer().NewContent(sized)
	if err != nil {
		return err
	}
	s.Track(renderer)
	if err := renderer.SetScale(scale); err != nil {
		return err
	}
	image, err := renderer.CgImage()
	if err != nil {
		return err
	}
	if image == 0 {
		return errEncodePNG
	}
	// The generated CgImage getter returns an owned CoreGraphics reference.
	defer cgImageRelease()(image)
	return writePNG(path, image)
}

var errEncodePNG = errors.New("failed to encode png representation")

var cgImageRelease = sync.OnceValue(func() func(uintptr) {
	var release func(uintptr)
	purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CGImageRelease")
	return release
})

func writePNG(path string, image uintptr) error {
	sel := objc.RegisterName
	rep := objc.ID(objc.GetClass("NSBitmapImageRep")).Send(sel("alloc")).Send(sel("initWithCGImage:"), image)
	defer rep.Send(sel("release"))
	const pngFileType = uint(4) // NSBitmapImageFileTypePNG
	properties := objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionary"))
	data := rep.Send(sel("representationUsingType:properties:"), pngFileType, properties)
	if data == 0 {
		return errEncodePNG
	}
	url := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), windowString(renderPath(path)))
	const atomicWrite = uint(1) // NSDataWritingAtomic
	var writeErr objc.ID
	if !objc.Send[bool](data, sel("writeToURL:options:error:"), url, atomicWrite, &writeErr) {
		if desc := writeErr.Send(sel("localizedDescription")); desc != 0 {
			return fmt.Errorf("write png: %s", objc.Send[string](desc, sel("UTF8String")))
		}
		return fmt.Errorf("write png")
	}
	return nil
}

// renderPath reproduces Swift String(cString:) decoding of the legacy path.
func renderPath(path string) string {
	path, _, _ = strings.Cut(path, "\x00")
	if utf8.ValidString(path) {
		return path
	}

	var out strings.Builder
	for len(path) > 0 {
		r, n := utf8.DecodeRuneInString(path)
		if r == utf8.RuneError && n == 1 {
			// Consume an incomplete prefix as a single decoding error.
			for n < len(path) && !utf8.FullRuneInString(path[:n+1]) {
				n++
			}
		}
		out.WriteRune(r)
		path = path[n:]
	}
	return out.String()
}
