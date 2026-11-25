//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"iter"
	"unsafe"

	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

const maxFlatTupleChildren = 10

// VStackView is a vertical stack builder that embeds [View] so both stack
// configuration ([VStackView.Alignment], [VStackView.Spacing]) and standard
// [View] modifiers chain seamlessly.
type VStackView struct {
	View
	align    HorizontalAlignment
	spacing  *float64
	children []Viewable
}

// VStack arranges children vertically, preserving each child's concrete Swift
// runtime type inside a heterogeneous SwiftUI.TupleView. Zero views are skipped.
func VStack(children ...Viewable) VStackView {
	v := VStackView{
		align:    HorizontalCenter,
		children: children,
	}
	v.View = v.buildView()
	return v
}

// Alignment sets the horizontal alignment of children in v.
func (v VStackView) Alignment(a HorizontalAlignment) VStackView {
	v.align = a
	v.View = v.buildView()
	return v
}

// Spacing sets the vertical spacing in points between adjacent children in v.
func (v VStackView) Spacing(pts float64) VStackView {
	sp := pts
	v.spacing = &sp
	v.View = v.buildView()
	return v
}

func (v VStackView) buildView() View {
	align := v.align
	spacing := v.spacing
	children := v.children
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: VStack: %w", err)
		}
		ha, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: VStack alignment: %w", err)
		}
		stack, err := s.lib.VStack().NewAlignmentSpacingContent(ha, spacing, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: VStack: %w", err)
		}
		s.Track(stack)
		return stack, nil
	}}
}

// HStackView is a horizontal stack builder that embeds [View].
type HStackView struct {
	View
	align    VerticalAlignment
	spacing  *float64
	children []Viewable
}

// HStack arranges children horizontally, preserving each child's concrete Swift
// runtime type inside a heterogeneous SwiftUI.TupleView. Zero views are skipped.
func HStack(children ...Viewable) HStackView {
	v := HStackView{
		align:    VerticalCenter,
		children: children,
	}
	v.View = v.buildView()
	return v
}

// Alignment sets the vertical alignment of children in v.
func (v HStackView) Alignment(a VerticalAlignment) HStackView {
	v.align = a
	v.View = v.buildView()
	return v
}

// Spacing sets the horizontal spacing in points between adjacent children in v.
func (v HStackView) Spacing(pts float64) HStackView {
	sp := pts
	v.spacing = &sp
	v.View = v.buildView()
	return v
}

func (v HStackView) buildView() View {
	align := v.align
	spacing := v.spacing
	children := v.children
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: HStack: %w", err)
		}
		va, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: HStack alignment: %w", err)
		}
		stack, err := s.lib.HStack().NewAlignmentSpacingContent(va, spacing, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: HStack: %w", err)
		}
		s.Track(stack)
		return stack, nil
	}}
}

// ZStackView is a depth-layered stack builder that embeds [View].
type ZStackView struct {
	View
	align    Alignment
	children []Viewable
}

// ZStack overlays children along the z-axis, preserving each child's concrete
// Swift runtime type inside a heterogeneous SwiftUI.TupleView.
func ZStack(children ...Viewable) ZStackView {
	v := ZStackView{
		align:    AlignCenter,
		children: children,
	}
	v.View = v.buildView()
	return v
}

// Alignment sets the 2D alignment of children in v.
func (v ZStackView) Alignment(a Alignment) ZStackView {
	v.align = a
	v.View = v.buildView()
	return v
}

func (v ZStackView) buildView() View {
	align := v.align
	children := v.children
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ZStack: %w", err)
		}
		al, err := align.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ZStack alignment: %w", err)
		}
		stack, err := s.lib.ZStack().NewAlignmentContent(al, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ZStack: %w", err)
		}
		s.Track(stack)
		return stack, nil
	}}
}

// If selects thenV when cond is true and elseV otherwise.
// Nil Viewables resolve to [Empty].
func If(cond bool, thenV, elseV Viewable) View {
	if cond {
		if thenV == nil {
			return Empty()
		}
		return thenV.view()
	}
	if elseV == nil {
		return Empty()
	}
	return elseV.view()
}

// When returns v when cond is true, or the zero View (skipped by stacks) when
// cond is false.
func When(cond bool, v Viewable) View {
	if !cond || v == nil {
		return View{}
	}
	return v.view()
}

