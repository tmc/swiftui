//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Viewable is implemented by [View] and container builders such as
// [VStackView], [HStackView], and [ZStackView].
type Viewable interface {
	view() View
}

// View is an immutable, lazy SwiftUI view description. It holds no live Swift
// memory until materialized inside a [Scope]. The zero value renders an empty
// view ([swiftui.EmptyView]) and is skipped by stack containers.
type View struct {
	build func(*Scope) (swiftuibind.View, error)
}

func (v View) view() View { return v }

// IsEmpty reports whether v is the zero View.
func (v View) IsEmpty() bool { return v.build == nil }

// materialize builds the concrete SwiftUI view inside s. The returned
// swiftuibind.View is owned by s and preserves its concrete Swift runtime type.
func (v View) materialize(s *Scope) (swiftuibind.View, error) {
	if s == nil || s.lib == nil {
		return nil, fmt.Errorf("swiftui: nil scope")
	}
	if v.build == nil {
		return materializeEmpty(s)
	}
	return v.build(s)
}

// Erased wraps v in a SwiftUI AnyView. Use it to keep a parent's concrete
// type stable when this child's type changes between renders.
func (v View) Erased() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		return eraseBuilderView(s, v)
	}}
}

// Modifier transforms a [View] into a modified [View]. Use with [View.Apply]
// for reusable modifier bundles.
type Modifier func(View) View

// Apply applies mods to v in left-to-right order, skipping nil modifiers.
func (v View) Apply(mods ...Modifier) View {
	for _, m := range mods {
		if m != nil {
			v = m(v)
		}
	}
	return v
}

