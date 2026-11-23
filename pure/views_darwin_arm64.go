//go:build darwin && arm64

package pure

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo/swiftstring"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Empty returns a View that renders SwiftUI.EmptyView.
func Empty() View {
	return View{build: materializeEmpty}
}

func materializeEmpty(s *Scope) (swiftui.View, error) {
	typ, err := s.lib.EmptyView().SwiftType()
	if err != nil {
		return nil, fmt.Errorf("ui: EmptyView type: %w", err)
	}
	val, err := s.lib.SwiftLibrary().NewValue(typ, func(unsafe.Pointer) error {
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ui: EmptyView: %w", err)
	}
	s.Track(val)
	return swiftValue{val}, nil
}

// Text returns a SwiftUI Text view displaying the verbatim string s.
func Text(text string) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		tv := s.lib.Text().NewVerbatim(text)
		if tv == nil {
			return nil, fmt.Errorf("ui: Text: %w", s.valueError())
		}
		s.Track(tv)
		return tv, nil
	}}
}

// Textf formats according to a format specifier and returns a [Text] view.
func Textf(format string, args ...any) View {
	return Text(fmt.Sprintf(format, args...))
}

// Button returns a SwiftUI Button with a text label and Go tap callback.
// SwiftUI owns the action closure for as long as any copy of the button lives.
func Button(label string, onTap func()) View {
	return ButtonView(Text(label), onTap)
}

// ButtonView returns a SwiftUI Button with an arbitrary label view and tap
// callback.
func ButtonView(label Viewable, onTap func()) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		var lv View
		if label != nil {
			lv = label.view()
		}
		lbl, err := lv.Materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: Button label: %w", err)
		}
		action := onTap
		if action == nil {
			action = func() {}
		}
		btn, err := s.lib.Button().NewActionLabel(action, swiftui.ValueBuilder[swiftui.View]{Fallback: lbl})
		if err != nil {
			return nil, fmt.Errorf("ui: Button: %w", err)
		}
		s.Track(btn)
		return btn, nil
	}}
}

// Divider returns a SwiftUI Divider view.
func Divider() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		d := s.lib.Divider().New()
		if d == nil {
			return nil, fmt.Errorf("ui: Divider: %w", s.valueError())
		}
		s.Track(d)
		return d, nil
	}}
}

// Spacer returns a flexible SwiftUI Spacer view.
func Spacer() View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		sp := s.lib.Spacer().New()
		if sp == nil {
			return nil, fmt.Errorf("ui: Spacer: %w", s.valueError())
		}
		s.Track(sp)
		return sp, nil
	}}
}

// SpacerMinLength returns a SwiftUI Spacer with the specified minimum length.
func SpacerMinLength(minLength float64) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		l := minLength
		sp := s.lib.Spacer().NewMinLength(&l)
		if sp == nil {
			return nil, fmt.Errorf("ui: SpacerMinLength: %w", s.valueError())
		}
		s.Track(sp)
		return sp, nil
	}}
}

// Animation describes a SwiftUI animation curve. The zero value represents
// the default animation.
type Animation struct {
	build func(*Scope) (*swiftui.Animation, error)
}

func (a Animation) materialize(s *Scope) (*swiftui.Animation, error) {
	if a.build == nil {
		out := s.lib.Animation().Default()
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}
	return a.build(s)
}

