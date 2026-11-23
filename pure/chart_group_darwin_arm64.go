//go:build darwin && arm64

package pure

import (
	"fmt"

	"github.com/tmc/swiftui/pure/internal/chartsbind"
	"github.com/tmc/swiftui/pure/internal/chartspair"
)

// packChartContent combines fixed mark groups without a nested ForEach closure.
func packChartContent(s *Scope, c *chartsbind.Library, marks ...chartsbind.ChartContent) (swiftValue, error) {
	if len(marks) == 0 {
		return swiftValue{}, fmt.Errorf("ui: empty fixed chart group")
	}
	builder := chartspair.Default()
	if err := builder.Err(); err != nil {
		return swiftValue{}, err
	}
	lib := builder.SwiftLibrary()
	left, err := copyChartValue(lib, marks[0].SwiftValue())
	if err != nil {
		return swiftValue{}, err
	}
	defer func() { _ = left.Close() }()
	for _, mark := range marks[1:] {
		right, err := copyChartValue(lib, mark.SwiftValue())
		if err != nil {
			return swiftValue{}, err
		}
		pair, err := builder.BuildChartContentPair(swiftValue{left}, swiftValue{right})
		_ = right.Close()
		if err != nil {
			return swiftValue{}, err
		}
		_ = left.Close()
		left = pair.SwiftValue()
	}
	result, err := copyChartValue(c.SwiftLibrary(), left)
	if err != nil {
		return swiftValue{}, err
	}
	s.Track(result)
	return swiftValue{result}, nil
}
