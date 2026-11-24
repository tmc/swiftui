//go:build darwin && arm64

package swiftui

import (
	"encoding/binary"
	"math"
)

// Canvas opcode wire format. It has two opcode namespaces:
//
//	Path ops (nested inside Canvas Stroke/Fill/Clip payloads)
//	0x01 Move      : f64 x, f64 y
//	0x02 Line      : f64 x, f64 y
//	0x03 Quad      : f64 cx, f64 cy, f64 x, f64 y
//	0x04 Cubic     : f64 c1x, f64 c1y, f64 c2x, f64 c2y, f64 x, f64 y
//	0x05 Arc       : f64 cx, f64 cy, f64 r, f64 a0, f64 a1, u8 clockwise
//	0x06 Rect      : f64 x, f64 y, f64 w, f64 h
//	0x07 Ellipse   : f64 x, f64 y, f64 w, f64 h
//	0x08 Close     : (no operands)
//
//	Canvas ops (top-level in a Canvas blob)
//	0x10 Stroke    : u32 pathLen, f64 r,g,b,a, f64 lineWidth, u8 dashN, f64[dashN] dashes, <pathLen bytes of Path ops>
//	0x11 Fill      : u32 pathLen, f64 r,g,b,a, <pathLen bytes of Path ops>
//	0x12 Clip      : u32 pathLen, <pathLen bytes of Path ops>
//	0x13 Translate : f64 dx, f64 dy
//	0x14 Scale     : f64 sx, f64 sy
//	0x15 Rotate    : f64 radians
//	0x16 Save      : reserved (v1 decoder no-op)
//	0x17 Restore   : reserved (v1 decoder no-op)
//	0x18 Opacity   : f64 a
//	0x19 Text      : u32 utf8Len, f64 x,y, f64 r,g,b,a, f64 size, u8 anchor, utf8 bytes
//
// All integers are little-endian; f64 is IEEE-754.

const (
	pathOpMove    byte = 0x01
	pathOpLine    byte = 0x02
	pathOpQuad    byte = 0x03
	pathOpCubic   byte = 0x04
	pathOpArc     byte = 0x05
	pathOpRect    byte = 0x06
	pathOpEllipse byte = 0x07
	pathOpClose   byte = 0x08

	canvasOpStroke    byte = 0x10
	canvasOpFill      byte = 0x11
	canvasOpClip      byte = 0x12
	canvasOpTranslate byte = 0x13
	canvasOpScale     byte = 0x14
	canvasOpRotate    byte = 0x15
	canvasOpSave      byte = 0x16
	canvasOpRestore   byte = 0x17
	canvasOpOpacity   byte = 0x18
	canvasOpText      byte = 0x19
)

// TextAnchor identifies the point in a Canvas text label placed at (x, y).
type TextAnchor byte

const (
	TextAnchorCenter TextAnchor = iota
	TextAnchorTop
	TextAnchorBottom
	TextAnchorLeading
	TextAnchorTrailing
	TextAnchorTopLeading
	TextAnchorTopTrailing
	TextAnchorBottomLeading
	TextAnchorBottomTrailing
)

// Path is a mutable opcode builder for SwiftUI Path shapes. A Path is
// cheap to construct and its underlying buffer is reusable. Methods return
// the receiver for fluent chaining.
//
// Call View to use the path directly as a SwiftUI view.
type Path struct {
	buf []byte
}

// NewPath creates a fresh Path with an empty opcode buffer.
func NewPath() *Path { return &Path{} }

// Bytes returns a reference to the underlying opcode buffer. The slice is
// valid until the next mutation on p; callers that need to retain the
// bytes beyond that should copy.
func (p *Path) Bytes() []byte { return p.buf }

// Reset clears the opcode buffer without releasing backing storage.
func (p *Path) Reset() *Path {
	p.buf = p.buf[:0]
	return p
}

func (p *Path) writeF64(v float64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	p.buf = append(p.buf, b[:]...)
}

// Move starts a new subpath at (x, y).
func (p *Path) Move(x, y float64) *Path {
	p.buf = append(p.buf, pathOpMove)
	p.writeF64(x)
	p.writeF64(y)
	return p
}

// Line appends a straight segment from the current point to (x, y).
func (p *Path) Line(x, y float64) *Path {
	p.buf = append(p.buf, pathOpLine)
	p.writeF64(x)
	p.writeF64(y)
	return p
}

// Quad appends a quadratic bezier segment with a single control point.
func (p *Path) Quad(cx, cy, x, y float64) *Path {
	p.buf = append(p.buf, pathOpQuad)
	p.writeF64(cx)
	p.writeF64(cy)
	p.writeF64(x)
	p.writeF64(y)
	return p
}

// Cubic appends a cubic bezier segment with two control points. This is
// the primary building block for Sankey ribbons and curved network edges.
func (p *Path) Cubic(c1x, c1y, c2x, c2y, x, y float64) *Path {
	p.buf = append(p.buf, pathOpCubic)
	p.writeF64(c1x)
	p.writeF64(c1y)
	p.writeF64(c2x)
	p.writeF64(c2y)
	p.writeF64(x)
	p.writeF64(y)
	return p
}

