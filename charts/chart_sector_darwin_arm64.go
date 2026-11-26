//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartSector is a labeled angular value, with an optional overlay annotation.
type ChartSector struct {
	Name       string
	Value      float64
	Color      swiftui.Color
	Annotation *swiftui.View
}

// ChartMarkShadow describes shadow color, blur radius, and offset in points.
type ChartMarkShadow struct {
	Color        swiftui.Color
	Radius, X, Y float64
}

// SectorChartOptions configures the geometry and shadow of a sector chart.
// InnerRadius is relative to the outer radius. AngularInset is in points.
type SectorChartOptions struct {
	InnerRadius, AngularInset, CornerRadius float64
	Shadow                                  *ChartMarkShadow
}

// SectorChart renders labeled angular values with a matching color scale.
// It copies the sectors, annotations and options.
func SectorChart(valueLabel, seriesLabel string, sectors []ChartSector, options SectorChartOptions) ChartView {
	sectors = slices.Clone(sectors)
	colors := make([]ChartSeriesColor, len(sectors))
	for i := range sectors {
		colors[i] = ChartSeriesColor{Name: sectors[i].Name, Color: sectors[i].Color}
		if original := sectors[i].Annotation; original != nil {
			copy := *original
			sectors[i].Annotation = &copy
		}
	}
	if options.Shadow != nil {
		shadow := *options.Shadow
		options.Shadow = &shadow
	}
	if len(sectors) == 0 {
		return ChartView{swiftui.Empty()}
	}
	chart := viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if !finiteChartCoordinate(options.InnerRadius) || options.InnerRadius < 0 || options.InnerRadius > 1 ||
			!finiteChartCoordinate(options.AngularInset) || !finiteChartCoordinate(options.CornerRadius) {
			return nil, fmt.Errorf("swiftui: invalid sector chart dimensions")
		}
		chart := chartsbind.Default()
		if err := chart.Err(); err != nil {
			return nil, err
		}
		sector := chartssector.Default()
		if err := sector.Err(); err != nil {
			return nil, err
		}
		inner, err := sector.MarkDimension().Ratio(options.InnerRadius)
		if err != nil {
			return nil, err
		}
		s.Track(inner)
		outer := sector.MarkDimension().Automatic()
		if outer == nil {
			return nil, errors.Join(sector.Err(), swiftgo.ErrClosed)
		}
		s.Track(outer)
		exemplar, err := viewcore.MaterializeComparable(s, float64(0))
		if err != nil {
			return nil, err
		}
		typedExemplar, err := viewcore.CopySwiftValue(sector.SwiftLibrary(), exemplar.Value)
		if err != nil {
			return nil, err
		}
		defer typedExemplar.Close()
		marks := make([]chartsbind.ChartContent, 0, len(sectors))
		for i, item := range sectors {
			mark, err := sectorMark(s, chart, sector, valueLabel, seriesLabel, item, options, inner, outer, viewcore.SwiftValue{Value: typedExemplar})
			if err != nil {
				return nil, fmt.Errorf("swiftui: sector %d: %w", i, err)
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, chart, marks)
	})
	return ChartView{withChartSeriesColors(chart, colors)}
}

func sectorMark(s *viewcore.Scope, c *chartsbind.Library, sector *chartssector.Library, valueLabel, seriesLabel string, item ChartSector, options SectorChartOptions, inner, outer *chartssector.MarkDimension, exemplar viewcore.SwiftValue) (chartsbind.ChartContent, error) {
	if !finiteChartCoordinate(item.Value) || item.Value < 0 {
		return nil, fmt.Errorf("angle must be finite and nonnegative")
	}
	angle, err := chartCoordinate(s, c, valueLabel, item.Value)
	if err != nil {
		return nil, err
	}
	raw, err := viewcore.CopySwiftValue(sector.SwiftLibrary(), angle.SwiftValue())
	if err != nil {
		return nil, err
	}
	typed, err := sector.PlottableValue().AdoptSwiftValue(raw, exemplar)
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	defer typed.Close()
	mark, err := sector.SectorMark().NewAngleInnerRadiusOuterRadiusAngularInset(typed, inner, outer, &options.AngularInset)
	if err != nil {
		return nil, err
	}
	defer mark.Close()
	initial, err := viewcore.CopySwiftValue(c.SwiftLibrary(), mark.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer initial.Close()
	group, err := chartCoordinate(s, c, seriesLabel, item.Name)
	if err != nil {
		return nil, err
	}
	styled, err := c.ForegroundStyleBy(viewcore.SwiftValue{Value: initial}, group)
	if err != nil {
		return nil, err
	}
	s.Track(styled)
	var result chartsbind.ChartContent = styled
	if options.CornerRadius != 0 {
		rounded, err := roundedSectorMark(sector, c, result, options.CornerRadius)
		if err != nil {
			return nil, err
		}
		s.Track(rounded)
		result = viewcore.SwiftValue{Value: rounded}
	}
	if shadow := options.Shadow; shadow != nil {
		cast, err := chartSectorShadow(s, c, result, *shadow)
		if err != nil {
			return nil, err
		}
		s.Track(cast)
		result = cast
	}
	if item.Annotation != nil {
		return annotateChartMark(s, c, result, AnnotationOverlay, *item.Annotation, false)
	}
	return result, nil
}

func roundedSectorMark(sector *chartssector.Library, c *chartsbind.Library, mark chartsbind.ChartContent, radius float64) (*swiftgo.Value, error) {
	base, err := viewcore.CopySwiftValue(sector.SwiftLibrary(), mark.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer base.Close()
	rounded, err := sector.CornerRadius(viewcore.SwiftValue{Value: base}, radius, chartssector.RoundedCornerStyleContinuous)
	if err != nil {
		return nil, err
	}
	defer rounded.Close()
	return viewcore.CopySwiftValue(c.SwiftLibrary(), rounded.SwiftValue())
}

func chartSectorShadow(s *viewcore.Scope, c *chartsbind.Library, mark chartsbind.ChartContent, shadow ChartMarkShadow) (*chartsbind.SwiftOpaqueValue, error) {
	color, err := viewcore.MaterializeColor(s, shadow.Color)
	if err != nil {
		return nil, err
	}
	raw, err := viewcore.CopySwiftValue(c.SwiftLibrary(), color.SwiftValue())
	if err != nil {
		return nil, err
	}
	value, err := c.Color().AdoptSwiftValue(raw)
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	defer value.Close()
	return c.Shadow(mark, value, shadow.Radius, shadow.X, shadow.Y)
}
