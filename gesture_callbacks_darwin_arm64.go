//go:build darwin && arm64 && !portableui

package swiftui

import (
	"fmt"
	"math"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Gesture is an immutable, lazy SwiftUI gesture description such as
// [DragGesture] or [MagnifyGesture].
type Gesture interface {
	materializeGesture(*Scope) (swiftuibind.Gesture, error)
}

// Gesture attaches g to v. A nil gesture leaves v unchanged.
func (v View) Gesture(g Gesture) View {
	if g == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		nativeGesture, err := g.materializeGesture(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.GestureDefault(inner, nativeGesture, "")
		if err != nil {
			return nil, fmt.Errorf("swiftui: Gesture: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// DragGestureValue describes the state of a [DragGesture] at a point in time.
type DragGestureValue struct {
	Location                Point
	StartLocation           Point
	Translation             Size
	PredictedEndLocation    Point
	PredictedEndTranslation Size
}

func decodeDragGestureValue(v *swiftuibind.DragGestureValue) DragGestureValue {
	if v == nil {
		return DragGestureValue{}
	}
	loc := v.Location()
	start := v.StartLocation()
	trans := v.Translation()
	predLoc := v.PredictedEndLocation()
	predTrans := v.PredictedEndTranslation()
	return DragGestureValue{
		Location:                Point{X: loc.X, Y: loc.Y},
		StartLocation:           Point{X: start.X, Y: start.Y},
		Translation:             Size{Width: trans.Width, Height: trans.Height},
		PredictedEndLocation:    Point{X: predLoc.X, Y: predLoc.Y},
		PredictedEndTranslation: Size{Width: predTrans.Width, Height: predTrans.Height},
	}
}

// DragGesture is a dragging motion that invokes callbacks as the drag
// changes or ends. The zero value uses a minimum distance of 10 points in
// [CoordinateSpaceLocal].
type DragGesture struct {
	minimumDistance float64
	hasMinDistance  bool
	space           CoordinateSpace
	onChanged       func(DragGestureValue)
	onEnded         func(DragGestureValue)
}

// NewDragGesture returns a DragGesture with SwiftUI's default minimum
// distance (10 points) in [CoordinateSpaceLocal].
func NewDragGesture() DragGesture {
	return DragGesture{
		minimumDistance: 10,
		hasMinDistance:  true,
		space:           CoordinateSpaceLocal,
	}
}

// MinimumDistance returns a copy of g requiring at least distance points
// of movement before the drag begins.
func (g DragGesture) MinimumDistance(distance float64) DragGesture {
	g.minimumDistance = distance
	g.hasMinDistance = true
	return g
}

// CoordinateSpace returns a copy of g reporting locations in space.
func (g DragGesture) CoordinateSpace(space CoordinateSpace) DragGesture {
	g.space = space
	return g
}

// OnChanged returns a copy of g that invokes action as the drag value changes.
// A nil action clears any previously attached OnChanged handler.
func (g DragGesture) OnChanged(action func(DragGestureValue)) DragGesture {
	g.onChanged = action
	return g
}

// OnEnded returns a copy of g that invokes action when the drag ends.
// A nil action clears any previously attached OnEnded handler.
func (g DragGesture) OnEnded(action func(DragGestureValue)) DragGesture {
	g.onEnded = action
	return g
}

func (g DragGesture) materializeGesture(s *Scope) (swiftuibind.Gesture, error) {
	minDist := 10.0
	if g.hasMinDistance {
		minDist = g.minimumDistance
	}
	if math.IsNaN(minDist) || math.IsInf(minDist, 0) || minDist < 0 {
		return nil, fmt.Errorf("swiftui: DragGesture: minimumDistance must be finite and >= 0, got %v", minDist)
	}
	nativeSpace, err := hoverCoordinateSpace(s.lib, g.space)
	if err != nil {
		return nil, fmt.Errorf("swiftui: DragGesture: %w", err)
	}
	s.Track(nativeSpace)
	base, err := s.lib.DragGesture().NewMinimumDistanceCoordinateSpace(minDist, nativeSpace)
	if err != nil {
		return nil, fmt.Errorf("swiftui: DragGesture: %w", err)
	}
	s.Track(base)

	var changed *swiftuibind.GestureWrapper
	if g.onChanged != nil {
		cb := g.onChanged
		changed, err = base.OnChanged(func(v *swiftuibind.DragGestureValue) {
			cb(decodeDragGestureValue(v))
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: DragGesture.OnChanged: %w", err)
		}
		s.Track(changed)
	}
	if g.onEnded != nil {
		cb := g.onEnded
		var ended *swiftuibind.GestureWrapper
		if changed != nil {
			ended, err = changed.OnEndedDrag(func(v *swiftuibind.DragGestureValue) {
				cb(decodeDragGestureValue(v))
			})
		} else {
			ended, err = base.OnEnded(func(v *swiftuibind.DragGestureValue) {
				cb(decodeDragGestureValue(v))
			})
		}
		if err != nil {
			return nil, fmt.Errorf("swiftui: DragGesture.OnEnded: %w", err)
		}
		s.Track(ended)
		return ended, nil
	}
	if changed != nil {
		return changed, nil
	}
	return base, nil
}

// MagnifyGestureValue describes the state of a [MagnifyGesture] at a point in time.
type MagnifyGestureValue struct {
	Magnification float64
	Velocity      float64
	StartAnchor   UnitPoint
	StartLocation Point
}

func decodeMagnifyGestureValue(v *swiftuibind.MagnifyGestureValue) MagnifyGestureValue {
	if v == nil {
		return MagnifyGestureValue{}
	}
	anchor := v.StartAnchor()
	start := v.StartLocation()
	return MagnifyGestureValue{
		Magnification: v.Magnification(),
		Velocity:      v.Velocity(),
		StartAnchor:   UnitPoint{X: anchor.X, Y: anchor.Y},
		StartLocation: Point{X: start.X, Y: start.Y},
	}
}

// MagnifyGesture is a magnification motion that tracks scale changes and
// invokes callbacks as the gesture changes or ends. The zero value uses
// SwiftUI's default minimum scale delta (0.01).
type MagnifyGesture struct {
	minimumScaleDelta float64
	hasMinScaleDelta  bool
	onChanged         func(MagnifyGestureValue)
	onEnded           func(MagnifyGestureValue)
}

// NewMagnifyGesture returns a MagnifyGesture with SwiftUI's default
// minimum scale delta (0.01).
func NewMagnifyGesture() MagnifyGesture {
	return MagnifyGesture{
		minimumScaleDelta: 0.01,
		hasMinScaleDelta:  true,
	}
}

// MinimumScaleDelta returns a copy of g requiring at least delta scale
// change before magnification begins.
func (g MagnifyGesture) MinimumScaleDelta(delta float64) MagnifyGesture {
	g.minimumScaleDelta = delta
	g.hasMinScaleDelta = true
	return g
}

// OnChanged returns a copy of g that invokes action as the magnification changes.
// A nil action clears any previously attached OnChanged handler.
func (g MagnifyGesture) OnChanged(action func(MagnifyGestureValue)) MagnifyGesture {
	g.onChanged = action
	return g
}

// OnEnded returns a copy of g that invokes action when the magnification ends.
// A nil action clears any previously attached OnEnded handler.
func (g MagnifyGesture) OnEnded(action func(MagnifyGestureValue)) MagnifyGesture {
	g.onEnded = action
	return g
}

func (g MagnifyGesture) materializeGesture(s *Scope) (swiftuibind.Gesture, error) {
	var (
		base *swiftuibind.MagnifyGesture
		err  error
	)
	if g.hasMinScaleDelta {
		if math.IsNaN(g.minimumScaleDelta) || math.IsInf(g.minimumScaleDelta, 0) || g.minimumScaleDelta < 0 {
			return nil, fmt.Errorf("swiftui: MagnifyGesture: minimumScaleDelta must be finite and >= 0, got %v", g.minimumScaleDelta)
		}
		base, err = s.lib.MagnifyGesture().NewMinimumScaleDelta(g.minimumScaleDelta)
	} else {
		base, err = s.lib.MagnifyGesture().New()
	}
	if err != nil {
		return nil, fmt.Errorf("swiftui: MagnifyGesture: %w", err)
	}
	s.Track(base)

	var changed *swiftuibind.GestureWrapper
	if g.onChanged != nil {
		cb := g.onChanged
		changed, err = base.OnChanged(func(v *swiftuibind.MagnifyGestureValue) {
			cb(decodeMagnifyGestureValue(v))
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: MagnifyGesture.OnChanged: %w", err)
		}
		s.Track(changed)
	}
	if g.onEnded != nil {
		cb := g.onEnded
		var ended *swiftuibind.GestureWrapper
		if changed != nil {
			ended, err = changed.OnEndedMagnify(func(v *swiftuibind.MagnifyGestureValue) {
				cb(decodeMagnifyGestureValue(v))
			})
		} else {
			ended, err = base.OnEnded(func(v *swiftuibind.MagnifyGestureValue) {
				cb(decodeMagnifyGestureValue(v))
			})
		}
		if err != nil {
			return nil, fmt.Errorf("swiftui: MagnifyGesture.OnEnded: %w", err)
		}
		s.Track(ended)
		return ended, nil
	}
	if changed != nil {
		return changed, nil
	}
	return base, nil
}