// Spring returns a spring [Animation] with the given duration (in seconds) and
// bounce factor.
func Spring(duration, bounce float64) Animation {
	return Animation{build: func(s *Scope) (*swiftui.Animation, error) {
		sp := s.lib.Spring().NewDurationBounce(duration, bounce)
		if sp == nil {
			return nil, s.valueError()
		}
		s.Track(sp)
		anim, err := s.lib.Animation().SpringBlendDuration(sp, 0)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// LinearAnimation returns a linear [Animation] of duration seconds.
func LinearAnimation(duration float64) Animation {
	return Animation{build: func(s *Scope) (*swiftui.Animation, error) {
		anim, err := s.lib.Animation().LinearDuration(duration)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// EaseInOutAnimation returns an ease-in-out [Animation] of duration seconds.
func EaseInOutAnimation(duration float64) Animation {
	return Animation{build: func(s *Scope) (*swiftui.Animation, error) {
		anim, err := s.lib.Animation().EaseInOutDuration(duration)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// NoAnimation disables animations when passed to [View.AnimationValue].
func NoAnimation() Animation {
	return Animation{build: func(*Scope) (*swiftui.Animation, error) {
		return nil, nil
	}}
}

// Font describes a SwiftUI font preset or custom font.
type Font struct {
	build func(*Scope) (*swiftui.Font, error)
}

func (f Font) materialize(s *Scope) (*swiftui.Font, error) {
	if f.build == nil {
		out := s.lib.Font().Body()
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}
	return f.build(s)
}

func fontPreset(fn func(swiftui.FontType) *swiftui.Font) Font {
	return Font{build: func(s *Scope) (*swiftui.Font, error) {
		out := fn(s.lib.Font())
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// Standard SwiftUI dynamic text styles.
var (
	FontLargeTitle  = fontPreset(swiftui.FontType.LargeTitle)
	FontTitle       = fontPreset(swiftui.FontType.Title)
	FontTitle2      = fontPreset(swiftui.FontType.Title2)
	FontTitle3      = fontPreset(swiftui.FontType.Title3)
	FontHeadline    = fontPreset(swiftui.FontType.Headline)
	FontSubheadline = fontPreset(swiftui.FontType.Subheadline)
	FontBody        = fontPreset(swiftui.FontType.Body)
	FontCallout     = fontPreset(swiftui.FontType.Callout)
	FontFootnote    = fontPreset(swiftui.FontType.Footnote)
	FontCaption     = fontPreset(swiftui.FontType.Caption)
	FontCaption2    = fontPreset(swiftui.FontType.Caption2)
)

// CustomFont returns a [Font] with the given PostScript/family name and size.
func CustomFont(name string, size float64) Font {
	return Font{build: func(s *Scope) (*swiftui.Font, error) {
		out, err := s.lib.Font().CustomSize(name, size)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

// Color describes a SwiftUI color.
type Color struct {
	build func(*Scope) (*swiftui.Color, error)
}

func (c Color) materialize(s *Scope) (*swiftui.Color, error) {
	if c.build == nil {
		out := s.lib.Color().Primary()
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}
	return c.build(s)
}

func colorPreset(fn func(swiftui.ColorType) *swiftui.Color) Color {
	return Color{build: func(s *Scope) (*swiftui.Color, error) {
		out := fn(s.lib.Color())
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// Standard SwiftUI system colors.
var (
	ColorRed       = colorPreset(swiftui.ColorType.Red)
	ColorOrange    = colorPreset(swiftui.ColorType.Orange)
	ColorYellow    = colorPreset(swiftui.ColorType.Yellow)
	ColorGreen     = colorPreset(swiftui.ColorType.Green)
	ColorMint      = colorPreset(swiftui.ColorType.Mint)
	ColorTeal      = colorPreset(swiftui.ColorType.Teal)
	ColorCyan      = colorPreset(swiftui.ColorType.Cyan)
	ColorBlue      = colorPreset(swiftui.ColorType.Blue)
	ColorIndigo    = colorPreset(swiftui.ColorType.Indigo)
	ColorPurple    = colorPreset(swiftui.ColorType.Purple)
	ColorPink      = colorPreset(swiftui.ColorType.Pink)
	ColorBrown     = colorPreset(swiftui.ColorType.Brown)
	ColorWhite     = colorPreset(swiftui.ColorType.White)
	ColorGray      = colorPreset(swiftui.ColorType.Gray)
	ColorBlack     = colorPreset(swiftui.ColorType.Black)
	ColorClear     = colorPreset(swiftui.ColorType.Clear)
	ColorPrimary   = colorPreset(swiftui.ColorType.Primary)
	ColorSecondary = colorPreset(swiftui.ColorType.Secondary)
	ColorAccent    = colorPreset(swiftui.ColorType.AccentColor)
)

// HorizontalAlignment specifies horizontal alignment inside a [VStack].
type HorizontalAlignment uint8

const (
	HorizontalCenter HorizontalAlignment = iota
	HorizontalLeading
	HorizontalTrailing
)

func (a HorizontalAlignment) materialize(s *Scope) (*swiftui.HorizontalAlignment, error) {
	var out *swiftui.HorizontalAlignment
	switch a {
	case HorizontalLeading:
		out = s.lib.HorizontalAlignment().Leading()
	case HorizontalTrailing:
		out = s.lib.HorizontalAlignment().Trailing()
	default:
		out = s.lib.HorizontalAlignment().Center()
	}
	if out == nil {
		return nil, s.valueError()
	}
	s.Track(out)
	return out, nil
}

// VerticalAlignment specifies vertical alignment inside an [HStack].
type VerticalAlignment uint8

const (
	VerticalCenter VerticalAlignment = iota
	VerticalTop
	VerticalBottom
	VerticalFirstTextBaseline
	VerticalLastTextBaseline
)

func (a VerticalAlignment) materialize(s *Scope) (*swiftui.VerticalAlignment, error) {
	var out *swiftui.VerticalAlignment
	switch a {
	case VerticalTop:
		out = s.lib.VerticalAlignment().Top()
	case VerticalBottom:
		out = s.lib.VerticalAlignment().Bottom()
	case VerticalFirstTextBaseline:
		out = s.lib.VerticalAlignment().FirstTextBaseline()
	case VerticalLastTextBaseline:
		out = s.lib.VerticalAlignment().LastTextBaseline()
	default:
		out = s.lib.VerticalAlignment().Center()
	}
	if out == nil {
		return nil, s.valueError()
	}
	s.Track(out)
	return out, nil
}

// Alignment specifies 2D alignment inside a [ZStack] or [View.Frame].
type Alignment uint8

const (
	AlignCenter Alignment = iota
	AlignLeading
	AlignTrailing
	AlignTop
	AlignBottom
	AlignTopLeading
	AlignTopTrailing
	AlignBottomLeading
	AlignBottomTrailing
)

func (a Alignment) materialize(s *Scope) (*swiftui.Alignment, error) {
	var out *swiftui.Alignment
	switch a {
	case AlignLeading:
		out = s.lib.Alignment().Leading()
	case AlignTrailing:
		out = s.lib.Alignment().Trailing()
	case AlignTop:
		out = s.lib.Alignment().Top()
	case AlignBottom:
		out = s.lib.Alignment().Bottom()
	case AlignTopLeading:
		out = s.lib.Alignment().TopLeading()
	case AlignTopTrailing:
		out = s.lib.Alignment().TopTrailing()
	case AlignBottomLeading:
		out = s.lib.Alignment().BottomLeading()
	case AlignBottomTrailing:
		out = s.lib.Alignment().BottomTrailing()
	default:
		out = s.lib.Alignment().Center()
	}
	if out == nil {
		return nil, s.valueError()
	}
	s.Track(out)
	return out, nil
}

// materializeComparable boxes any Go comparable value into a Swift Hashable
// (and therefore Equatable) runtime value tracked by s.
func materializeComparable(s *Scope, v any) (swiftValue, error) {
	slib := s.lib.SwiftLibrary()
	switch x := v.(type) {
	case swiftui.Hashable:
		return swiftValue{x.SwiftValue()}, nil
	case int:
		return boxSwiftInt(s, int64(x))
	case int64:
		return boxSwiftInt(s, x)
	case int32:
		return boxSwiftInt(s, int64(x))
	case uint:
		return boxSwiftInt(s, int64(x))
	case uint64:
		return boxSwiftInt(s, int64(x))
	case uint32:
		return boxSwiftInt(s, int64(x))
	case bool:
		typ, err := slib.TypeByMangledName("Sb")
		if err != nil {
			return swiftValue{}, err
		}
		val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
			if x {
				*(*byte)(dst) = 1
			} else {
				*(*byte)(dst) = 0
			}
			return nil
		})
		if err != nil {
			return swiftValue{}, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	case float64:
		typ, err := slib.TypeByMangledName("Sd")
		if err != nil {
			return swiftValue{}, err
		}
		val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
			*(*float64)(dst) = x
			return nil
		})
		if err != nil {
			return swiftValue{}, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	case string:
		return boxSwiftString(s, x)
	default:
		return boxSwiftString(s, fmt.Sprintf("%T:%v", v, v))
	}
}

func boxSwiftInt(s *Scope, n int64) (swiftValue, error) {
	slib := s.lib.SwiftLibrary()
	typ, err := slib.TypeByMangledName("Si")
	if err != nil {
		return swiftValue{}, err
	}
	val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*int64)(dst) = n
		return nil
	})
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(val)
	return swiftValue{val}, nil
}

func boxSwiftString(s *Scope, str string) (swiftValue, error) {
	slib := s.lib.SwiftLibrary()
	typ, err := slib.TypeByMangledName("SS")
	if err != nil {
		return swiftValue{}, err
	}
	ss, err := swiftstring.FromUTF8(str)
	if err != nil {
		return swiftValue{}, err
	}
	val, err := slib.NewValue(typ, func(dst unsafe.Pointer) error {
		words := (*[2]uintptr)(dst)
		words[0] = uintptr(ss.CountAndFlags)
		words[1] = ss.Object
		return nil
	})
	if err != nil {
		_ = ss.Release()
		return swiftValue{}, err
	}
	// Ownership of ss's retain count has transferred into val, whose VWT
	// destroy witness releases it when s.Close() runs.
	s.Track(val)
	return swiftValue{val}, nil
}
