//go:build darwin && arm64 && !chartsfullstock

package swiftui

import (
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
	inner, err := lib.StrokeBorder(swiftValue{bcShape}, lineWidth, true)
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
