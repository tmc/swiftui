//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// LazyVStack arranges children in a native vertical SwiftUI lazy stack.
func LazyVStack(children ...Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, err
		}
		alignment, err := HorizontalCenter.materialize(s)
		if err != nil {
			return nil, err
		}
		pins := s.lib.PinnedScrollableViews().NewRawValue(0)
		if pins == nil {
			return nil, s.lib.Err()
		}
		defer pins.Close()
		stack, err := s.lib.LazyVStack().NewAlignmentSpacingPinnedViewsContent(
			alignment, nil, pins, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content},
		)
		if err != nil {
			return nil, err
		}
		s.Track(stack)
		return stack, nil
	}}
}

// LazyHStack arranges children in a native horizontal SwiftUI lazy stack.
func LazyHStack(children ...Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, err
		}
		alignment, err := VerticalCenter.materialize(s)
		if err != nil {
			return nil, err
		}
		pins := s.lib.PinnedScrollableViews().NewRawValue(0)
		if pins == nil {
			return nil, s.lib.Err()
		}
		defer pins.Close()
		stack, err := s.lib.LazyHStack().NewAlignmentSpacingPinnedViewsContent(
			alignment, nil, pins, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content},
		)
		if err != nil {
			return nil, err
		}
		s.Track(stack)
		return stack, nil
	}}
}

// GridItemKind identifies a requested grid track sizing strategy.
type GridItemKind int

const (
	GridItemFixed GridItemKind = iota
	GridItemFlexible
	GridItemAdaptive
)

// GridItem describes a grid track. LazyVGrid and LazyHGrid use the track
// count and size each cell according to its own content.
type GridItem struct {
	Kind    GridItemKind
	Size    float64
	Maximum float64
}

// FixedGridItem describes a fixed-width or fixed-height track.
func FixedGridItem(size float64) GridItem {
	return GridItem{Kind: GridItemFixed, Size: size, Maximum: size}
}

// FlexibleGridItem describes a flexible track.
func FlexibleGridItem(minimum, maximum float64) GridItem {
	return GridItem{Kind: GridItemFlexible, Size: minimum, Maximum: maximum}
}

// AdaptiveGridItem describes an adaptive track.
func AdaptiveGridItem(minimum, maximum float64) GridItem {
	return GridItem{Kind: GridItemAdaptive, Size: minimum, Maximum: maximum}
}

// LazyVGrid groups children into rows with len(columns) cells per row.
// An empty column slice uses one column.
func LazyVGrid(columns []GridItem, spacing float64, children ...Viewable) View {
	count := max(1, len(columns))
	var rows []Viewable
	for start := 0; start < len(children); start += count {
		end := min(start+count, len(children))
		rows = append(rows, HStack(children[start:end]...).Spacing(spacing))
	}
	return LazyVStack(rows...)
}

// LazyHGrid groups children into columns with len(rows) cells per column.
// An empty row slice uses one row.
func LazyHGrid(rows []GridItem, spacing float64, children ...Viewable) View {
	count := max(1, len(rows))
	var columns []Viewable
	for start := 0; start < len(children); start += count {
		end := min(start+count, len(children))
		columns = append(columns, VStack(children[start:end]...).Spacing(spacing))
	}
	return LazyHStack(columns...)
}
