//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Empty returns a View that renders SwiftUI.EmptyView.
func Empty() View {
	return View{build: materializeEmpty}
}

func materializeEmpty(s *Scope) (swiftuibind.View, error) {
	typ, err := s.lib.EmptyView().SwiftType()
	if err != nil {
		return nil, fmt.Errorf("swiftui: EmptyView type: %w", err)
	}
	val, err := s.lib.SwiftLibrary().NewValue(typ, func(unsafe.Pointer) error {
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("swiftui: EmptyView: %w", err)
	}
	s.Track(val)
	return swiftValue{val}, nil
}

// Text returns a SwiftUI Text view displaying the verbatim string text.
func Text(text string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		tv := s.lib.Text().NewVerbatim(text)
		if tv == nil {
			return nil, fmt.Errorf("swiftui: Text: %w", s.valueError())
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
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		var lv View
		if label != nil {
			lv = label.view()
		}
		lbl, err := lv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Button label: %w", err)
		}
		action := onTap
		if action == nil {
			action = func() {}
		}
		btn, err := s.lib.Button().NewActionLabel(action, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: lbl})
		if err != nil {
			return nil, fmt.Errorf("swiftui: Button: %w", err)
		}
		s.Track(btn)
		return btn, nil
	}}
}

// Divider returns a SwiftUI Divider view.
func Divider() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		d := s.lib.Divider().New()
		if d == nil {
			return nil, fmt.Errorf("swiftui: Divider: %w", s.valueError())
		}
		s.Track(d)
		return d, nil
	}}
}

// Spacer returns a flexible SwiftUI Spacer view.
func Spacer() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		sp := s.lib.Spacer().New()
		if sp == nil {
			return nil, fmt.Errorf("swiftui: Spacer: %w", s.valueError())
		}
		s.Track(sp)
		return sp, nil
	}}
}

// SpacerMinLength returns a SwiftUI Spacer with the specified minimum length.
func SpacerMinLength(minLength float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		l := minLength
		sp := s.lib.Spacer().NewMinLength(&l)
		if sp == nil {
			return nil, fmt.Errorf("swiftui: SpacerMinLength: %w", s.valueError())
		}
		s.Track(sp)
		return sp, nil
	}}
}

// Animation describes a SwiftUI animation curve. The zero value represents
// the default animation.
type Animation struct {
	build func(*Scope) (*swiftuibind.Animation, error)
}

