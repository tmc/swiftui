//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// EdgeSet is a bitmask of view edges, corresponding to SwiftUI.Edge.Set.
type EdgeSet uint8

const (
	EdgeTop        EdgeSet = 0x1
	EdgeLeading    EdgeSet = 0x2
	EdgeBottom     EdgeSet = 0x4
	EdgeTrailing   EdgeSet = 0x8
	EdgeAll        EdgeSet = 0xf
	EdgeHorizontal EdgeSet = 0xa
	EdgeVertical   EdgeSet = 0x5
)

// String formats the active edges of e.
func (e EdgeSet) String() string {
	return swiftuibind.EdgeSet(e).String()
}

func (e EdgeSet) toBind() swiftuibind.EdgeSet {
	return swiftuibind.EdgeSet(e)
}

// EdgeInsets specifies per-edge inset distances in points.
type EdgeInsets struct {
	Top      float64
	Leading  float64
	Bottom   float64
	Trailing float64
}

func (insets EdgeInsets) toBind() swiftuibind.EdgeInsets {
	return swiftuibind.EdgeInsets{
		Top:      insets.Top,
		Leading:  insets.Leading,
		Bottom:   insets.Bottom,
		Trailing: insets.Trailing,
	}
}

// ColorScheme represents a SwiftUI light or dark appearance.
type ColorScheme uint8

const (
	ColorSchemeLight ColorScheme = iota
	ColorSchemeDark
)

// String returns the Swift case name of s.
func (s ColorScheme) String() string {
	return swiftuibind.ColorScheme(s).String()
}

func (s ColorScheme) toBind() swiftuibind.ColorScheme {
	return swiftuibind.ColorScheme(s)
}

func colorSchemeFromBind(s swiftuibind.ColorScheme) ColorScheme {
	return ColorScheme(s)
}

// AxisSet is a bitmask of scrollable axes, corresponding to SwiftUI.Axis.Set.
type AxisSet uint8

const (
	AxisHorizontal AxisSet = 0x1
	AxisVertical   AxisSet = 0x2
)

// String formats the active axes of a.
func (a AxisSet) String() string {
	return swiftuibind.AxisSet(a).String()
}

func (a AxisSet) toBind() swiftuibind.AxisSet {
	return swiftuibind.AxisSet(a)
}

// ImageResizingMode specifies how SwiftUI resizes an image.
type ImageResizingMode uint8

const (
	ImageResizingModeTile ImageResizingMode = iota
	ImageResizingModeStretch
)

// String returns the Swift case name of m.
func (m ImageResizingMode) String() string {
	return swiftuibind.ImageResizingMode(m).String()
}

func (m ImageResizingMode) toBind() swiftuibind.ImageResizingMode {
	return swiftuibind.ImageResizingMode(m)
}

// ImageInterpolation specifies the interpolation quality when resizing an image.
type ImageInterpolation uint8

const (
	ImageInterpolationNone ImageInterpolation = iota
	ImageInterpolationLow
	ImageInterpolationMedium
	ImageInterpolationHigh
)

// String returns the Swift case name of m.
func (m ImageInterpolation) String() string {
	return swiftuibind.ImageInterpolation(m).String()
}

func (m ImageInterpolation) toBind() swiftuibind.ImageInterpolation {
	return swiftuibind.ImageInterpolation(m)
}

// Size represents a 2D layout size in points.
type Size struct {
	Width  float64
	Height float64
}

func (s Size) toBind() swiftuibind.CGSize {
	return swiftuibind.CGSize{Width: s.Width, Height: s.Height}
}

func sizeFromBind(s swiftuibind.CGSize) Size {
	return Size{Width: s.Width, Height: s.Height}
}

// ContentMode specifies how an image meets the size proposed by its parent.
type ContentMode uint8

const (
	ContentModeFit ContentMode = iota
	ContentModeFill
)

// String returns the Swift case name of m.
func (m ContentMode) String() string {
	return swiftuibind.ContentMode(m).String()
}

func (m ContentMode) toBind() swiftuibind.ContentMode {
	return swiftuibind.ContentMode(m)
}
