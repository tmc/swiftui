//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// PlottableValue pairs an axis or legend label with a finite numeric value.
type PlottableValue struct {
	Label string
	Value float64
}

// Value constructs a [PlottableValue] with label and value.
func Value(label string, value float64) PlottableValue {
	return PlottableValue{Label: label, Value: value}
}

type markDimensionKind uint8

const (
	markDimensionAutomatic markDimensionKind = iota
	markDimensionFixed
	markDimensionInset
	markDimensionRatio
)

// MarkDimension specifies a radial or linear mark size for Swift Charts marks.
// The zero value represents an automatic dimension.
type MarkDimension struct {
	kind  markDimensionKind
	value float64
}

// MarkDimensionAutomatic returns Swift Charts' automatic mark dimension.
func MarkDimensionAutomatic() MarkDimension {
	return MarkDimension{kind: markDimensionAutomatic}
}

// MarkDimensionFixed returns a mark dimension with a fixed size in points.
func MarkDimensionFixed(points float64) MarkDimension {
	return MarkDimension{kind: markDimensionFixed, value: points}
}

// MarkDimensionInset returns a mark dimension inset by points.
func MarkDimensionInset(points float64) MarkDimension {
	return MarkDimension{kind: markDimensionInset, value: points}
}

// MarkDimensionRatio returns a mark dimension as a ratio in [0, 1].
func MarkDimensionRatio(ratio float64) MarkDimension {
	return MarkDimension{kind: markDimensionRatio, value: ratio}
}

func (d MarkDimension) materialize(s *viewcore.Scope, c *chartsbind.Library) (*chartsbind.MarkDimension, error) {
	switch d.kind {
	case markDimensionAutomatic:
		out := c.MarkDimension().Automatic()
		if out == nil {
			return nil, errors.Join(c.Err(), swiftgo.ErrClosed)
		}
		s.Track(out)
		return out, nil
	case markDimensionFixed:
		if !finiteChartCoordinate(d.value) || d.value < 0 {
			return nil, fmt.Errorf("charts: fixed mark dimension must be finite and nonnegative")
		}
		out, err := c.MarkDimension().Fixed(d.value)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	case markDimensionInset:
		if !finiteChartCoordinate(d.value) || d.value < 0 {
			return nil, fmt.Errorf("charts: inset mark dimension must be finite and nonnegative")
		}
		out, err := c.MarkDimension().Inset(d.value)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	case markDimensionRatio:
		if !finiteChartCoordinate(d.value) || d.value < 0 || d.value > 1 {
			return nil, fmt.Errorf("charts: ratio mark dimension must be finite and in [0, 1]")
		}
		out, err := c.MarkDimension().Ratio(d.value)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	default:
		return nil, fmt.Errorf("charts: unknown mark dimension kind %d", d.kind)
	}
}

// ChartContent describes a composable Swift Charts mark or modified mark.
// The zero value is empty and ignored by [Chart].
type ChartContent struct {
	build func(s *viewcore.Scope, c *chartsbind.Library) (chartsbind.ChartContent, error)
}

// IsEmpty reports whether c has no chart content.
func (c ChartContent) IsEmpty() bool { return c.build == nil }

// Chart composes one or more [ChartContent] marks into a [ChartView].
// Empty entries are ignored. If no non-empty marks are provided, Chart returns
// an empty view.
func Chart(content ...ChartContent) ChartView {
	items := make([]ChartContent, 0, len(content))
	for _, item := range content {
		if !item.IsEmpty() {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return ChartView{swiftui.Empty()}
	}
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("charts: open Charts: %w", err)
		}
		marks := make([]chartsbind.ChartContent, 0, len(items))
		for i, item := range items {
			mark, err := item.build(s, c)
			if err != nil {
				return nil, fmt.Errorf("charts: mark %d: %w", i, err)
			}
			marks = append(marks, mark)
		}
		return renderChartMarks(s, c, marks)
	})}
}

