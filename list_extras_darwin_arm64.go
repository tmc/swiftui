//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// SelectableList displays children in a native SwiftUI list with single-item
// selection backed by selection. Row views supply their selection values via
// [View.Tag]. Supported value types are bool, int, float64, and string.
func SelectableList[T comparable](selection Binding[T], children ...Viewable) View {
	children = append([]Viewable(nil), children...)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		binding, err := selection.swiftBinding(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SelectableList selection: %w", err)
		}
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SelectableList content: %w", err)
		}
		list, err := s.lib.List().NewSelection(binding, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: SelectableList: %w", err)
		}
		s.Track(list)
		return list, nil
	}}
}

// ListStyle selects a native SwiftUI list appearance.
type ListStyle uint8

const (
	ListStyleAutomatic ListStyle = iota
	ListStylePlain
	ListStyleSidebar
	ListStyleBordered
	ListStyleBorderedAlternating
	ListStyleInset
)

// String returns the SwiftUI style name of l.
func (l ListStyle) String() string {
	switch l {
	case ListStyleAutomatic:
		return "automatic"
	case ListStylePlain:
		return "plain"
	case ListStyleSidebar:
		return "sidebar"
	case ListStyleBordered:
		return "bordered"
	case ListStyleBorderedAlternating:
		return "borderedAlternating"
	case ListStyleInset:
		return "inset"
	default:
		return fmt.Sprintf("ListStyle(%d)", uint8(l))
	}
}

// ListStyle applies style to lists within v. An unknown style uses
// [ListStyleAutomatic].
func (v View) ListStyle(style ListStyle) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		nativeStyle, err := materializeListStyle(s, style)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ListStyle: %w", err)
		}
		out, err := s.lib.ListStyle(inner, nativeStyle)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ListStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func materializeListStyle(s *Scope, style ListStyle) (swiftuibind.ListStyle, error) {
	switch style {
	case ListStylePlain:
		st := s.lib.PlainListStyle().Plain()
		if st == nil {
			return nil, s.valueError()
		}
		s.Track(st)
		return st, nil
	case ListStyleSidebar:
		st := s.lib.SidebarListStyle().Sidebar()
		if st == nil {
			return nil, s.valueError()
		}
		s.Track(st)
		return st, nil
	case ListStyleBordered:
		st := s.lib.BorderedListStyle().BorderedDefault()
		if st == nil {
			return nil, s.valueError()
		}
		s.Track(st)
		return st, nil
	case ListStyleBorderedAlternating:
		st := s.lib.BorderedListStyle().Bordered(true)
		if st == nil {
			return nil, s.valueError()
		}
		s.Track(st)
		return st, nil
	case ListStyleInset:
		const symbol = "$s7SwiftUI14InsetListStyleV"
		val, err := inputModifierPreset(s, symbol, symbol+"ACycfC")
		if err != nil {
			return nil, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	default:
		const symbol = "$s7SwiftUI16DefaultListStyleV"
		val, err := inputModifierPreset(s, symbol, symbol+"ACycfC")
		if err != nil {
			return nil, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	}
}

// ListRowBackground places background behind a list row. A nil background
// clears any custom row background.
func (v View) ListRowBackground(background Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		if background == nil {
			empty, err := materializeEmpty(s)
			if err != nil {
				return nil, fmt.Errorf("swiftui: ListRowBackground: %w", err)
			}
			out, err := s.lib.ListRowBackground(inner, swiftuibind.SwiftOptional[swiftuibind.View]{
				Value:   empty,
				Present: false,
			})
			if err != nil {
				return nil, fmt.Errorf("swiftui: ListRowBackground: %w", err)
			}
			s.Track(out)
			return out, nil
		}
		bg, err := background.view().materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ListRowBackground background: %w", err)
		}
		out, err := s.lib.ListRowBackground(inner, swiftuibind.SwiftOptional[swiftuibind.View]{
			Value:   bg,
			Present: true,
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: ListRowBackground: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// SectionExpanded groups list rows under a collapsible section titled title
// whose expansion state is controlled by isExpanded.
func SectionExpanded(title string, isExpanded Binding[bool], children ...Viewable) View {
	children = append([]Viewable(nil), children...)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpanded title: %w", err)
		}
		binding, err := boolInputBinding(s, isExpanded)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpanded binding: %w", err)
		}
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpanded content: %w", err)
		}
		section, err := s.lib.Section().NewIsExpandedContentGenericParamBindingBoolClosure(
			label,
			binding,
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content},
		)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpanded: %w", err)
		}
		s.Track(section)
		return section, nil
	}}
}

// SectionExpandedView groups list rows under a collapsible section with a
// custom header view whose expansion state is controlled by isExpanded.
func SectionExpandedView(header Viewable, isExpanded Binding[bool], children ...Viewable) View {
	children = append([]Viewable(nil), children...)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		hdr, err := materializeChildren(s, []Viewable{header})
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpandedView header: %w", err)
		}
		binding, err := boolInputBinding(s, isExpanded)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpandedView binding: %w", err)
		}
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpandedView content: %w", err)
		}
		section, err := s.lib.Section().NewIsExpandedContentHeader(
			binding,
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content},
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: hdr},
		)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SectionExpandedView: %w", err)
		}
		s.Track(section)
		return section, nil
	}}
}

func boolInputBinding(s *Scope, b Binding[bool]) (*swiftuibind.BindingBool, error) {
	owned, err := inputValue(s, b)
	if err != nil {
		return nil, err
	}
	typed, err := s.lib.BindingBool().AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(typed)
	return typed, nil
}

// NavigationTitle configures the navigation title for v.
func (v View) NavigationTitle(title string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		key, err := inputTitle(s, title)
		if err != nil {
			return nil, fmt.Errorf("swiftui: NavigationTitle key: %w", err)
		}
		out, err := s.lib.NavigationTitleLocalizedStringKey(inner, key)
		if err != nil {
			return nil, fmt.Errorf("swiftui: NavigationTitle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
