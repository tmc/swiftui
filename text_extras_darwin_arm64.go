//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"strings"
	"time"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// TextFieldCallbacks returns a single-line text field that reads and updates
// text, invoking onEditingChanged when editing starts or ends and onCommit
// when the user commits the edit. Nil callbacks are ignored.
func TextFieldCallbacks(title string, text Binding[string], onEditingChanged func(bool), onCommit func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextFieldCallbacks title: %w", err)
		}
		b, err := stringInputBinding(s, text)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextFieldCallbacks binding: %w", err)
		}
		editFn := onEditingChanged
		if editFn == nil {
			editFn = func(bool) {}
		}
		commitFn := onCommit
		if commitFn == nil {
			commitFn = func() {}
		}
		view, err := s.lib.TextFieldText().NewTextOnEditingChanged(key, b, editFn, commitFn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextFieldCallbacks: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}

// SecureFieldCallbacks returns a concealed single-line text field that reads
// and updates text and invokes onCommit when the user commits the edit. A nil
// callback is ignored.
func SecureFieldCallbacks(title string, text Binding[string], onCommit func()) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureFieldCallbacks title: %w", err)
		}
		b, err := stringInputBinding(s, text)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureFieldCallbacks binding: %w", err)
		}
		commitFn := onCommit
		if commitFn == nil {
			commitFn = func() {}
		}
		view, err := s.lib.SecureFieldText().NewTextOnCommit(key, b, commitFn)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SecureFieldCallbacks: %w", err)
		}
		s.Track(view)
		return view, nil
	}}
}

// TextEditorOnChange returns a multiline text editor that reads and updates
// text and invokes onChange with each updated value written by SwiftUI. A nil
// callback is ignored.
func TextEditorOnChange(text Binding[string], onChange func(string)) View {
	wrapped := NewBinding(text.Get, func(value string) {
		text.Set(value)
		if onChange != nil {
			onChange(value)
		}
	})
	return TextEditor(wrapped)
}

// Underline applies or removes a solid underline decoration on text in v.
func (v View) Underline(active bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		pattern := s.lib.TextLineStylePattern().Solid()
		if pattern == nil {
			return nil, fmt.Errorf("swiftui: Underline pattern: %w", s.valueError())
		}
		s.Track(pattern)
		out, err := s.lib.UnderlineDefault(inner, active, pattern)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Underline: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Strikethrough applies or removes a solid strikethrough decoration on text in v.
func (v View) Strikethrough(active bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		pattern := s.lib.TextLineStylePattern().Solid()
		if pattern == nil {
			return nil, fmt.Errorf("swiftui: Strikethrough pattern: %w", s.valueError())
		}
		s.Track(pattern)
		out, err := s.lib.StrikethroughDefault(inner, active, pattern)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Strikethrough: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// TruncationMode specifies where text is truncated when it does not fit.
type TruncationMode uint8

const (
	TruncationModeHead TruncationMode = iota
	TruncationModeTail
	TruncationModeMiddle
)

// String returns the Swift case name of m.
func (m TruncationMode) String() string {
	return swiftuibind.TextTruncationMode(m).String()
}

// TruncationMode sets the truncation mode for lines of text in v. An unknown
// mode uses [TruncationModeTail].
func (v View) TruncationMode(mode TruncationMode) View {
	if mode > TruncationModeMiddle {
		mode = TruncationModeTail
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.TruncationMode(inner, swiftuibind.TextTruncationMode(mode))
		if err != nil {
			return nil, fmt.Errorf("swiftui: TruncationMode: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// TextTimerInterval returns a SwiftUI Text view that displays a live timer
// over the closed interval [start, end]. When countsDown is true the timer
// counts down toward end; otherwise it counts up from start. Zero times or
// intervals where end precedes start return an error during materialization.
func TextTimerInterval(start, end time.Time, countsDown bool) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if start.IsZero() || end.IsZero() {
			return nil, fmt.Errorf("swiftui: TextTimerInterval: zero time")
		}
		if end.Before(start) {
			return nil, fmt.Errorf("swiftui: TextTimerInterval: end precedes start")
		}
		lower, err := datePickerEndpoint(s.lib, unixSeconds(start))
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextTimerInterval start: %w", err)
		}
		defer lower.Close()
		upper, err := datePickerEndpoint(s.lib, unixSeconds(end))
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextTimerInterval end: %w", err)
		}
		defer upper.Close()
		span, err := s.lib.ClosedRange().New(lower, upper)
		if err != nil {
			return nil, fmt.Errorf("swiftui: TextTimerInterval range: %w", err)
		}
		typed, err := s.lib.ClosedRangeDate().AdoptSwiftValue(span.SwiftValue())
		if err != nil {
			span.Close()
			return nil, fmt.Errorf("swiftui: TextTimerInterval range: %w", err)
		}
		defer typed.Close()
		tv := s.lib.Text().NewTimerIntervalPauseTimeCountsDownShowsHours(typed, nil, countsDown, true)
		if tv == nil {
			return nil, fmt.Errorf("swiftui: TextTimerInterval: %w", s.valueError())
		}
		s.Track(tv)
		return tv, nil
	}}
}

func unixSeconds(t time.Time) float64 {
	return float64(t.Unix()) + float64(t.Nanosecond())/1e9
}

// ForegroundStyleNamed paints the foreground using a named SwiftUI hierarchical
// style ("primary", "secondary", "tertiary", "quaternary"), a standard SwiftUI
// color name (such as "red", "blue", "green", "accentColor"), or a named color
// from the main bundle.
func (v View) ForegroundStyleNamed(name string) View {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "primary":
		return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV7primaryACvgZ")
	case "secondary":
		return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV9secondaryACvgZ")
	case "tertiary":
		return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV8tertiaryACvgZ")
	case "quaternary":
		return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV10quaternaryACvgZ")
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		color, err := namedSwiftColor(s, name)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ForegroundStyleNamed %q: %w", name, err)
		}
		out, err := s.lib.ForegroundStyle(inner, color)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ForegroundStyleNamed %q: %w", name, err)
		}
		s.Track(out)
		return out, nil
	}}
}

func namedSwiftColor(s *Scope, name string) (*swiftuibind.Color, error) {
	c := s.lib.Color()
	var out *swiftuibind.Color
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "red":
		out = c.Red()
	case "orange":
		out = c.Orange()
	case "yellow":
		out = c.Yellow()
	case "green":
		out = c.Green()
	case "mint":
		out = c.Mint()
	case "teal":
		out = c.Teal()
	case "cyan":
		out = c.Cyan()
	case "blue":
		out = c.Blue()
	case "indigo":
		out = c.Indigo()
	case "purple":
		out = c.Purple()
	case "pink":
		out = c.Pink()
	case "brown":
		out = c.Brown()
	case "white":
		out = c.White()
	case "gray", "grey":
		out = c.Gray()
	case "black":
		out = c.Black()
	case "clear":
		out = c.Clear()
	case "accent", "accentcolor":
		out = c.AccentColor()
	default:
		out = c.NewBundle(name, nil)
	}
	if out == nil {
		return nil, s.valueError()
	}
	s.Track(out)
	return out, nil
}
