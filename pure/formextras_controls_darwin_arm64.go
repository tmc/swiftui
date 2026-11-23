//go:build darwin && arm64

package pure

import swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"

// Form groups controls in a native SwiftUI form.
func Form(children ...Viewable) View {
	children = append([]Viewable(nil), children...)
	return View{build: func(s *Scope) (swiftui.View, error) {
		content, err := materializeChildren(s, children)
		if err != nil {
			return nil, err
		}
		form, err := s.lib.Form().NewContent(swiftui.ValueBuilder[swiftui.View]{Fallback: content})
		if err != nil {
			return nil, err
		}
		s.Track(form)
		return form, nil
	}}
}

// TextEditor returns a multiline editor that reads and updates text.
func TextEditor(text Binding[string]) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		binding, err := stringInputBinding(s, text)
		if err != nil {
			return nil, err
		}
		editor := s.lib.TextEditor().NewText(binding)
		if editor == nil {
			return nil, s.valueError()
		}
		s.Track(editor)
		return editor, nil
	}}
}
