//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartSymbol is a stock Swift Charts point symbol.
type ChartSymbol uint8

const (
	ChartSymbolCircle ChartSymbol = iota
	ChartSymbolSquare
	ChartSymbolDiamond
	ChartSymbolTriangle
	ChartSymbolPentagon
	ChartSymbolPlus
	ChartSymbolCross
	ChartSymbolAsterisk
)

// ChartSeriesSymbol maps a series name to a stock point symbol.
type ChartSeriesSymbol struct {
	Name   string
	Symbol ChartSymbol
}

// ChartSeriesStyle supplies ordered color and point symbol scales.
type ChartSeriesStyle struct {
	Colors  []ChartSeriesColor
	Symbols []ChartSeriesSymbol
}

// GroupedCategoryIntervalChartWithStyle applies the supplied scales to
// grouped intervals. Symbols apply to the center points of whiskers. Each
// empty scale preserves the corresponding default styling.
func GroupedCategoryIntervalChartWithStyle(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle) ChartView {
	return ChartView{GroupedCategoryIntervalChartWithAnnotations(xLabel, yLabel, seriesLabel, series, style, nil).View()}
}

// GroupedCategoryIntervalChartWithAnnotations adds text to the specified ranges
// and whisker points. It copies the series, scales and annotation options.
func GroupedCategoryIntervalChartWithAnnotations(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle, annotations []ChartIntervalAnnotation) ChartView {
	return ChartView{GroupedCategoryIntervalChartWithOptions(xLabel, yLabel, seriesLabel, series, style, ChartIntervalOptions{Annotations: annotations}).View()}
}

// GroupedCategoryIntervalChartWithOptions styles grouped intervals and adds
// optional annotations and a vertical reference rule.
func GroupedCategoryIntervalChartWithOptions(xLabel, yLabel, seriesLabel string, series []CategoryIntervalSeries, style ChartSeriesStyle, opts ChartIntervalOptions) ChartView {
	colored, symbolized := len(style.Colors) != 0, len(style.Symbols) != 0
	chart := categoryIntervalChart(xLabel, yLabel, seriesLabel, series, true, colored, symbolized, opts)
	if colored {
		chart = withChartSeriesColors(chart, style.Colors)
	}
	if symbolized {
		chart = withChartSeriesSymbols(chart, style.Symbols)
	}
	return ChartView{chart}
}

// ChartSeriesSymbols applies the ordered native symbol scale.
func SeriesSymbols(symbols []ChartSeriesSymbol) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		if len(symbols) == 0 {
			return v
		}
		return withChartSeriesSymbols(v, symbols)
	}
}

func withChartSeriesSymbols(chart swiftui.View, symbols []ChartSeriesSymbol) swiftui.View {
	symbols = slices.Clone(symbols)
	names := make([]string, len(symbols))
	for i, symbol := range symbols {
		names[i] = symbol.Name
	}
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsdomain.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts symbol bindings: %w", err)
		}
		lib := c.SwiftLibrary()
		domain, err := chartCategoryDomain(lib, names)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart symbol series: %w", err)
		}
		defer domain.Close()
		palette, err := chartSeriesSymbols(c, symbols)
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart series symbols: %w", err)
		}
		defer palette.Close()
		root, err := erasedChartView(s, lib, chart)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		out, err := c.ChartSymbolScale(viewcore.SwiftValue{Value: root}, viewcore.SwiftValue{Value: domain}, viewcore.SwiftValue{Value: palette})
		if err != nil {
			return nil, fmt.Errorf("swiftui: set chart symbol scale: %w", err)
		}
		defer out.Close()
		result, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("swiftui: chart symbol view: %w", err)
		}
		s.Track(result)
		return viewcore.SwiftValue{Value: result}, nil
	})
}

func basicChartSymbol(c *chartsdomain.Library, symbol ChartSymbol) (*chartsdomain.BasicChartSymbolShape, error) {
	basic := c.BasicChartSymbolShape()
	getters := [...]func() *chartsdomain.BasicChartSymbolShape{
		ChartSymbolCircle:   basic.Circle,
		ChartSymbolSquare:   basic.Square,
		ChartSymbolDiamond:  basic.Diamond,
		ChartSymbolTriangle: basic.Triangle,
		ChartSymbolPentagon: basic.Pentagon,
		ChartSymbolPlus:     basic.Plus,
		ChartSymbolCross:    basic.Cross,
		ChartSymbolAsterisk: basic.Asterisk,
	}
	if int(symbol) >= len(getters) {
		return nil, fmt.Errorf("unknown shape %d", symbol)
	}
	shape := getters[symbol]()
	if shape == nil {
		return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
	}
	return shape, nil
}

func chartSeriesSymbols(c *chartsdomain.Library, symbols []ChartSeriesSymbol) (*swiftgo.Value, error) {
	values := make([]*swiftgo.Value, 0, len(symbols))
	defer func() {
		for _, value := range values {
			_ = value.Close()
		}
	}()
	for i, entry := range symbols {
		shape, err := basicChartSymbol(c, entry.Symbol)
		if err != nil {
			return nil, fmt.Errorf("symbol %d: %w", i, err)
		}
		erased := c.AnyChartSymbolShape().New(shape)
		_ = shape.Close()
		if erased == nil {
			return nil, fmt.Errorf("erase symbol %d: %w", i, errors.Join(c.Err(), swiftgo.ErrClosed))
		}
		values = append(values, erased.SwiftValue())
	}
	return chartValueArray(c.SwiftLibrary(), "6Charts19AnyChartSymbolShapeV", values)
}