// SectorMark creates a composable Swift Charts SectorMark with the given angle,
// radial bounds, and angular inset in points. Zero innerRadius or outerRadius
// uses automatic sizing; a zero angularInset leaves the inset unset.
func SectorMark(angle PlottableValue, innerRadius, outerRadius MarkDimension, angularInset float64) ChartContent {
	return ChartContent{build: func(s *viewcore.Scope, c *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(angle.Value) || angle.Value < 0 {
			return nil, fmt.Errorf("charts: SectorMark angle must be finite and nonnegative")
		}
		if !finiteChartCoordinate(angularInset) || angularInset < 0 {
			return nil, fmt.Errorf("charts: SectorMark angularInset must be finite and nonnegative")
		}
		val, err := chartCoordinate(s, c, angle.Label, angle.Value)
		if err != nil {
			return nil, err
		}
		inner, err := innerRadius.materialize(s, c)
		if err != nil {
			return nil, err
		}
		outer, err := outerRadius.materialize(s, c)
		if err != nil {
			return nil, err
		}
		var inset *float64
		if angularInset > 0 {
			v := angularInset
			inset = &v
		}
		mark, err := c.SectorMark().NewAngleInnerRadiusOuterRadiusAngularInset(val, inner, outer, inset)
		if err != nil {
			return nil, fmt.Errorf("charts: SectorMark: %w", err)
		}
		s.Track(mark)
		return mark, nil
	}}
}

// Offset shifts the mark by (x, y) points.
func (c ChartContent) Offset(x, y float64) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(x) || !finiteChartCoordinate(y) {
			return nil, fmt.Errorf("charts: Offset coordinates must be finite")
		}
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		out, err := lib.OffsetXY(base, x, y)
		if err != nil {
			return nil, fmt.Errorf("charts: Offset: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Blur applies a Gaussian blur with radius in points to the mark.
func (c ChartContent) Blur(radius float64) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(radius) || radius < 0 {
			return nil, fmt.Errorf("charts: Blur radius must be finite and nonnegative")
		}
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		out, err := lib.Blur(base, radius)
		if err != nil {
			return nil, fmt.Errorf("charts: Blur: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Opacity sets the transparency of the mark.
func (c ChartContent) Opacity(opacity float64) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(opacity) {
			return nil, fmt.Errorf("charts: Opacity must be finite")
		}
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		out, err := lib.Opacity(base, opacity)
		if err != nil {
			return nil, fmt.Errorf("charts: Opacity: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ZIndex controls the display order of overlapping marks.
func (c ChartContent) ZIndex(value float64) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(value) {
			return nil, fmt.Errorf("charts: ZIndex must be finite")
		}
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		out, err := lib.ZIndex(base, value)
		if err != nil {
			return nil, fmt.Errorf("charts: ZIndex: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// Shadow adds a drop shadow to the mark.
func (c ChartContent) Shadow(shadow ChartMarkShadow) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		if !finiteChartCoordinate(shadow.Radius) || shadow.Radius < 0 ||
			!finiteChartCoordinate(shadow.X) || !finiteChartCoordinate(shadow.Y) {
			return nil, fmt.Errorf("charts: Shadow dimensions must be finite and radius nonnegative")
		}
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		out, err := chartSectorShadow(s, lib, base, shadow)
		if err != nil {
			return nil, fmt.Errorf("charts: Shadow: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ForegroundStyleBy assigns the mark to a categorical foreground style series.
func (c ChartContent) ForegroundStyleBy(label, category string) ChartContent {
	if c.IsEmpty() {
		return c
	}
	return ChartContent{build: func(s *viewcore.Scope, lib *chartsbind.Library) (chartsbind.ChartContent, error) {
		base, err := c.build(s, lib)
		if err != nil {
			return nil, err
		}
		group, err := chartCoordinate(s, lib, label, category)
		if err != nil {
			return nil, err
		}
		out, err := lib.ForegroundStyleBy(base, group)
		if err != nil {
			return nil, fmt.Errorf("charts: ForegroundStyleBy: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
