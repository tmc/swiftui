//go:build darwin && arm64

package charts

import (
	"errors"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartXCategories sets the explicit order and scale of a categorical X axis.
func XCategories(categories []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		categories = slices.Clone(categories)
		return withChartTrainingModifier(v, func(c *chartstraining.Library, root viewcore.SwiftValue) (*chartstraining.SwiftOpaqueValue, error) {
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
			return c.ChartXScaleDomainType(root, viewcore.SwiftValue{Value: domain}, scale)
		})
	}
}

// ChartLegendHidden suppresses the native legend.
func LegendHidden() swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return withChartTrainingModifier(v, func(c *chartstraining.Library, root viewcore.SwiftValue) (*chartstraining.SwiftOpaqueValue, error) {
			return c.ChartLegend(root, chartstraining.VisibilityHidden)
		})
	}
}

func withChartTrainingModifier(v swiftui.View, modify func(*chartstraining.Library, viewcore.SwiftValue) (*chartstraining.SwiftOpaqueValue, error)) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartstraining.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		root, err := erasedChartView(s, c.SwiftLibrary(), v)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		out, err := modify(c, viewcore.SwiftValue{Value: root})
		if err != nil {
			return nil, err
		}
		defer out.Close()
		return copySectorView(s, out.SwiftValue())
	})
}
