//go:build darwin && arm64

package pure

import (
	"errors"

	"github.com/tmc/swiftgo"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
	"github.com/tmc/swiftui/pure/internal/swiftuisegmented"
)

// SegmentedPicker presents the choices as a native segmented control.
func SegmentedPicker[T comparable](title string, selection Binding[T], options ...Viewable) View {
	picker := Picker(title, selection, options...)
	return View{build: func(s *Scope) (swiftui.View, error) {
		library := swiftuisegmented.Default()
		style := library.SegmentedPickerStyle().New()
		defer style.Close()
		if style == nil {
			return nil, errors.Join(library.Err(), swiftgo.ErrClosed)
		}
		value, err := copyChartValue(s.lib.SwiftLibrary(), style.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer value.Close()
		view, err := picker.Materialize(s)
		if err != nil {
			return nil, err
		}
		styled, err := s.lib.PickerStyle(view, swiftValue{value})
		if err != nil {
			return nil, err
		}
		s.Track(styled)
		return styled, nil
	}}
}
