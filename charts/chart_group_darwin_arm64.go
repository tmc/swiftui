//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartspair"
)

// packChartContent combines fixed mark groups without a nested ForEach closure.
func packChartContent(s *viewcore.Scope, c *chartsbind.Library, marks ...chartsbind.ChartContent) (viewcore.SwiftValue, error) {
	if len(marks) == 0 {
		return viewcore.SwiftValue{}, fmt.Errorf("swiftui: empty fixed chart group")
	}
	builder := chartspair.Default()
	if err := builder.Err(); err != nil {
		return viewcore.SwiftValue{}, err
	}
	lib := builder.SwiftLibrary()
	left, err := viewcore.CopySwiftValue(lib, marks[0].SwiftValue())
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	defer func() { _ = left.Close() }()
	for _, mark := range marks[1:] {
		right, err := viewcore.CopySwiftValue(lib, mark.SwiftValue())
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		pair, err := builder.BuildChartContentPair(viewcore.SwiftValue{Value: left}, viewcore.SwiftValue{Value: right})
		_ = right.Close()
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		_ = left.Close()
		left = pair.SwiftValue()
	}
	result, err := viewcore.CopySwiftValue(c.SwiftLibrary(), left)
	if err != nil {
		return viewcore.SwiftValue{}, err
	}
	s.Track(result)
	return viewcore.SwiftValue{Value: result}, nil
}
