//go:build darwin && arm64

package swiftui

import "github.com/tmc/swiftui/internal/swiftuibind"

type accessibilityView = swiftuibind.ModifiedContent[swiftuibind.View, *swiftuibind.AccessibilityAttachmentModifier]

func (v View) accessibility(apply func(*Scope, swiftuibind.View) (*accessibilityView, error)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		view, err := apply(s, base)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return view, nil
	}}
}

func (v View) accessibilityText(text string, apply func(*swiftuibind.Library, swiftuibind.View, *swiftuibind.Text) (*accessibilityView, error)) View {
	return v.accessibility(func(s *Scope, base swiftuibind.View) (*accessibilityView, error) {
		label := s.lib.Text().NewVerbatim(text)
		if label == nil {
			return nil, s.valueError()
		}
		s.Track(label)
		return apply(s.lib, base, label)
	})
}

// AccessibilityIdentifier identifies the view to accessibility and UI tests.
func (v View) AccessibilityIdentifier(identifier string) View {
	return v.accessibility(func(s *Scope, base swiftuibind.View) (*accessibilityView, error) {
		return s.lib.AccessibilityIdentifierString(base, identifier)
	})
}

// AccessibilityLabel describes the view to assistive technologies.
func (v View) AccessibilityLabel(label string) View {
	return v.accessibilityText(label, (*swiftuibind.Library).AccessibilityLabel[swiftuibind.View])
}

// AccessibilityHint describes what happens when the view is activated.
func (v View) AccessibilityHint(hint string) View {
	return v.accessibilityText(hint, (*swiftuibind.Library).AccessibilityHint[swiftuibind.View])
}

// AccessibilityValue describes the current value of the view.
func (v View) AccessibilityValue(value string) View {
	return v.accessibilityText(value, (*swiftuibind.Library).AccessibilityValue[swiftuibind.View])
}

// AccessibilityHidden controls whether assistive technologies see the view.
func (v View) AccessibilityHidden(hidden bool) View {
	return v.accessibility(func(s *Scope, base swiftuibind.View) (*accessibilityView, error) {
		return s.lib.AccessibilityHidden(base, hidden)
	})
}
