//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// TabItem labels the view's tab in a SwiftUI tab view.
func (v View) TabItem(title, systemImage string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		label, err := Label(title, systemImage).materialize(s)
		if err != nil {
			return nil, err
		}
		tab, err := s.lib.TabItem(content, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: label})
		if err != nil {
			return nil, err
		}
		s.Track(tab)
		return tab, nil
	}}
}

// TabView displays children as native SwiftUI tabs. Use [View.TabItem] to
// label a tab.
func TabView(children ...Viewable) View {
	children = append([]Viewable(nil), children...)
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, err
		}
		tabs, err := s.lib.TabView().NewContent(swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, err
		}
		s.Track(tabs)
		return tabs, nil
	}}
}