// ForEach builds a concrete TupleView from items by applying fn to each element.
func ForEach[T any](items []T, fn func(T) Viewable) View {
	children := make([]Viewable, 0, len(items))
	for _, item := range items {
		if v := fn(item); v != nil {
			children = append(children, v)
		}
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		return materializeChildren(s, children)
	}}
}

// ForEachSeq builds a concrete TupleView from a Go iterator sequence.
func ForEachSeq[T any](seq iter.Seq[T], fn func(T) Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if seq == nil {
			return materializeEmpty(s)
		}
		var children []Viewable
		for item := range seq {
			if v := fn(item); v != nil {
				children = append(children, v)
			}
		}
		return materializeChildren(s, children)
	}}
}

// ForEachKeyed builds a concrete TupleView from a keyed iterator sequence,
// attaching each element's key via [View.ID].
func ForEachKeyed[K comparable, T any](seq iter.Seq2[K, T], fn func(K, T) Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if seq == nil {
			return materializeEmpty(s)
		}
		var children []Viewable
		for k, item := range seq {
			if v := fn(k, item); v != nil {
				cv := v.view()
				if !cv.IsEmpty() {
					children = append(children, cv.ID(k))
				}
			}
		}
		return materializeChildren(s, children)
	}}
}

// materializeChildren materializes non-empty children into a single concrete
// SwiftUI view: EmptyView for 0, the child itself for 1, or a concrete
// heterogeneous TupleView (balanced in chunks of up to 10) for 2+.
func materializeChildren(s *Scope, children []Viewable) (swiftuibind.View, error) {
	views := make([]swiftuibind.View, 0, len(children))
	for _, c := range children {
		if c == nil {
			continue
		}
		cv := c.view()
		if cv.IsEmpty() {
			continue
		}
		mv, err := cv.materialize(s)
		if err != nil {
			return nil, err
		}
		views = append(views, mv)
	}
	return packTupleViews(s, views)
}

func packTupleViews(s *Scope, views []swiftuibind.View) (swiftuibind.View, error) {
	switch len(views) {
	case 0:
		return materializeEmpty(s)
	case 1:
		return views[0], nil
	}
	if len(views) <= maxFlatTupleChildren {
		return makeConcreteTupleView(s, views)
	}
	// Chunk into groups of maxFlatTupleChildren and recursively pack.
	groups := make([]swiftuibind.View, 0, (len(views)+maxFlatTupleChildren-1)/maxFlatTupleChildren)
	for i := 0; i < len(views); i += maxFlatTupleChildren {
		end := min(i+maxFlatTupleChildren, len(views))
		g, err := packTupleViews(s, views[i:end])
		if err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return packTupleViews(s, groups)
}

func makeConcreteTupleView(s *Scope, views []swiftuibind.View) (swiftuibind.View, error) {
	slib := s.lib.SwiftLibrary()
	rt, err := slib.Runtime()
	if err != nil {
		return nil, err
	}
	elemTypes := make([]swiftruntime.Type, len(views))
	for i, v := range views {
		t, err := v.SwiftType()
		if err != nil {
			return nil, fmt.Errorf("child %d type: %w", i, err)
		}
		elemTypes[i] = t
	}
	tupleType, err := rt.TupleType(elemTypes...)
	if err != nil {
		return nil, fmt.Errorf("tuple metadata: %w", err)
	}
	offsets, err := tupleType.TupleElementOffsets()
	if err != nil {
		return nil, fmt.Errorf("tuple offsets: %w", err)
	}
	payload, err := slib.NewValue(tupleType, func(dst unsafe.Pointer) error {
		for i, v := range views {
			p := unsafe.Add(dst, offsets[i])
			if err := v.SwiftValue().BorrowFor(slib, func(src unsafe.Pointer) error {
				return elemTypes[i].Copy(p, src)
			}); err != nil {
				// Destroy already-initialized elements in reverse order.
				for j := i - 1; j >= 0; j-- {
					err = errors.Join(err, elemTypes[j].Destroy(unsafe.Add(dst, offsets[j])))
				}
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("tuple payload: %w", err)
	}
	s.Track(payload)

	tv, err := s.lib.TupleView().New(swiftValue{payload})
	if err != nil {
		return nil, fmt.Errorf("TupleView.New: %w", err)
	}
	s.Track(tv)
	return tv, nil
}
