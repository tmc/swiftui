//go:build darwin && arm64

package pure

import (
	"fmt"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// ScrollViewView is a scrollable container builder that embeds [View] so both
// scroll configuration ([ScrollViewView.Axes], [ScrollViewView.ShowsIndicators])
// and standard [View] modifiers chain seamlessly.
type ScrollViewView struct {
	View
	axes            swiftui.AxisSet
	showsIndicators bool
	children        []Viewable
}

// ScrollView wraps children in a SwiftUI.ScrollView (vertical with indicators
// by default), preserving each child's concrete Swift runtime type inside a
// heterogeneous SwiftUI.TupleView. Zero views are skipped.
func ScrollView(children ...Viewable) ScrollViewView {
	v := ScrollViewView{
		axes:            swiftui.AxisSetVertical,
		showsIndicators: true,
		children:        children,
	}
	v.View = v.buildView()
	return v
}

// Axes sets the scrollable axes of v (e.g. [swiftui.AxisSetHorizontal],
// [swiftui.AxisSetVertical], or both combined with |).
func (v ScrollViewView) Axes(axes swiftui.AxisSet) ScrollViewView {
	v.axes = axes
	v.View = v.buildView()
	return v
}

// ShowsIndicators controls whether scroll indicators are displayed.
func (v ScrollViewView) ShowsIndicators(show bool) ScrollViewView {
	v.showsIndicators = show
	v.View = v.buildView()
	return v
}

func (v ScrollViewView) buildView() View {
	axes := v.axes
	showsIndicators := v.showsIndicators
	children := v.children
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("ui: ScrollView: %w", err)
		}
		sv, err := s.lib.ScrollView().NewShowsIndicatorsContent(
			axes,
			showsIndicators,
			swiftui.ValueBuilder[swiftui.View]{Fallback: content},
		)
		if err != nil {
			return nil, fmt.Errorf("ui: ScrollView: %w", err)
		}
		s.Track(sv)
		return sv, nil
	}}
}

// Group transparently groups children into a concrete SwiftUI.TupleView
// without imposing a layout axis, allowing modifiers to be applied to the
// entire group while preserving each child's concrete Swift runtime type.
// Zero views are skipped.
func Group(children ...Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		return materializeChildren(s, children)
	}}
}

// List displays children in a native SwiftUI list.
func List(children ...Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("ui: List content: %w", err)
		}
		list, err := s.lib.List().NewContent(swiftui.ValueBuilder[swiftui.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("ui: List: %w", err)
		}
		s.Track(list)
		return list, nil
	}}
}

// Section groups native list rows under a title. An empty title omits the header.
func Section(title string, children ...Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("ui: Section content: %w", err)
		}
		builder := swiftui.ValueBuilder[swiftui.View]{Fallback: content}
		if title == "" {
			section, err := s.lib.Section().NewContent(builder)
			if err != nil {
				return nil, fmt.Errorf("ui: Section: %w", err)
			}
			s.Track(section)
			return section, nil
		}
		header, err := Text(title).Materialize(s)
		if err != nil {
			return nil, fmt.Errorf("ui: Section header: %w", err)
		}
		section, err := s.lib.Section().NewHeaderContent(header, builder)
		if err != nil {
			return nil, fmt.Errorf("ui: Section: %w", err)
		}
		s.Track(section)
		return section, nil
	}}
}
