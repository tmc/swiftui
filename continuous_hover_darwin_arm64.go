//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Point describes a two-dimensional location in points.
type Point struct{ X, Y float64 }

// HoverPhase reports the pointer state delivered by [View.OnContinuousHover].
// When Active is true, Location holds the pointer coordinates in the requested
// [CoordinateSpace]. When Active is false, the pointer has left the view.
type HoverPhase struct {
	Active   bool
	Location Point
}

// Ended reports whether the hover interaction has ended.
func (p HoverPhase) Ended() bool { return !p.Active }

// OnContinuousHover tracks continuous pointer movement across v in space.
// A nil action leaves v unchanged.
func (v View) OnContinuousHover(space CoordinateSpace, action func(HoverPhase)) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		hoverType, err := s.lib.HoverPhase().SwiftType()
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnContinuousHover: %w", err)
		}
		if layout := hoverType.Layout(); layout.Size < 17 {
			return nil, fmt.Errorf("swiftui: OnContinuousHover: unexpected HoverPhase layout: %+v", layout)
		}
		nativeSpace, err := hoverCoordinateSpace(s.lib, space)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnContinuousHover: %w", err)
		}
		s.Track(nativeSpace)
		out, err := s.lib.OnContinuousHoverCoordinateSpacePerform(base, nativeSpace, func(native *swiftuibind.HoverPhase) {
			phase, err := decodeHoverPhase(native)
			if err != nil {
				// SwiftUI's hover callback cannot return an error; drop
				// malformed payloads rather than delivering bogus state.
				return
			}
			action(phase)
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnContinuousHover: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func hoverCoordinateSpace(lib *swiftuibind.Library, space CoordinateSpace) (*swiftuibind.CoordinateSpace2, error) {
	var sym string
	switch space {
	case CoordinateSpaceLocal:
		sym = "$s7SwiftUI15CoordinateSpaceO5localyA2CmFWC"
	case CoordinateSpaceGlobal:
		sym = "$s7SwiftUI15CoordinateSpaceO6globalyA2CmFWC"
	default:
		return nil, fmt.Errorf("unknown coordinate space %d", space)
	}
	typ, err := lib.CoordinateSpace2().SwiftType()
	if err != nil {
		return nil, err
	}
	tag, err := lib.SwiftLibrary().EnumCaseTag(sym)
	if err != nil {
		return nil, err
	}
	return geometryCoordinateSpace(lib, typ, tag)
}

func decodeHoverPhase(native *swiftuibind.HoverPhase) (HoverPhase, error) {
	if native == nil || native.SwiftValue() == nil {
		return HoverPhase{}, fmt.Errorf("swiftui: decodeHoverPhase: nil hover phase")
	}
	if layout := native.SwiftValue().Type().Layout(); layout.Size < 17 {
		return HoverPhase{}, fmt.Errorf("swiftui: unexpected HoverPhase layout: %+v", layout)
	}
	var out HoverPhase
	err := native.SwiftValue().Borrow(func(ptr unsafe.Pointer) error {
		// SwiftUI.HoverPhase is @frozen:
		//   case active(CGPoint) -> tag 0, payload {X, Y float64} at offset 0
		//   case ended           -> tag 1 at offset 16
		tag := *(*uint8)(unsafe.Add(ptr, 16))
		switch tag {
		case 0:
			out = HoverPhase{
				Active: true,
				Location: Point{
					X: *(*float64)(ptr),
					Y: *(*float64)(unsafe.Add(ptr, 8)),
				},
			}
		case 1:
			out = HoverPhase{Active: false}
		default:
			return fmt.Errorf("swiftui: unexpected HoverPhase tag %d", tag)
		}
		return nil
	})
	return out, err
}
