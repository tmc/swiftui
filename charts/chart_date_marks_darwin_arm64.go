//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"
	"time"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// DateMarkKind selects the native mark drawn at a date and numeric value.
type DateMarkKind uint8

const (
	DateAreaMark DateMarkKind = iota
	DateLineMark
	DatePointMark
	// DateHorizontalRuleMark spans the chart at Value and ignores At.
	DateHorizontalRuleMark
)

// DateMarkInterpolation describes interpolation for a date series.
type DateMarkInterpolation uint8

const (
	DateInterpolationDefault DateMarkInterpolation = iota
	DateInterpolationMonotone
	DateInterpolationCardinal
	DateInterpolationCatmullRom
)

// ChartPointSymbol selects a native point shape and a size in square points.
type ChartPointSymbol struct {
	Shape ChartSymbol
	Size  float64
}

// DateChartMark describes one native date mark. A nonnil swiftui.Color overrides
// Series coloring. The optional mark styling is applied in declaration order.
type DateChartMark struct {
	Kind               DateMarkKind
	At                 time.Time
	YLabel             string
	Value              float64
	Series             string
	Color              *swiftui.Color
	Interpolation      DateMarkInterpolation
	InterpolationValue float64
	AlignPlot          bool
	Opacity            *float64
	Blur               float64
	StrokeWidth        float64
	Dash               []float64
	DiamondSize        float64
	PointSymbol        *ChartPointSymbol
	Shadow             *ChartMarkShadow
	ZIndex             float64
	Annotation         *swiftui.View
}

// DateSeriesChart builds mixed date/number native marks in order. It copies the
// marks. Dates are represented at millisecond precision.
func DateSeriesChart(xLabel, seriesLabel string, unit TimeUnit, input []DateChartMark) ChartView {
	marks := slices.Clone(input)
	for i := range marks {
		m := &marks[i]
		m.Dash = slices.Clone(m.Dash)
		if m.Color != nil {
			color := *m.Color
			m.Color = &color
		}
		if m.Opacity != nil {
			opacity := *m.Opacity
			m.Opacity = &opacity
		}
		if m.PointSymbol != nil {
			value := *m.PointSymbol
			m.PointSymbol = &value
		}
		if m.Shadow != nil {
			value := *m.Shadow
			m.Shadow = &value
		}
		if m.Annotation != nil {
			view := *m.Annotation
			m.Annotation = &view
		}
	}
	if len(marks) == 0 {
		return ChartView{swiftui.Empty()}
	}
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		a := chartstraining.Default()
		if err := a.Err(); err != nil {
			return nil, err
		}
		out := make([]chartsbind.ChartContent, 0, len(marks))
		for i, mark := range marks {
			result, err := makeDateChartMark(s, c, a, xLabel, seriesLabel, unit, mark)
			if err != nil {
				return nil, fmt.Errorf("swiftui: date chart mark %d: %w", i, err)
			}
			out = append(out, result)
		}
		return renderChartMarks(s, c, out)
	})}
}

