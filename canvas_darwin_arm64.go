//go:build darwin && arm64

package swiftui

import (
	"bytes"
	"encoding/binary"
	"math"
	"unicode/utf8"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CanvasState publishes an immutable command stream to a Canvas.
type CanvasState struct {
	ops *State[[]byte]
}

// NewCanvasState copies the initial render pass. Nil starts with no drawing.
func NewCanvasState(initial *CanvasOps) *CanvasState {
	return &CanvasState{ops: NewStateFunc(canvasSnapshot(initial), nil)}
}

// Set replaces the render pass and invalidates all hosts observing it.
func (s *CanvasState) Set(ops *CanvasOps) {
	if s != nil && s.ops != nil {
		s.ops.Set(canvasSnapshot(ops))
	}
}

func canvasSnapshot(ops *CanvasOps) []byte {
	if ops == nil {
		return nil
	}
	return bytes.Clone(ops.Bytes())
}

// Canvas draws the current render pass at the requested size in points.
func Canvas(state *CanvasState, width, height float64) View {
	if state == nil || state.ops == nil {
		return View{}
	}
	return (View{build: func(s *Scope) (swiftuibind.View, error) {
		snapshot := state.ops.Get()
		lib := s.lib
		canvas, err := lib.CanvasEmptyView().NewOpaqueColorModeRendersAsynchronouslyRenderer(
			false, swiftuibind.ColorRenderingModeNonLinear, false,
			func(ctx *swiftuibind.BorrowedGraphicsContext, _, _ float64) error {
				return drawCanvas(lib, ctx, snapshot)
			})
		if err != nil {
			return nil, err
		}
		s.Track(canvas)
		return canvas, nil
	}}).FrameSize(width, height)
}

// View returns a snapshot of the path as an unmodified SwiftUI shape.
func (p *Path) View() View {
	if p == nil {
		return View{}
	}
	path := bytes.Clone(p.Bytes())
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		return canvasPath(s, path)
	}}
}

// canvasReader borrows an immutable command stream for one render.
type canvasReader struct{ data []byte }

func (r *canvasReader) take(n int) ([]byte, bool) {
	if n < 0 || n > len(r.data) {
		return nil, false
	}
	out := r.data[:n]
	r.data = r.data[n:]
	return out, true
}

func (r *canvasReader) byte() (byte, bool) {
	b, ok := r.take(1)
	if !ok {
		return 0, false
	}
	return b[0], true
}

func (r *canvasReader) length() (int, bool) {
	b, ok := r.take(4)
	if !ok {
		return 0, false
	}
	return int(binary.LittleEndian.Uint32(b)), true
}

func (r *canvasReader) doubles(dst []float64) bool {
	p, ok := r.take(8 * len(dst))
	if !ok {
		return false
	}
	for i := range dst {
		dst[i] = math.Float64frombits(binary.LittleEndian.Uint64(p[i*8:]))
	}
	return true
}

func drawCanvas(lib *swiftuibind.Library, ctx *swiftuibind.BorrowedGraphicsContext, snapshot []byte) error {
	scope := newScope(lib)
	defer scope.Close()
	reader := canvasReader{snapshot}
	for len(reader.data) > 0 {
		op, _ := reader.byte()
		switch op {
		case canvasOpFill, canvasOpStroke, canvasOpClip:
			more, err := canvasDrawPath(scope, ctx, &reader, op)
			if err != nil || !more {
				return err
			}
		case canvasOpTranslate, canvasOpScale:
			var x [2]float64
			if !reader.doubles(x[:]) {
				return nil
			}
			if op == canvasOpTranslate {
				ctx.TranslateBy(x[0], x[1])
			} else {
				ctx.ScaleBy(x[0], x[1])
			}
		case canvasOpRotate, canvasOpOpacity:
			var x [1]float64
			if !reader.doubles(x[:]) {
				return nil
			}
			if op == canvasOpRotate {
				ctx.Rotate(swiftuibind.Angle{Radians: x[0]})
			} else {
				ctx.SetOpacity(x[0])
			}
		case canvasOpSave, canvasOpRestore:
			// Reserved in the version 1 command stream.
		case canvasOpText:
			more, err := canvasDrawText(scope, ctx, &reader)
			if err != nil || !more {
				return err
			}
		default:
			return nil
		}
	}
	return nil
}

func canvasDrawPath(s *Scope, ctx *swiftuibind.BorrowedGraphicsContext, r *canvasReader, op byte) (bool, error) {
	n, ok := r.length()
	if !ok {
		return false, nil
	}
	var rgba [4]float64
	if op != canvasOpClip && !r.doubles(rgba[:]) {
		return false, nil
	}
	var width [1]float64
	var dash []float64
	if op == canvasOpStroke {
		if !r.doubles(width[:]) {
			return false, nil
		}
		segments, ok := r.byte()
		if !ok {
			return false, nil
		}
		dash = make([]float64, segments)
		if !r.doubles(dash) {
			return false, nil
		}
	}
	data, ok := r.take(n)
	if !ok {
		return false, nil
	}
	path, err := canvasPath(s, data)
	if err != nil {
		return false, err
	}
	if op == canvasOpClip {
		ctx.Clip(path, s.lib.NewFillStyle(), 0)
		return true, nil
	}
	color, err := ColorRGBA(rgba[0], rgba[1], rgba[2], rgba[3]).materialize(s)
	if err != nil {
		return false, err
	}
	shading, err := s.lib.GraphicsContextShading().Color(color)
	if err != nil {
		return false, err
	}
	s.Track(shading)
	if op == canvasOpFill {
		ctx.Fill(path, shading, s.lib.NewFillStyle())
		return true, nil
	}
	// CoreGraphics defines kCGLineCapButt and kCGLineJoinMiter as zero.
	// SwiftUI's default StrokeStyle also uses miter limit 10 and phase zero.
	style := s.lib.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(width[0], 0, 0, 10, dash, 0)
	if style == nil {
		return false, s.valueError()
	}
	s.Track(style)
	ctx.StrokeWithStyle(path, shading, style)
	return true, nil
}

