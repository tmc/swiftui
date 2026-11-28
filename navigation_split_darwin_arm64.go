package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

// NavigationSplitView presents a native two-column navigation view.
func NavigationSplitView(sidebar, detail Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		side, err := splitColumn(s, sidebar)
		if err != nil {
			return nil, err
		}
		last, err := splitColumn(s, detail)
		if err != nil {
			return nil, err
		}
		view, err := s.lib.NavigationSplitView().NewSidebarDetail(side, last)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

// NavigationSplitViewThreeColumn presents a native three-column navigation view.
func NavigationSplitViewThreeColumn(sidebar, content, detail Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		side, err := splitColumn(s, sidebar)
		if err != nil {
			return nil, err
		}
		middle, err := splitColumn(s, content)
		if err != nil {
			return nil, err
		}
		last, err := splitColumn(s, detail)
		if err != nil {
			return nil, err
		}
		view, err := s.lib.NavigationSplitView().NewSidebarContent(side, middle, last)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

func splitColumn(s *Scope, column Viewable) (swiftuibind.ValueBuilder[swiftuibind.View], error) {
	if column == nil {
		column = Empty()
	}
	view, err := column.view().materialize(s)
	return swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: view}, err
}
