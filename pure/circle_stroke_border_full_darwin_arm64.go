//go:build darwin && arm64 && chartsfullstock

package pure

import (
	"errors"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/bordercompose"
)

func makeCircleStrokeBorder(s *Scope, lineWidth float64) (swiftValue, error) {
	lib := bordercompose.Default()
	if err := lib.Err(); err != nil {
		return swiftValue{}, err
	}
	circle := lib.Circle().New()
	empty := lib.EmptyView().New()
	center := lib.Alignment().Center()
	defer circle.Close()
	defer empty.Close()
	defer center.Close()
	if circle == nil || empty == nil || center == nil {
		return swiftValue{}, errors.Join(lib.Err(), swiftgo.ErrClosed)
	}
	inner, err := lib.StrokeBorder(circle, lineWidth, true)
	if err != nil {
		return swiftValue{}, err
	}
	defer inner.Close()
	background, err := lib.BackgroundModifier().New(empty, center)
	if err != nil {
		return swiftValue{}, err
	}
	defer background.Close()
	view, err := lib.ModifiedContent().New(inner, background)
	if err != nil {
		return swiftValue{}, err
	}
	defer view.Close()
	border, err := lib.ExactStrokeBorder().NewFromStoredFields(view.SwiftValue())
	if err != nil {
		return swiftValue{}, err
	}
	defer border.Close()
	out, err := copySwiftValue(s.lib.SwiftLibrary(), border.SwiftValue())
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(out)
	return swiftValue{out}, nil
}
