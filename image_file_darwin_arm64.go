//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ImageNamed returns a SwiftUI Image loading the named image resource from the
// main bundle.
func ImageNamed(name string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		img := s.lib.Image().NewStringBundle(name)
		if img == nil {
			return nil, fmt.Errorf("swiftui: ImageNamed: %w", s.valueError())
		}
		s.Track(img)
		return img, nil
	}}
}

// ImageFromFile returns a SwiftUI Image loaded from the image file at path via
// AppKit's NSImage. Materialization fails if path is empty, contains a NUL
// byte, or cannot be decoded as an image.
func ImageFromFile(path string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if path == "" || strings.IndexByte(path, 0) >= 0 {
			return nil, fmt.Errorf("swiftui: ImageFromFile: invalid path %q", path)
		}
		if err := loadPanelAppKit(); err != nil {
			return nil, fmt.Errorf("swiftui: ImageFromFile: %w", err)
		}
		sel := objc.RegisterName
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
		defer pool.Send(sel("drain"))

		handle := appkitbind.InitImageWithContentsOfFile(
			objc.ID(objc.GetClass("NSImage")).Send(sel("alloc")),
			panelString(path),
		)
		if handle == 0 {
			return nil, fmt.Errorf("swiftui: ImageFromFile %q: could not load image", path)
		}
		defer handle.Send(sel("release"))

		typ, err := s.lib.NSImage().SwiftType()
		if err != nil {
			return nil, fmt.Errorf("swiftui: ImageFromFile NSImage type: %w", err)
		}
		owned, err := s.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.Copy(dst, unsafe.Pointer(&handle))
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ImageFromFile wrap NSImage: %w", err)
		}
		nsImg, err := s.lib.NSImage().AdoptSwiftValue(owned)
		if err != nil {
			_ = owned.Close()
			return nil, fmt.Errorf("swiftui: ImageFromFile adopt NSImage: %w", err)
		}
		defer nsImg.Close()

		img := s.lib.Image().NewNsImage(nsImg)
		if img == nil {
			return nil, fmt.Errorf("swiftui: ImageFromFile: %w", s.valueError())
		}
		s.Track(img)
		return img, nil
	}}
}
