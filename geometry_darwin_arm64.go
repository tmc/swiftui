package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CoordinateSpace selects the reference frame for GeometryProxy.Frame.
type CoordinateSpace uint8

const (
	// CoordinateSpaceLocal measures relative to the GeometryReader.
	CoordinateSpaceLocal CoordinateSpace = iota
	// CoordinateSpaceGlobal measures relative to the root of the hierarchy.
	CoordinateSpaceGlobal
)

// Rect describes a rectangle in points.
type Rect struct{ X, Y, Width, Height float64 }

// GeometryProxy is a snapshot of the geometry SwiftUI supplied to a reader.
type GeometryProxy struct {
	size   Size
	insets EdgeInsets
	global Rect
}

// Size returns the size proposed for the reader's content.
func (p GeometryProxy) Size() Size { return p.size }

// SafeAreaInsets returns the reader's per-edge safe area insets.
func (p GeometryProxy) SafeAreaInsets() EdgeInsets { return p.insets }

// Frame returns the reader's bounds in space. An unknown space returns a zero Rect.
func (p GeometryProxy) Frame(space CoordinateSpace) Rect {
	switch space {
	case CoordinateSpaceLocal:
		return Rect{Width: p.size.Width, Height: p.size.Height}
	case CoordinateSpaceGlobal:
		return p.global
	default:
		return Rect{}
	}
}

// GeometryReader fills the proposed space and builds content from its geometry.
// SwiftUI may call build repeatedly during layout. Keep build free of side effects
// that invalidate the same layout. A nil callback returns an empty view.
func GeometryReader(build func(GeometryProxy) Viewable) View {
	if build == nil {
		return Empty()
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		lib := s.lib
		fallback, err := eraseBuilderView(s, Empty())
		if err != nil {
			return nil, err
		}
		typ, err := lib.CoordinateSpace2().SwiftType()
		if err != nil {
			return nil, err
		}
		tag, err := lib.SwiftLibrary().EnumCaseTag("$s7SwiftUI15CoordinateSpaceO6globalyA2CmFWC")
		if err != nil {
			return nil, fmt.Errorf("swiftui: global coordinate space: %w", err)
		}
		view, err := lib.GeometryReader().NewContent(swiftuibind.BorrowedValueBuilder[*swiftuibind.GeometryProxy, *swiftuibind.AnyView]{
			Fallback: fallback,
			BuildOwned: func(native *swiftuibind.GeometryProxy) (*swiftuibind.AnyView, error) {
				space, err := geometryCoordinateSpace(lib, typ, tag)
				if err != nil {
					return nil, err
				}
				defer space.Close()
				frame := native.Frame(space)
				proxy := GeometryProxy{
					size:   sizeFromBind(native.Size()),
					insets: EdgeInsets(native.SafeAreaInsets()),
					global: Rect{X: frame.OriginX, Y: frame.OriginY, Width: frame.SizeWidth, Height: frame.SizeHeight},
				}
				child := newScope(lib)
				defer child.Close()
				content := build(proxy)
				if content == nil {
					content = Empty()
				}
				value, err := content.view().materialize(child)
				if err != nil {
					return nil, err
				}
				return lib.AnyView().New(value)
			},
		})
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

func geometryCoordinateSpace(lib *swiftuibind.Library, typ swiftruntime.Type, tag uint32) (*swiftuibind.CoordinateSpace2, error) {
	value, err := lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.InjectEnumTag(dst, tag)
	})
	if err != nil {
		return nil, err
	}
	space, err := lib.CoordinateSpace2().AdoptSwiftValue(value)
	if err != nil {
		value.Close()
		return nil, err
	}
	return space, nil
}
