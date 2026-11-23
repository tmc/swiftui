//go:build darwin && arm64

package pure

import (
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// GroupBox displays content inside a native titled SwiftUI group.
func GroupBox(title string, content Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, err
		}
		value, err := materializeChildren(s, []Viewable{content})
		if err != nil {
			return nil, err
		}
		view, err := s.lib.GroupBox().NewContentGenericParamClosure(label, swiftui.ValueBuilder[swiftui.View]{Fallback: value})
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

// NavigationLink pushes destination when selected in a NavigationStack.
func NavigationLink(title string, destination Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, err
		}
		value, err := materializeChildren(s, []Viewable{destination})
		if err != nil {
			return nil, err
		}
		view, err := s.lib.NavigationLink().NewDestinationGenericParamGenericParam(label, value)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

// DisclosureGroup shows or hides content using expanded and a text label.
func DisclosureGroup(title string, expanded Binding[bool], content Viewable) View {
	return DisclosureGroupView(Text(title), expanded, content)
}

// DisclosureGroupView shows or hides content using expanded and a custom
// label. SwiftUI writes user changes back through the binding.
func DisclosureGroupView(label Viewable, expanded Binding[bool], content Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		labelValue, err := materializeChildren(s, []Viewable{label})
		if err != nil {
			return nil, err
		}
		contentValue, err := materializeChildren(s, []Viewable{content})
		if err != nil {
			return nil, err
		}
		wide, err := expanded.SwiftBinding(s)
		if err != nil {
			return nil, err
		}
		owned, err := wide.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		binding, err := s.lib.BindingBool().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer binding.Close()
		view, err := s.lib.DisclosureGroup().NewIsExpandedContentLabel(
			binding,
			swiftui.EscapingValueBuilder[swiftui.View]{Fallback: contentValue},
			swiftui.ValueBuilder[swiftui.View]{Fallback: labelValue},
		)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

// NavigationStack presents a native SwiftUI stack with content as its root.
func NavigationStack(content Viewable) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		value, err := materializeChildren(s, []Viewable{content})
		if err != nil {
			return nil, err
		}
		view, err := s.lib.NavigationStack().NewRoot(swiftui.ValueBuilder[swiftui.View]{Fallback: value})
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}
