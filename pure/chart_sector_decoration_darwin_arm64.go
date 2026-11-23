//go:build darwin && arm64

package pure

import (
	"errors"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/pure/internal/chartssector"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// BackgroundRoundedRect draws a continuous rounded rectangle behind v.
func (v View) BackgroundRoundedRect(color Color, radius float64) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		root, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		fill, err := color.materialize(s)
		if err != nil {
			return nil, err
		}
		shape := s.lib.RoundedRectangle().NewCornerRadius(radius, swiftui.RoundedCornerStyleContinuous)
		if shape == nil {
			return nil, s.valueError()
		}
		s.Track(shape)
		out, err := s.lib.BackgroundInFillStyleGenericParamGenericParamFillStyle(root, fill, shape, swiftui.FillStyle{IsAntialiased: true})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

// SecondaryForegroundStyle applies the environment's secondary foreground
// style. This follows the current foreground hierarchy.
func (v View) SecondaryForegroundStyle() View {
	return v.hierarchicalForegroundStyle(chartssector.HierarchicalShapeStyleType.Secondary)
}

// TertiaryForegroundStyle applies the environment's tertiary foreground style.
func (v View) TertiaryForegroundStyle() View {
	return v.hierarchicalForegroundStyle(chartssector.HierarchicalShapeStyleType.Tertiary)
}

func (v View) hierarchicalForegroundStyle(makeStyle func(chartssector.HierarchicalShapeStyleType) *chartssector.HierarchicalShapeStyle) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		root, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		c := chartssector.Default()
		style := makeStyle(c.HierarchicalShapeStyle())
		if style == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		defer style.Close()
		copy, err := copyChartValue(s.lib.SwiftLibrary(), style.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer copy.Close()
		out, err := s.lib.ForegroundStyle(root, swiftValue{copy})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}
