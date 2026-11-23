//go:build darwin && arm64

package pure

import swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"

// TabItem labels the view's tab in a SwiftUI tab view.
func (v View) TabItem(title, systemImage string) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := v.Materialize(s)
		if err != nil {
			return nil, err
		}
		label, err := Label(title, systemImage).Materialize(s)
		if err != nil {
			return nil, err
		}
		tab, err := s.lib.TabItem(content, swiftui.ValueBuilder[swiftui.View]{Fallback: label})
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
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, err
		}
		tabs, err := s.lib.TabView().NewContent(swiftui.ValueBuilder[swiftui.View]{Fallback: content})
		if err != nil {
			return nil, err
		}
		s.Track(tabs)
		return tabs, nil
	}}
}
