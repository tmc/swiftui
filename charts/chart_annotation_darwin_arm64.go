//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsannotation"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartAnnotationTarget selects the kind of mark to annotate.
type ChartAnnotationTarget uint8

const (
	ChartAnnotationTargetRange ChartAnnotationTarget = iota
	ChartAnnotationTargetWhiskerPoint
)

// ChartAnnotationPlacement selects the attachment edge on the mark.
type ChartAnnotationPlacement uint8

const (
	ChartAnnotationPlacementTrailing ChartAnnotationPlacement = iota
	ChartAnnotationPlacementLeading
)

// ChartIntervalAnnotation adds a centered caption with monospaced digits.
// Series indexes the input series and Index indexes its ranges or whiskers,
// according to Target. OffsetX and OffsetY are in points. FitPlot constrains
// overflow to the plot on both axes.
type ChartIntervalAnnotation struct {
	Series, Index    int
	Target           ChartAnnotationTarget
	Text             string
	Placement        ChartAnnotationPlacement
	OffsetX, OffsetY float64
	FitPlot          bool
}

type chartMarkAnnotation struct {
	mark       int
	annotation ChartIntervalAnnotation
}

func planIntervalAnnotations(series []CategoryIntervalSeries, annotations []ChartIntervalAnnotation) (map[int][]chartMarkAnnotation, error) {
	if len(annotations) == 0 {
		return nil, nil
	}
	plan := make(map[int][]chartMarkAnnotation)
	seen := make(map[[2]int]bool)
	for i, a := range annotations {
		if a.Series < 0 || a.Series >= len(series) {
			return nil, fmt.Errorf("swiftui: chart annotation %d: series %d out of range", i, a.Series)
		}
		row := series[a.Series]
		var count, mark int
		switch a.Target {
		case ChartAnnotationTargetRange:
			count, mark = len(row.Ranges), a.Index
		case ChartAnnotationTargetWhiskerPoint:
			count, mark = len(row.Whiskers), len(row.Ranges)+4*a.Index+3
		default:
			return nil, fmt.Errorf("swiftui: chart annotation %d: unknown target %d", i, a.Target)
		}
		if a.Index < 0 || a.Index >= count {
			return nil, fmt.Errorf("swiftui: chart annotation %d: mark index %d out of range", i, a.Index)
		}
		if a.Placement > ChartAnnotationPlacementLeading {
			return nil, fmt.Errorf("swiftui: chart annotation %d: unknown placement %d", i, a.Placement)
		}
		if !finiteChartCoordinate(a.OffsetX) || !finiteChartCoordinate(a.OffsetY) {
			return nil, fmt.Errorf("swiftui: chart annotation %d: offsets must be finite", i)
		}
		key := [2]int{a.Series, mark}
		if seen[key] {
			return nil, fmt.Errorf("swiftui: chart annotation %d: duplicate mark target", i)
		}
		seen[key] = true
		plan[a.Series] = append(plan[a.Series], chartMarkAnnotation{mark: mark, annotation: a})
	}
	return plan, nil
}

func annotateIntervalMark(s *viewcore.Scope, charts *chartsbind.Library, mark chartsbind.ChartContent, spec ChartIntervalAnnotation) (chartsbind.ChartContent, error) {
	position := AnnotationTrailing
	if spec.Placement == ChartAnnotationPlacementLeading {
		position = AnnotationLeading
	}
	font := swiftui.Text(spec.Text).Font(swiftui.FontCaption2)
	text := viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		v, err := viewcore.MaterializeView(s, font)
		if err != nil {
			return nil, err
		}
		digits, err := s.Lib().MonospacedDigit(v)
		if err != nil {
			return nil, err
		}
		s.Track(digits)
		return digits, nil
	})
	if spec.OffsetX != 0 || spec.OffsetY != 0 {
		text = text.Offset(spec.OffsetX, spec.OffsetY)
	}
	return annotateChartMark(s, charts, mark, position, text, spec.FitPlot)
}

func annotateChartMark(s *viewcore.Scope, charts *chartsbind.Library, mark chartsbind.ChartContent, position AnnotationPosition, text swiftui.View, fitPlot bool) (chartsbind.ChartContent, error) {
	return annotateChartMarkAligned(s, charts, mark, position, swiftui.AlignCenter, text, fitPlot)
}

