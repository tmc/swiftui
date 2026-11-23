//go:build darwin && arm64 && !chartsfullstock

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
	defer circle.Close()
	if circle == nil {
		return swiftValue{}, errors.Join(lib.Err(), swiftgo.ErrClosed)
	}
	inner, err := lib.StrokeBorder(circle, lineWidth, true)
	if err != nil {
		return swiftValue{}, err
	}
	defer inner.Close()
	// Keep the dynamic type returned by the stock overload. The destination
	// library owns its own copy before the temporary source is closed.
	out, err := copySwiftValue(s.lib.SwiftLibrary(), inner.SwiftValue())
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(out)
	return swiftValue{out}, nil
}