func makeDateChartMark(s *viewcore.Scope, c *chartsbind.Library, a *chartstraining.Library, xLabel, seriesLabel string, unit TimeUnit, spec DateChartMark) (chartsbind.ChartContent, error) {
	if !finiteChartCoordinate(spec.Value) {
		return nil, fmt.Errorf("nonfinite chart coordinate")
	}
	y, err := chartCoordinate(s, c, spec.YLabel, spec.Value)
	if err != nil {
		return nil, err
	}
	if spec.Kind == DateHorizontalRuleMark {
		rule, err := c.RuleMark().NewXStartXEndY(nil, nil, y)
		if err != nil {
			return nil, err
		}
		s.Track(rule)
		return styleDateChartMark(s, c, a, rule, seriesLabel, spec)
	}
	date, err := chartDate(spec.At.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer date.Close()
	xRaw, err := chartDateCoordinate(s, c, xLabel, spec.At.UnixMilli(), unit)
	if err != nil {
		return nil, err
	}
	xExample, err := viewcore.CopySwiftValue(c.SwiftLibrary(), date.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer xExample.Close()
	x, err := c.PlottableValue().AdoptSwiftValue(xRaw, viewcore.SwiftValue{Value: xExample})
	if err != nil {
		return nil, err
	}
	var mark chartsbind.ChartContent
	switch spec.Kind {
	case DateAreaMark:
		number, err := viewcore.MaterializeComparable(s, spec.Value)
		if err != nil {
			return nil, err
		}
		raw, err := makeDateArea(a, xRaw, date.SwiftValue(), y.SwiftValue(), number.Value)
		if err != nil {
			return nil, err
		}
		defer raw.Close()
		copy, err := viewcore.CopySwiftValue(c.SwiftLibrary(), raw.SwiftValue())
		if err != nil {
			return nil, err
		}
		s.Track(copy)
		mark = viewcore.SwiftValue{Value: copy}
	case DateLineMark:
		line, err := c.LineMark().NewXY(x, y)
		if err != nil {
			return nil, err
		}
		s.Track(line)
		mark = line
	case DatePointMark:
		point, err := c.PointMark().NewXY(x, y)
		if err != nil {
			return nil, err
		}
		s.Track(point)
		mark = point
	default:
		return nil, fmt.Errorf("unknown date mark kind %d", spec.Kind)
	}
	return styleDateChartMark(s, c, a, mark, seriesLabel, spec)
}

func makeDateArea(a *chartstraining.Library, x, date, y, number *swiftgo.Value) (*chartstraining.AreaMark, error) {
	lib := a.SwiftLibrary()
	values := [4]*swiftgo.Value{x, date, y, number}
	var copies [4]*swiftgo.Value
	for i, value := range values {
		copy, err := viewcore.CopySwiftValue(lib, value)
		if err != nil {
			return nil, err
		}
		copies[i] = copy
		defer copy.Close()
	}
	ax, err := a.PlottableValue().AdoptSwiftValue(copies[0], viewcore.SwiftValue{Value: copies[1]})
	if err != nil {
		return nil, err
	}
	ay, err := a.PlottableValue().AdoptSwiftValue(copies[2], viewcore.SwiftValue{Value: copies[3]})
	if err != nil {
		return nil, err
	}
	standard := a.MarkStackingMethod().Standard()
	if standard == nil {
		return nil, errors.Join(a.Err(), swiftgo.ErrClosed)
	}
	defer standard.Close()
	return a.AreaMark().NewXYStacking(ax, ay, standard)
}

func styleDateChartMark(s *viewcore.Scope, c *chartsbind.Library, a *chartstraining.Library, mark chartsbind.ChartContent, seriesLabel string, spec DateChartMark) (chartsbind.ChartContent, error) {
	apply := func(result *chartsbind.SwiftOpaqueValue, err error) error {
		if err == nil {
			s.Track(result)
			mark = result
		}
		return err
	}
	if spec.Color != nil {
		color, err := viewcore.MaterializeColor(s, *spec.Color)
		if err != nil {
			return nil, err
		}
		owned, err := viewcore.CopySwiftValue(c.SwiftLibrary(), color.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer owned.Close()
		if err := apply(c.ForegroundStyle(mark, viewcore.SwiftValue{Value: owned})); err != nil {
			return nil, err
		}
	} else if spec.Series != "" {
		group, err := chartCoordinate(s, c, seriesLabel, spec.Series)
		if err != nil {
			return nil, err
		}
		if err := apply(c.ForegroundStyleBy(mark, group)); err != nil {
			return nil, err
		}
	}
	if spec.Interpolation != DateInterpolationDefault {
		method, err := dateChartInterpolation(a, c, spec)
		if err != nil {
			return nil, err
		}
		defer method.Close()
		if err := apply(c.InterpolationMethodInterpolationMethod(mark, method)); err != nil {
			return nil, err
		}
	}
	if spec.AlignPlot {
		if err := apply(c.AlignsMarkStylesWithPlotArea(mark, true)); err != nil {
			return nil, err
		}
	}
	if spec.Opacity != nil {
		if err := apply(c.Opacity(mark, *spec.Opacity)); err != nil {
			return nil, err
		}
	}
	if spec.Blur != 0 {
		if err := apply(c.Blur(mark, spec.Blur)); err != nil {
			return nil, err
		}
	}
	if spec.StrokeWidth != 0 {
		style := s.Lib().StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(spec.StrokeWidth, 0, 0, 10, spec.Dash, 0)
		if style == nil {
			return nil, s.ValueError()
		}
		s.Track(style)
		raw, err := viewcore.CopySwiftValue(c.SwiftLibrary(), style.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer raw.Close()
		stroke, err := c.StrokeStyle().AdoptSwiftValue(raw)
		if err != nil {
			return nil, err
		}
		if err := apply(c.LineStyle(mark, stroke)); err != nil {
			return nil, err
		}
	}
	symbol := spec.PointSymbol
	if symbol == nil && spec.DiamondSize != 0 {
		symbol = &ChartPointSymbol{Shape: ChartSymbolDiamond, Size: spec.DiamondSize}
	}
	if symbol != nil {
		lib := chartsdomain.Default()
		shape, err := basicChartSymbol(lib, symbol.Shape)
		if err != nil {
			return nil, err
		}
		defer shape.Close()
		owned, err := viewcore.CopySwiftValue(c.SwiftLibrary(), shape.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer owned.Close()
		if err := apply(c.Symbol(mark, viewcore.SwiftValue{Value: owned})); err != nil {
			return nil, err
		}
		if err := apply(c.SymbolSize(mark, symbol.Size)); err != nil {
			return nil, err
		}
	}
	if spec.Shadow != nil {
		if err := apply(chartSectorShadow(s, c, mark, *spec.Shadow)); err != nil {
			return nil, err
		}
	}
	if spec.ZIndex != 0 {
		if err := apply(c.ZIndex(mark, spec.ZIndex)); err != nil {
			return nil, err
		}
	}
	if spec.Annotation != nil {
		return annotateChartMarkAligned(s, c, mark, AnnotationTopTrailing, swiftui.AlignTrailing, *spec.Annotation, false)
	}
	return mark, nil
}

func dateChartInterpolation(a *chartstraining.Library, c *chartsbind.Library, spec DateChartMark) (*chartsbind.InterpolationMethod, error) {
	var method *chartstraining.InterpolationMethod
	var err error
	ns := a.InterpolationMethod()
	switch spec.Interpolation {
	case DateInterpolationMonotone:
		method = ns.Monotone()
	case DateInterpolationCardinal:
		method, err = ns.CardinalTension(spec.InterpolationValue)
	case DateInterpolationCatmullRom:
		method, err = ns.CatmullRomAlpha(spec.InterpolationValue)
	default:
		return nil, fmt.Errorf("unknown chart interpolation %d", spec.Interpolation)
	}
	if err != nil {
		return nil, err
	}
	if method == nil {
		return nil, errors.Join(a.Err(), swiftgo.ErrClosed)
	}
	defer method.Close()
	copy, err := viewcore.CopySwiftValue(c.SwiftLibrary(), method.SwiftValue())
	if err != nil {
		return nil, err
	}
	result, err := c.InterpolationMethod().AdoptSwiftValue(copy)
	if err != nil {
		_ = copy.Close()
		return nil, err
	}
	return result, nil
}