func canvasPath(s *Scope, data []byte) (*swiftuibind.Path, error) {
	path := s.lib.Path().New()
	if path == nil {
		return nil, s.valueError()
	}
	s.Track(path)
	affineIdentity := swiftuibind.CGAffineTransform{1, 0, 0, 1, 0, 0}
	r := canvasReader{data}
	for len(r.data) > 0 {
		op, _ := r.byte()
		var x [6]float64
		n := canvasPathOperandCount(op)
		if n < 0 || !r.doubles(x[:n]) {
			break
		}
		point := func(i int) swiftuibind.CGPoint { return swiftuibind.CGPoint{X: x[i], Y: x[i+1]} }
		switch op {
		case pathOpMove:
			path.Move(point(0))
		case pathOpLine:
			path.AddLine(point(0))
		case pathOpQuad:
			path.AddQuadCurve(point(2), point(0))
		case pathOpCubic:
			path.AddCurve(point(4), point(0), point(2))
		case pathOpArc:
			clockwise, ok := r.byte()
			if !ok {
				return path, nil
			}
			path.AddArcCenter(point(0), x[2], swiftuibind.Angle{Radians: x[3]}, swiftuibind.Angle{Radians: x[4]}, clockwise != 0, affineIdentity)
		case pathOpRect:
			path.AddRect(canvasRect(x), affineIdentity)
		case pathOpEllipse:
			path.AddEllipse(canvasRect(x), affineIdentity)
		case pathOpClose:
			path.CloseSubpath()
		}
	}
	return path, nil
}

func canvasPathOperandCount(op byte) int {
	switch op {
	case pathOpMove, pathOpLine:
		return 2
	case pathOpQuad, pathOpRect, pathOpEllipse:
		return 4
	case pathOpCubic:
		return 6
	case pathOpArc:
		return 5
	case pathOpClose:
		return 0
	default:
		return -1
	}
}

func canvasRect(x [6]float64) swiftuibind.CGRect {
	return swiftuibind.CGRect{OriginX: x[0], OriginY: x[1], SizeWidth: x[2], SizeHeight: x[3]}
}

func canvasDrawText(s *Scope, ctx *swiftuibind.BorrowedGraphicsContext, r *canvasReader) (bool, error) {
	n, ok := r.length()
	if !ok {
		return false, nil
	}
	var x [7]float64
	if !r.doubles(x[:]) {
		return false, nil
	}
	anchor, ok := r.byte()
	if !ok {
		return false, nil
	}
	raw, ok := r.take(n)
	if !ok || !utf8.Valid(raw) {
		return false, nil
	}
	font, err := s.lib.Font().SystemDefaultSize(x[6])
	if err != nil {
		return false, err
	}
	s.Track(font)
	text := s.lib.Text().NewVerbatim(string(raw))
	if text == nil {
		return false, s.valueError()
	}
	s.Track(text)
	text = text.Font(font)
	if text == nil {
		return false, s.valueError()
	}
	s.Track(text)
	color, err := ColorRGBA(x[2], x[3], x[4], x[5]).materialize(s)
	if err != nil {
		return false, err
	}
	styled, err := text.ForegroundStyle(color)
	if err != nil {
		return false, err
	}
	s.Track(styled)
	placement, err := canvasAnchor(s.lib, TextAnchor(anchor))
	if err != nil {
		return false, err
	}
	ctx.DrawAtAnchorTextCGPointUnitPoint(styled, swiftuibind.CGPoint{X: x[0], Y: x[1]}, placement)
	return true, nil
}

func canvasAnchor(lib *swiftuibind.Library, anchor TextAnchor) (swiftuibind.UnitPoint, error) {
	switch anchor {
	case TextAnchorTop:
		return lib.UnitPointTop()
	case TextAnchorBottom:
		return lib.UnitPointBottom()
	case TextAnchorLeading:
		return lib.UnitPointLeading()
	case TextAnchorTrailing:
		return lib.UnitPointTrailing()
	case TextAnchorTopLeading:
		return lib.UnitPointTopLeading()
	case TextAnchorTopTrailing:
		return lib.UnitPointTopTrailing()
	case TextAnchorBottomLeading:
		return lib.UnitPointBottomLeading()
	case TextAnchorBottomTrailing:
		return lib.UnitPointBottomTrailing()
	default:
		return lib.UnitPointCenter()
	}
}