// Arc appends a circular arc centered at (cx, cy) with radius r, sweeping
// from startRadians to endRadians. If clockwise, the sweep direction is
// flipped.
func (p *Path) Arc(cx, cy, r, startRadians, endRadians float64, clockwise bool) *Path {
	p.buf = append(p.buf, pathOpArc)
	p.writeF64(cx)
	p.writeF64(cy)
	p.writeF64(r)
	p.writeF64(startRadians)
	p.writeF64(endRadians)
	var cw byte
	if clockwise {
		cw = 1
	}
	p.buf = append(p.buf, cw)
	return p
}

// Rect appends an axis-aligned rectangle subpath.
func (p *Path) Rect(x, y, w, h float64) *Path {
	p.buf = append(p.buf, pathOpRect)
	p.writeF64(x)
	p.writeF64(y)
	p.writeF64(w)
	p.writeF64(h)
	return p
}

// Ellipse appends an ellipse subpath inscribed in the given rectangle.
func (p *Path) Ellipse(x, y, w, h float64) *Path {
	p.buf = append(p.buf, pathOpEllipse)
	p.writeF64(x)
	p.writeF64(y)
	p.writeF64(w)
	p.writeF64(h)
	return p
}

// Close closes the current subpath by appending a straight segment back
// to its starting point.
func (p *Path) Close() *Path {
	p.buf = append(p.buf, pathOpClose)
	return p
}

// CanvasColor specifies an sRGB fill, stroke or text color.
type CanvasColor struct{ R, G, B, A float64 }

// CanvasOps records one render pass. Stroke, Fill and Clip copy the path,
// allowing the builder to be reused immediately.
type CanvasOps struct {
	buf []byte
}

// NewCanvasOps creates an empty CanvasOps buffer.
func NewCanvasOps() *CanvasOps { return &CanvasOps{} }

// Bytes returns a reference to the opcode buffer. The slice is valid until
// the next mutation on c.
func (c *CanvasOps) Bytes() []byte { return c.buf }

// Reset clears the opcode buffer without releasing backing storage. Useful
// for per-frame rebuilds.
func (c *CanvasOps) Reset() *CanvasOps {
	c.buf = c.buf[:0]
	return c
}

func (c *CanvasOps) writeU32(v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	c.buf = append(c.buf, b[:]...)
}

func (c *CanvasOps) writeF64(v float64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	c.buf = append(c.buf, b[:]...)
}

// Stroke outlines the given Path with the given color and line width. If
// dash is non-empty, the outline uses the provided dash pattern (in points,
// alternating on/off); pass nil for a solid stroke.
func (c *CanvasOps) Stroke(p *Path, col CanvasColor, lineWidth float64, dash []float64) *CanvasOps {
	c.buf = append(c.buf, canvasOpStroke)
	c.writeU32(uint32(len(p.buf)))
	c.writeF64(col.R)
	c.writeF64(col.G)
	c.writeF64(col.B)
	c.writeF64(col.A)
	c.writeF64(lineWidth)
	if len(dash) > 255 {
		dash = dash[:255] // v1 caps dash-pattern length at 255 segments
	}
	c.buf = append(c.buf, byte(len(dash)))
	for _, d := range dash {
		c.writeF64(d)
	}
	c.buf = append(c.buf, p.buf...)
	return c
}

// Fill fills the given Path with the given color.
func (c *CanvasOps) Fill(p *Path, col CanvasColor) *CanvasOps {
	c.buf = append(c.buf, canvasOpFill)
	c.writeU32(uint32(len(p.buf)))
	c.writeF64(col.R)
	c.writeF64(col.G)
	c.writeF64(col.B)
	c.writeF64(col.A)
	c.buf = append(c.buf, p.buf...)
	return c
}

// Clip restricts subsequent drawing to the interior of the given Path.
func (c *CanvasOps) Clip(p *Path) *CanvasOps {
	c.buf = append(c.buf, canvasOpClip)
	c.writeU32(uint32(len(p.buf)))
	c.buf = append(c.buf, p.buf...)
	return c
}

// Translate shifts the coordinate system by (dx, dy).
func (c *CanvasOps) Translate(dx, dy float64) *CanvasOps {
	c.buf = append(c.buf, canvasOpTranslate)
	c.writeF64(dx)
	c.writeF64(dy)
	return c
}

// Scale multiplies the coordinate system by (sx, sy).
func (c *CanvasOps) Scale(sx, sy float64) *CanvasOps {
	c.buf = append(c.buf, canvasOpScale)
	c.writeF64(sx)
	c.writeF64(sy)
	return c
}

// Rotate rotates the coordinate system by the given angle in radians.
func (c *CanvasOps) Rotate(radians float64) *CanvasOps {
	c.buf = append(c.buf, canvasOpRotate)
	c.writeF64(radians)
	return c
}

// Opacity sets the global opacity multiplier for subsequent drawing.
func (c *CanvasOps) Opacity(a float64) *CanvasOps {
	c.buf = append(c.buf, canvasOpOpacity)
	c.writeF64(a)
	return c
}

// Text draws s at (x, y) using the given color, font size, and anchor.
func (c *CanvasOps) Text(s string, x, y float64, col CanvasColor, size float64, anchor TextAnchor) *CanvasOps {
	c.buf = append(c.buf, canvasOpText)
	c.writeU32(uint32(len(s)))
	c.writeF64(x)
	c.writeF64(y)
	c.writeF64(col.R)
	c.writeF64(col.G)
	c.writeF64(col.B)
	c.writeF64(col.A)
	c.writeF64(size)
	c.buf = append(c.buf, byte(anchor))
	c.buf = append(c.buf, s...)
	return c
}
