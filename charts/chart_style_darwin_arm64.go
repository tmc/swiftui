//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartSeriesColor maps a series name to a SwiftUI color.
type ChartSeriesColor struct {
	Name  string
	Color swiftui.Color
}

// GroupedCategoryIntervalChartWithColors groups and colors marks by series
// name. Colors are supplied in scale order and copied. An empty color slice
// uses the same styling as GroupedCategoryIntervalChart.
func GroupedCategoryIntervalChartWithColors(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, colors []ChartSeriesColor) ChartView {
	return ChartView{GroupedCategoryIntervalChartWithStyle(xLabel, yLabel, seriesLabel, series, ChartSeriesStyle{Colors: colors}).View()}
}

// ChartSeriesColors sets the ordered foreground style scale for chart series.
// It copies colors. An empty slice leaves the view unchanged.
func SeriesColors(colors []ChartSeriesColor) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		if len(colors) == 0 {
			return v
		}
		return withChartSeriesColors(v, colors)
	}
}

// ChartCategoricalSeriesColors applies an explicit categorical foreground scale.
func CategoricalSeriesColors(colors []ChartSeriesColor) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return withChartSeriesColorsType(v, colors, true)
	}
}

func withChartSeriesColors(chart swiftui.View, colors []ChartSeriesColor) swiftui.View {
	return withChartSeriesColorsType(chart, colors, false)
}

func withChartSeriesColorsType(chart swiftui.View, colors []ChartSeriesColor, category bool) swiftui.View {
	colors = slices.Clone(colors)
	names := make([]string, len(colors))
	for i, color := range colors {
		names[i] = color.Name
	}
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsdomain.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts scale bindings: %w", err)
		}
		lib := c.SwiftLibrary()
		domain, err := chartCategoryDomain(lib, names)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart series names: %w", err)
		}
		defer domain.Close()
		palette, err := chartSeriesPalette(s, lib, colors)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart series colors: %w", err)
		}
		defer palette.Close()
		root, err := erasedChartView(s, lib, chart)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		var out *chartsdomain.SwiftOpaqueValue
		if category {
			scale := c.ScaleType().Category()
			if scale == nil {
				return nil, fmt.Errorf("swiftui: categorical foreground scale: %w", errors.Join(c.Err(), swiftgo.ErrClosed))
			}
			defer scale.Close()
			out, err = c.ChartForegroundStyleScale(viewcore.SwiftValue{Value: root}, viewcore.SwiftValue{Value: domain}, viewcore.SwiftValue{Value: palette}, scale)
		} else {
			out, err = c.ChartForegroundStyleScaleDefault(viewcore.SwiftValue{Value: root}, viewcore.SwiftValue{Value: domain}, viewcore.SwiftValue{Value: palette})
		}
		if err != nil {
			return nil, fmt.Errorf("swiftui: set chart foreground style scale: %w", err)
		}
		defer out.Close()
		result, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: styled chart view: %w", err)
		}
		s.Track(result)
		return viewcore.SwiftValue{Value: result}, nil
	})
}

func chartSeriesPalette(s *viewcore.Scope, lib *swiftgo.Library, palette []ChartSeriesColor) (*swiftgo.Value, error) {
	values := make([]*swiftgo.Value, 0, len(palette))
	for i, entry := range palette {
		color, err := viewcore.MaterializeColor(s, entry.Color)
		if err != nil {
			return nil, fmt.Errorf("color %d: %w", i, err)
		}
		values = append(values, color.SwiftValue())
	}
	return chartValueArray(lib, "7SwiftUI5ColorV", values)
}

func chartValueArray(lib *swiftgo.Library, mangled string, values []*swiftgo.Value) (*swiftgo.Value, error) {
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeByMangledName(mangled)
	if err != nil {
		return nil, err
	}
	arrayType, err := rt.TypeByMangledName("Say" + mangled + "G")
	if err != nil {
		return nil, err
	}
	builder, err := lib.ArrayBuilder(mangled)
	if err != nil {
		return nil, err
	}
	layout := typ.Layout()
	if !layout.BitwiseTakable || layout.Stride != builder.Stride() || layout.Size == 0 {
		return nil, fmt.Errorf("cannot move Swift %s elements with layout %+v", typ.Name(), layout)
	}

	// Stage owned copies before allocating the array. Its fill callback
	// must initialize every slot, so perform all fallible copies first.
	elements := make([]*swiftruntime.ManagedValue, 0, len(values))
	defer func() {
		for _, element := range elements {
			_ = element.Destroy()
		}
	}()
	for i, value := range values {
		if value.Type().Pointer() != typ.Pointer() {
			return nil, fmt.Errorf("element %d: unexpected Swift type", i)
		}
		element, err := swiftruntime.NewManagedValue(typ)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
		elements = append(elements, element)
		if err := value.Borrow(element.InitializeCopy); err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
	}
	array, err := builder.Build(len(elements), func(dst unsafe.Pointer) {
		for i, element := range elements {
			target := unsafe.Add(dst, uintptr(i)*layout.Stride)
			copy(unsafe.Slice((*byte)(target), layout.Size), unsafe.Slice((*byte)(element.Pointer()), layout.Size))
			element.Disown()
		}
	})
	if err != nil {
		return nil, err
	}
	defer array.Release()
	return copyChartArray(lib, arrayType, array.Word())
}
