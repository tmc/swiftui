//go:build darwin && arm64

package pure

import swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"

type accessibilityView = swiftui.ModifiedContent[swiftui.View, *swiftui.AccessibilityAttachmentModifier]

func (v View) accessibility(apply func(*Scope, swiftui.View) (*accessibilityView, error)) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		base, err := v.Materialize(s)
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

func (v View) accessibilityText(text string, apply func(*swiftui.Library, swiftui.View, *swiftui.Text) (*accessibilityView, error)) View {
	return v.accessibility(func(s *Scope, base swiftui.View) (*accessibilityView, error) {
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
	return v.accessibility(func(s *Scope, base swiftui.View) (*accessibilityView, error) {
		return s.lib.AccessibilityIdentifierString(base, identifier)
	})
}

// AccessibilityLabel describes the view to assistive technologies.
func (v View) AccessibilityLabel(label string) View {
	return v.accessibilityText(label, (*swiftui.Library).AccessibilityLabel[swiftui.View])
}

// AccessibilityHint describes what happens when the view is activated.
func (v View) AccessibilityHint(hint string) View {
	return v.accessibilityText(hint, (*swiftui.Library).AccessibilityHint[swiftui.View])
}

// AccessibilityValue describes the current value of the view.
func (v View) AccessibilityValue(value string) View {
	return v.accessibilityText(value, (*swiftui.Library).AccessibilityValue[swiftui.View])
}

// AccessibilityHidden controls whether assistive technologies see the view.
func (v View) AccessibilityHidden(hidden bool) View {
	return v.accessibility(func(s *Scope, base swiftui.View) (*accessibilityView, error) {
		return s.lib.AccessibilityHidden(base, hidden)
	})
}
