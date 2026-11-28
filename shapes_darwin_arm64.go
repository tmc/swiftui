//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"
	"slices"

	"github.com/tmc/swiftui/internal/bordercompose"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// LineCap specifies the endpoint style for a stroked shape.
type LineCap int32

const (
	LineCapButt LineCap = iota
	LineCapRound
	LineCapSquare
)

// LineJoin specifies the junction style between connected segments of a stroked shape.
type LineJoin int32

const (
	LineJoinMiter LineJoin = iota
	LineJoinRound
	LineJoinBevel
)

// StrokeOptions configures [ShapeView.StrokeStyle].
// Zero values use SwiftUI defaults: line width 1, [LineCapButt], [LineJoinMiter],
// and miter limit 10. Negative or non-finite values return an error during
// materialization.
type StrokeOptions struct {
	LineWidth  float64
	LineCap    LineCap
	LineJoin   LineJoin
	MiterLimit float64
	Dash       []float64
}

// ShapeView is a SwiftUI shape builder that embeds [View] so both shape-specific
// styling ([ShapeView.Stroke], [ShapeView.StrokeBorder], [ShapeView.StrokeStyle])
// and standard [View] modifiers chain seamlessly.
// The zero ShapeView renders as an empty view, but calling [ShapeView.Stroke],
// [ShapeView.StrokeBorder], or [ShapeView.StrokeStyle] on a zero ShapeView
// returns an error during materialization.
type ShapeView struct {
	View
	buildShape func(*Scope) (swiftuibind.Shape, error)
}

func newShapeView(build func(*Scope) (swiftuibind.Shape, error)) ShapeView {
	return ShapeView{
		View: View{build: func(s *Scope) (swiftuibind.View, error) {
			shape, err := build(s)
			if err != nil {
				return nil, err
			}
			return swiftValue{shape.SwiftValue()}, nil
		}},
		buildShape: build,
	}
}

// Rectangle creates a native SwiftUI rectangular shape aligned inside its frame.
func Rectangle() ShapeView {
	return newShapeView(func(s *Scope) (swiftuibind.Shape, error) {
		shape := s.lib.Rectangle().New()
		if shape == nil {
			return nil, fmt.Errorf("swiftui: Rectangle: %w", s.valueError())
		}
		s.Track(shape)
		return shape, nil
	})
}

// Capsule creates a native SwiftUI pill shape with continuous rounded ends.
func Capsule() ShapeView {
	return newShapeView(func(s *Scope) (swiftuibind.Shape, error) {
		shape := s.lib.Capsule().NewStyle(swiftuibind.RoundedCornerStyleContinuous)
		if shape == nil {
			return nil, fmt.Errorf("swiftui: Capsule: %w", s.valueError())
		}
		s.Track(shape)
		return shape, nil
	})
}

// Ellipse creates a native SwiftUI ellipse aligned inside its frame.
func Ellipse() ShapeView {
	return newShapeView(func(s *Scope) (swiftuibind.Shape, error) {
		shape := s.lib.Ellipse().New()
		if shape == nil {
			return nil, fmt.Errorf("swiftui: Ellipse: %w", s.valueError())
		}
		s.Track(shape)
		return shape, nil
	})
}

// Stroke draws a stroke of color and lineWidth centered on sh's boundary.
func (sh ShapeView) Stroke(color Color, lineWidth float64) View {
	return shapeStroke(sh, color, lineWidth)
}

// StrokeBorder draws an antialiased stroke of lineWidth inside sh's boundary.
func (sh ShapeView) StrokeBorder(lineWidth float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if sh.buildShape == nil {
			return nil, fmt.Errorf("swiftui: StrokeBorder: zero ShapeView")
		}
		shape, err := sh.buildShape(s)
		if err != nil {
			return nil, err
		}
		border, err := makeShapeStrokeBorder(s, shape, lineWidth)
		if err != nil {
			return nil, fmt.Errorf("swiftui: StrokeBorder: %w", err)
		}
		return border, nil
	}}
}

// StrokeStyle outlines sh inside its boundary using opts.
func (sh ShapeView) StrokeStyle(opts StrokeOptions) View {
	dash := slices.Clone(opts.Dash)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if sh.buildShape == nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle: zero ShapeView")
		}
		lineWidth := opts.LineWidth
		if lineWidth == 0 {
			lineWidth = 1
		}
		if math.IsNaN(lineWidth) || math.IsInf(lineWidth, 0) || lineWidth < 0 {
			return nil, fmt.Errorf("swiftui: StrokeStyle: invalid line width %g", opts.LineWidth)
		}
		miterLimit := opts.MiterLimit
		if miterLimit == 0 {
			miterLimit = 10
		}
		if math.IsNaN(miterLimit) || math.IsInf(miterLimit, 0) || miterLimit < 0 {
			return nil, fmt.Errorf("swiftui: StrokeStyle: invalid miter limit %g", opts.MiterLimit)
		}
		if opts.LineCap < LineCapButt || opts.LineCap > LineCapSquare {
			return nil, fmt.Errorf("swiftui: StrokeStyle: invalid line cap %d", opts.LineCap)
		}
		if opts.LineJoin < LineJoinMiter || opts.LineJoin > LineJoinBevel {
			return nil, fmt.Errorf("swiftui: StrokeStyle: invalid line join %d", opts.LineJoin)
		}
		for _, d := range dash {
			if math.IsNaN(d) || math.IsInf(d, 0) || d < 0 {
				return nil, fmt.Errorf("swiftui: StrokeStyle: invalid dash length %g", d)
			}
		}

		shape, err := sh.buildShape(s)
		if err != nil {
			return nil, err
		}
		style := s.lib.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDash(
			lineWidth, int32(opts.LineCap), int32(opts.LineJoin), miterLimit, dash,
		)
		if style == nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle: %w", s.valueError())
		}
		s.Track(style)

		bc := bordercompose.Default()
		if err := bc.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle: %w", err)
		}
		bcShape, err := copySwiftValue(bc.SwiftLibrary(), shape.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle shape copy: %w", err)
		}
		defer bcShape.Close()

		bcStyleVal, err := copySwiftValue(bc.SwiftLibrary(), style.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle style copy: %w", err)
		}
		bcStyle, err := bc.StrokeStyle().AdoptSwiftValue(bcStyleVal)
		if err != nil {
			_ = bcStyleVal.Close()
			return nil, fmt.Errorf("swiftui: StrokeStyle style adopt: %w", err)
		}
		defer bcStyle.Close()

		stroked, err := bc.StrokeBorderStyle(swiftValue{bcShape}, bcStyle, true)
		if err != nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle: %w", err)
		}
		defer stroked.Close()

		out, err := copySwiftValue(s.lib.SwiftLibrary(), stroked.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: StrokeStyle result copy: %w", err)
		}
		s.Track(out)
		return swiftValue{out}, nil
	}}
}
