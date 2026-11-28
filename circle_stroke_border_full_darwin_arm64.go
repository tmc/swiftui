//go:build darwin && arm64 && chartsfullstock

package swiftui

import (
	"errors"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/bordercompose"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func makeShapeStrokeBorder(s *Scope, shape swiftuibind.Shape, lineWidth float64) (swiftValue, error) {
	lib := bordercompose.Default()
	if err := lib.Err(); err != nil {
		return swiftValue{}, err
	}
	bcShape, err := copySwiftValue(lib.SwiftLibrary(), shape.SwiftValue())
	if err != nil {
		return swiftValue{}, err
	}
	defer bcShape.Close()
	empty := lib.EmptyView().New()
	center := lib.Alignment().Center()
	defer empty.Close()
	defer center.Close()
	if empty == nil || center == nil {
		return swiftValue{}, errors.Join(lib.Err(), swiftgo.ErrClosed)
	}
	inner, err := lib.StrokeBorder(swiftValue{bcShape}, lineWidth, true)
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