// Opacity sets the transparency of v (0.0 is fully transparent, 1.0 is opaque).
func (v View) Opacity(alpha float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Opacity(inner, alpha)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Opacity: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Padding adds uniform padding of length points on all edges of v.
func (v View) Padding(length float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.PaddingFloat64(inner, length)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Padding: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// PaddingEdges adds padding of length points to the specified edges of v.
func (v View) PaddingEdges(edges EdgeSet, length float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		l := length
		out, err := s.lib.PaddingEdgeSetOptionalFloat64(inner, edges.toBind(), &l)
		if err != nil {
			return nil, fmt.Errorf("swiftui: PaddingEdges: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// PaddingInsets adds per-edge padding to v using insets.
func (v View) PaddingInsets(insets EdgeInsets) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Padding(inner, insets.toBind())
		if err != nil {
			return nil, fmt.Errorf("swiftui: PaddingInsets: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Font sets the default font for text inside v.
func (v View) Font(f Font) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sf, err := f.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Font: %w", err)
		}
		out, err := s.lib.FontFont(inner, sf)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Font: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// FrameOptions configures [View.Frame]. Zero dimensions are unconstrained;
// [math.Inf](1) on MaxWidth or MaxHeight expands to fill available space.
// Negative dimensions return an error during materialization.
type FrameOptions struct {
	Width, Height        float64
	MinWidth, MaxWidth   float64
	MinHeight, MaxHeight float64
	Alignment            Alignment
}

func frameDim(name string, v float64) (*float64, error) {
	if v < 0 {
		return nil, fmt.Errorf("swiftui: %s: negative dimension %g", name, v)
	}
	if v > 0 {
		c := v
		return &c, nil
	}
	return nil, nil
}

// Frame constrains v according to opts. Zero dimensions are unconstrained;
// [math.Inf](1) on MaxWidth or MaxHeight expands to fill available space.
func (v View) Frame(opts FrameOptions) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		w, err := frameDim("Frame", opts.Width)
		if err != nil {
			return nil, err
		}
		h, err := frameDim("Frame", opts.Height)
		if err != nil {
			return nil, err
		}
		minW, err := frameDim("Frame", opts.MinWidth)
		if err != nil {
			return nil, err
		}
		maxW, err := frameDim("Frame", opts.MaxWidth)
		if err != nil {
			return nil, err
		}
		minH, err := frameDim("Frame", opts.MinHeight)
		if err != nil {
			return nil, err
		}
		maxH, err := frameDim("Frame", opts.MaxHeight)
		if err != nil {
			return nil, err
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sa, err := opts.Alignment.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Frame: %w", err)
		}
		if minW != nil || maxW != nil || minH != nil || maxH != nil {
			if w != nil && minW == nil && maxW == nil {
				minW, maxW = w, w
			}
			if h != nil && minH == nil && maxH == nil {
				minH, maxH = h, h
			}
			out, err := s.lib.FrameMinWidth(inner, minW, w, maxW, minH, h, maxH, sa)
			if err != nil {
				return nil, fmt.Errorf("swiftui: Frame: %w", err)
			}
			s.Track(out)
			return out, nil
		}
		out, err := s.lib.FrameWidth(inner, w, h, sa)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Frame: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// AnimationValue applies anim to v whenever value changes.
// Any Go comparable type T is accepted and boxed into a Swift Equatable value.
func (v View) AnimationValue[T comparable](anim Animation, value T) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sa, err := anim.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: AnimationValue: %w", err)
		}
		eqVal, err := materializeComparable(s, value)
		if err != nil {
			return nil, fmt.Errorf("swiftui: AnimationValue: %w", err)
		}
		out, err := s.lib.AnimationValue(inner, sa, eqVal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: AnimationValue: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ID binds v's identity to key. Changing key resets SwiftUI state for v.
// Any Go comparable type K is accepted and boxed into a Swift Hashable value.
func (v View) ID[K comparable](key K) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		idVal, err := materializeComparable(s, key)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ID: %w", err)
		}
		out, err := s.lib.ID(inner, idVal)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ID: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnAppear attaches an action to perform when v appears.
func (v View) OnAppear(action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func() {}
		}
		out, err := s.lib.OnAppear(inner, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnAppear: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// FrameSize constrains v to fixed width and height points centered within the
// frame.
func (v View) FrameSize(width, height float64) View {
	return v.Frame(FrameOptions{Width: width, Height: height})
}

// FrameWidth constrains v to a fixed width in points.
func (v View) FrameWidth(w float64) View {
	return v.Frame(FrameOptions{Width: w})
}

// FrameHeight constrains v to a fixed height in points.
func (v View) FrameHeight(h float64) View {
	return v.Frame(FrameOptions{Height: h})
}

// FillWidth expands v to fill all available horizontal space, centered.
func (v View) FillWidth() View {
	return v.Frame(FrameOptions{MaxWidth: math.Inf(1)})
}

// FillWidthAligned expands v to fill all available horizontal space with the
// given alignment.
func (v View) FillWidthAligned(align Alignment) View {
	return v.Frame(FrameOptions{MaxWidth: math.Inf(1), Alignment: align})
}

// FillHeight expands v to fill all available vertical space, centered.
func (v View) FillHeight() View {
	return v.Frame(FrameOptions{MaxHeight: math.Inf(1)})
}

// FillSize expands v to fill all available horizontal and vertical space,
// centered.
func (v View) FillSize() View {
	return v.Frame(FrameOptions{MaxWidth: math.Inf(1), MaxHeight: math.Inf(1)})
}

// Background layers bg behind v centered with [AlignCenter].
func (v View) Background(bg Viewable) View {
	return v.BackgroundAligned(bg, AlignCenter)
}

// BackgroundAligned layers bg behind v using align.
func (v View) BackgroundAligned(bg Viewable, align Alignment) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var bv View
		if bg != nil {
			bv = bg.view()
		}
		mb, err := bv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Background: %w", err)
		}
		sa, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Background alignment: %w", err)
		}
		out, err := s.lib.BackgroundAlignmentContent(inner, sa, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: mb})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Background: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// BackgroundColor fills the background of v with c.
func (v View) BackgroundColor(c Color) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sc, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: BackgroundColor: %w", err)
		}
		out, err := s.lib.BackgroundIgnoresSafeAreaEdgesGenericParamEdgeSet(inner, sc, 0)
		if err != nil {
			return nil, fmt.Errorf("swiftui: BackgroundColor: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Overlay layers ov in front of v centered with [AlignCenter].
func (v View) Overlay(ov Viewable) View {
	return v.OverlayAligned(ov, AlignCenter)
}

// OverlayAligned layers ov in front of v using align.
func (v View) OverlayAligned(ov Viewable, align Alignment) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var ovv View
		if ov != nil {
			ovv = ov.view()
		}
		mo, err := ovv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Overlay: %w", err)
		}
		sa, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Overlay alignment: %w", err)
		}
		out, err := s.lib.OverlayAlignmentContent(inner, sa, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: mo})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Overlay: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// CornerRadius clips v to its bounding frame with rounded corners of radius
// points.
func (v View) CornerRadius(radius float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.CornerRadiusDefault(inner, radius)
		if err != nil {
			return nil, fmt.Errorf("swiftui: CornerRadius: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Clipped clips v to its bounding rectangular frame.
func (v View) Clipped() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ClippedDefault(inner)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Clipped: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Border adds a border of color c and line width in points around v.
func (v View) Border(c Color, width float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sc, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Border: %w", err)
		}
		out, err := s.lib.Border(inner, sc, width)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Border: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Disabled controls whether users can interact with v.
func (v View) Disabled(disabled bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Disabled(inner, disabled)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Disabled: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Hidden hides v while preserving its layout footprint.
func (v View) Hidden() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Hidden(inner)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Hidden: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// LabelsHidden hides the labels of controls contained within v.
func (v View) LabelsHidden() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.LabelsHidden(inner)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LabelsHidden: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// AllowsHitTesting configures whether v participates in hit testing.
func (v View) AllowsHitTesting(enabled bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.AllowsHitTesting(inner, enabled)
		if err != nil {
			return nil, fmt.Errorf("swiftui: AllowsHitTesting: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Help attaches a tooltip help string to v.
func (v View) Help(text string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		key := s.lib.LocalizedStringKey().New(text)
		if key == nil {
			return nil, fmt.Errorf("swiftui: Help key: %w", s.valueError())
		}
		s.Track(key)
		out, err := s.lib.Help(inner, key)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Help: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Bold applies or removes bold styling to text inside v.
func (v View) Bold(active bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Bold(inner, active)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Bold: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Italic applies or removes italic styling to text inside v.
func (v View) Italic(active bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Italic(inner, active)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Italic: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Monospaced applies or removes monospaced font styling to text inside v.
func (v View) Monospaced(active bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Monospaced(inner, active)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Monospaced: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// LineLimit sets the maximum number of lines text inside v can occupy.
// A non-positive n removes the line limit.
func (v View) LineLimit(n int) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var limit *int
		if n > 0 {
			l := n
			limit = &l
		}
		out, err := s.lib.LineLimit(inner, limit)
		if err != nil {
			return nil, fmt.Errorf("swiftui: LineLimit: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// FixedSize fixes v at its ideal size along the specified axes.
func (v View) FixedSize(horizontal, vertical bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.FixedSize(inner, horizontal, vertical)
		if err != nil {
			return nil, fmt.Errorf("swiftui: FixedSize: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Offset shifts v by (x, y) points without changing its layout dimensions.
func (v View) Offset(x, y float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OffsetX(inner, x, y)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Offset: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ScaleEffect scales v uniformly around its center by scale.
func (v View) ScaleEffect(scale float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ScaleEffectAnchorFloat64UnitPoint(inner, scale, swiftuibind.UnitPoint{X: 0.5, Y: 0.5})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScaleEffect: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// RotationEffect rotates v around its center by radians.
func (v View) RotationEffect(radians float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.RotationEffect(inner, swiftuibind.Angle{Radians: radians}, swiftuibind.UnitPoint{X: 0.5, Y: 0.5})
		if err != nil {
			return nil, fmt.Errorf("swiftui: RotationEffect: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Shadow adds a drop shadow with color c, blur radius, and (x, y) offset to v.
func (v View) Shadow(c Color, radius, x, y float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		sc, err := c.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Shadow: %w", err)
		}
		out, err := s.lib.Shadow(inner, sc, radius, x, y)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Shadow: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Blur applies a Gaussian blur of radius points to v.
func (v View) Blur(radius float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.BlurDefault(inner, radius)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Blur: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ZIndex controls the display order of overlapping views.
func (v View) ZIndex(z float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ZIndex(inner, z)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ZIndex: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ColorScheme sets the preferred SwiftUI color scheme (light or dark) for v.
func (v View) ColorScheme(scheme ColorScheme) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ColorSchemeColorScheme(inner, scheme.toBind())
		if err != nil {
			return nil, fmt.Errorf("swiftui: ColorScheme: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// OnLongPressGesture adds a long-press gesture recognizer to v.
func (v View) OnLongPressGesture(minDuration, maxDistance float64, pressing func(bool), action func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		fn := action
		if fn == nil {
			fn = func() {}
		}
		pressFn := pressing
		if pressFn == nil {
			pressFn = func(bool) {}
		}
		out, err := s.lib.OnLongPressGesture(inner, minDuration, maxDistance, pressFn, fn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnLongPressGesture: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