func (a Animation) materialize(s *Scope) (*swiftuibind.Animation, error) {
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

// SpringAnimation returns a spring [Animation] with the given duration (in
// seconds) and bounce factor.
func SpringAnimation(duration, bounce float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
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
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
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
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		anim, err := s.lib.Animation().EaseInOutDuration(duration)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// EaseInAnimation returns an ease-in [Animation] of duration seconds.
func EaseInAnimation(duration float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		anim, err := s.lib.Animation().EaseInDuration(duration)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// EaseOutAnimation returns an ease-out [Animation] of duration seconds.
func EaseOutAnimation(duration float64) Animation {
	return Animation{build: func(s *Scope) (*swiftuibind.Animation, error) {
		anim, err := s.lib.Animation().EaseOutDuration(duration)
		if err != nil {
			return nil, err
		}
		s.Track(anim)
		return anim, nil
	}}
}

// Font describes a SwiftUI font preset or custom font.
type Font struct {
	build func(*Scope) (*swiftuibind.Font, error)
}

func (f Font) materialize(s *Scope) (*swiftuibind.Font, error) {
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

type fontPresetKind uint8

const (
	fontKindLargeTitle fontPresetKind = iota
	fontKindTitle
	fontKindTitle2
	fontKindTitle3
	fontKindHeadline
	fontKindSubheadline
	fontKindBody
	fontKindCallout
	fontKindFootnote
	fontKindCaption
	fontKindCaption2
)

func fontPreset(kind fontPresetKind) Font {
	return Font{build: func(s *Scope) (*swiftuibind.Font, error) {
		ft := s.lib.Font()
		var out *swiftuibind.Font
		switch kind {
		case fontKindLargeTitle:
			out = ft.LargeTitle()
		case fontKindTitle:
			out = ft.Title()
		case fontKindTitle2:
			out = ft.Title2()
		case fontKindTitle3:
			out = ft.Title3()
		case fontKindHeadline:
			out = ft.Headline()
		case fontKindSubheadline:
			out = ft.Subheadline()
		case fontKindBody:
			out = ft.Body()
		case fontKindCallout:
			out = ft.Callout()
		case fontKindFootnote:
			out = ft.Footnote()
		case fontKindCaption:
			out = ft.Caption()
		case fontKindCaption2:
			out = ft.Caption2()
		}
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// Standard SwiftUI dynamic text styles.
var (
	FontLargeTitle  = fontPreset(fontKindLargeTitle)
	FontTitle       = fontPreset(fontKindTitle)
	FontTitle2      = fontPreset(fontKindTitle2)
	FontTitle3      = fontPreset(fontKindTitle3)
	FontHeadline    = fontPreset(fontKindHeadline)
	FontSubheadline = fontPreset(fontKindSubheadline)
	FontBody        = fontPreset(fontKindBody)
	FontCallout     = fontPreset(fontKindCallout)
	FontFootnote    = fontPreset(fontKindFootnote)
	FontCaption     = fontPreset(fontKindCaption)
	FontCaption2    = fontPreset(fontKindCaption2)
)

// CustomFont returns a [Font] with the given PostScript/family name and size.
func CustomFont(name string, size float64) Font {
	return Font{build: func(s *Scope) (*swiftuibind.Font, error) {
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
	build func(*Scope) (*swiftuibind.Color, error)
}

func (c Color) materialize(s *Scope) (*swiftuibind.Color, error) {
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

type colorPresetKind uint8

const (
	colorKindRed colorPresetKind = iota
	colorKindOrange
	colorKindYellow
	colorKindGreen
	colorKindMint
	colorKindTeal
	colorKindCyan
	colorKindBlue
	colorKindIndigo
	colorKindPurple
	colorKindPink
	colorKindBrown
	colorKindWhite
	colorKindGray
	colorKindBlack
	colorKindClear
	colorKindPrimary
	colorKindSecondary
	colorKindAccent
)

func colorPreset(kind colorPresetKind) Color {
	return Color{build: func(s *Scope) (*swiftuibind.Color, error) {
		ct := s.lib.Color()
		var out *swiftuibind.Color
		switch kind {
		case colorKindRed:
			out = ct.Red()
		case colorKindOrange:
			out = ct.Orange()
		case colorKindYellow:
			out = ct.Yellow()
		case colorKindGreen:
			out = ct.Green()
		case colorKindMint:
			out = ct.Mint()
		case colorKindTeal:
			out = ct.Teal()
		case colorKindCyan:
			out = ct.Cyan()
		case colorKindBlue:
			out = ct.Blue()
		case colorKindIndigo:
			out = ct.Indigo()
		case colorKindPurple:
			out = ct.Purple()
		case colorKindPink:
			out = ct.Pink()
		case colorKindBrown:
			out = ct.Brown()
		case colorKindWhite:
			out = ct.White()
		case colorKindGray:
			out = ct.Gray()
		case colorKindBlack:
			out = ct.Black()
		case colorKindClear:
			out = ct.Clear()
		case colorKindPrimary:
			out = ct.Primary()
		case colorKindSecondary:
			out = ct.Secondary()
		case colorKindAccent:
			out = ct.AccentColor()
		}
		if out == nil {
			return nil, s.valueError()
		}
		s.Track(out)
		return out, nil
	}}
}

// Standard SwiftUI system colors.
var (
	ColorRed       = colorPreset(colorKindRed)
	ColorOrange    = colorPreset(colorKindOrange)
	ColorYellow    = colorPreset(colorKindYellow)
	ColorGreen     = colorPreset(colorKindGreen)
	ColorMint      = colorPreset(colorKindMint)
	ColorTeal      = colorPreset(colorKindTeal)
	ColorCyan      = colorPreset(colorKindCyan)
	ColorBlue      = colorPreset(colorKindBlue)
	ColorIndigo    = colorPreset(colorKindIndigo)
	ColorPurple    = colorPreset(colorKindPurple)
	ColorPink      = colorPreset(colorKindPink)
	ColorBrown     = colorPreset(colorKindBrown)
	ColorWhite     = colorPreset(colorKindWhite)
	ColorGray      = colorPreset(colorKindGray)
	ColorBlack     = colorPreset(colorKindBlack)
	ColorClear     = colorPreset(colorKindClear)
	ColorPrimary   = colorPreset(colorKindPrimary)
	ColorSecondary = colorPreset(colorKindSecondary)
	ColorAccent    = colorPreset(colorKindAccent)
)

// HorizontalAlignment specifies horizontal alignment inside a [VStack].
type HorizontalAlignment uint8

const (
	HorizontalCenter HorizontalAlignment = iota
	HorizontalLeading
	HorizontalTrailing
)

func (a HorizontalAlignment) materialize(s *Scope) (*swiftuibind.HorizontalAlignment, error) {
	var out *swiftuibind.HorizontalAlignment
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

func (a VerticalAlignment) materialize(s *Scope) (*swiftuibind.VerticalAlignment, error) {
	var out *swiftuibind.VerticalAlignment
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

func (a Alignment) materialize(s *Scope) (*swiftuibind.Alignment, error) {
	var out *swiftuibind.Alignment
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
	case swiftuibind.Hashable:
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
