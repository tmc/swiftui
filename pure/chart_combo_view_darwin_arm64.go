//go:build darwin && arm64

package pure

import (
	"errors"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/chartstraining"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// ChartXCategories sets the explicit order and scale of a categorical X axis.
func (v View) ChartXCategories(categories []string) View {
	categories = slices.Clone(categories)
	return v.withChartTrainingModifier(func(c *chartstraining.Library, root swiftValue) (*chartstraining.SwiftOpaqueValue, error) {
		domain, err := chartCategoryDomain(c.SwiftLibrary(), categories)
		if err != nil {
			return nil, err
		}
		defer domain.Close()
		scale := c.ScaleType().Category()
		defer scale.Close()
		if scale == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		return c.ChartXScaleDomainType(root, swiftValue{domain}, scale)
	})
}

// ChartLegendHidden suppresses the native legend.
func (v View) ChartLegendHidden() View {
	return v.withChartTrainingModifier(func(c *chartstraining.Library, root swiftValue) (*chartstraining.SwiftOpaqueValue, error) {
		return c.ChartLegend(root, chartstraining.VisibilityHidden)
	})
}

func (v View) withChartTrainingModifier(modify func(*chartstraining.Library, swiftValue) (*chartstraining.SwiftOpaqueValue, error)) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		c := chartstraining.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		root, err := erasedChartView(s, c.SwiftLibrary(), v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		out, err := modify(c, swiftValue{root})
		if err != nil {
			return nil, err
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	}}
}