func annotateChartMarkAligned(s *viewcore.Scope, charts *chartsbind.Library, mark chartsbind.ChartContent, position AnnotationPosition, alignment swiftui.Alignment, text swiftui.View, fitPlot bool) (chartsbind.ChartContent, error) {
	a := chartsannotation.Default()
	if err := a.Err(); err != nil {
		return nil, fmt.Errorf("open Charts annotation bindings: %w", err)
	}
	erased := charts.AnyChartContent().New(mark)
	if erased == nil {
		return nil, fmt.Errorf("erase annotation mark: %w", errors.Join(charts.Err(), swiftgo.ErrClosed))
	}
	defer erased.Close()
	source, err := viewcore.CopySwiftValue(a.SwiftLibrary(), erased.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer source.Close()

	var edge *chartsannotation.AnnotationPosition
	switch position {
	case AnnotationLeading:
		edge = a.AnnotationPosition().Leading()
	case AnnotationTrailing:
		edge = a.AnnotationPosition().Trailing()
	case AnnotationOverlay:
		edge = a.AnnotationPosition().Overlay()
	case AnnotationTop:
		edge = a.AnnotationPosition().Top()
	case AnnotationTopLeading:
		edge = a.AnnotationPosition().TopLeading()
	case AnnotationTopTrailing:
		edge = a.AnnotationPosition().TopTrailing()
	default:
		return nil, fmt.Errorf("unsupported chart annotation position %d", position)
	}
	if edge == nil {
		return nil, fmt.Errorf("annotation position: %w", errors.Join(a.Err(), swiftgo.ErrClosed))
	}
	defer edge.Close()
	var align *chartsannotation.Alignment
	switch alignment {
	case swiftui.AlignCenter:
		align = a.Alignment().Center()
	case swiftui.AlignLeading:
		align = a.Alignment().Leading()
	case swiftui.AlignTrailing:
		align = a.Alignment().Trailing()
	default:
		return nil, fmt.Errorf("unsupported chart annotation alignment")
	}
	if align == nil {
		return nil, fmt.Errorf("annotation alignment: %w", errors.Join(a.Err(), swiftgo.ErrClosed))
	}
	defer align.Close()

	body, err := erasedChartView(s, a.SwiftLibrary(), text)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	builder := chartsannotation.ValueBuilder[viewcore.SwiftValue]{Fallback: viewcore.SwiftValue{Value: body}}
	var result *chartsannotation.SwiftOpaqueValue
	if fitPlot {
		overflow, err := chartFitPlot(a)
		if err != nil {
			return nil, err
		}
		defer overflow.Close()
		result, err = a.AnnotationPositionAlignmentSpacingOverflowResolution(viewcore.SwiftValue{Value: source}, edge, align, nil, overflow, builder)
		if err != nil {
			return nil, err
		}
	} else {
		result, err = a.AnnotationPositionAlignmentSpacingContent(viewcore.SwiftValue{Value: source}, edge, align, nil, builder)
		if err != nil {
			return nil, err
		}
	}
	defer result.Close()
	value, err := viewcore.CopySwiftValue(charts.SwiftLibrary(), result.SwiftValue())
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return viewcore.SwiftValue{Value: value}, nil
}

func chartFitPlot(a *chartsannotation.Library) (*chartsannotation.AnnotationOverflowResolution, error) {
	plot := a.AnnotationOverflowResolutionBoundary().Plot()
	if plot == nil {
		return nil, fmt.Errorf("annotation plot boundary: %w", errors.Join(a.Err(), swiftgo.ErrClosed))
	}
	defer plot.Close()
	strategy, err := a.AnnotationOverflowResolutionStrategy().FitTo(plot)
	if err != nil {
		return nil, fmt.Errorf("annotation fit strategy: %w", err)
	}
	defer strategy.Close()
	overflow := a.AnnotationOverflowResolution().NewXY(strategy, strategy)
	if overflow == nil {
		return nil, fmt.Errorf("annotation overflow: %w", errors.Join(a.Err(), swiftgo.ErrClosed))
	}
	return overflow, nil
}
