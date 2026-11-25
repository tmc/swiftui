//go:build darwin && arm64

package translation

import "github.com/tmc/swiftui"

// Presentation applies a SwiftUI translationPresentation modifier for text.
func Presentation(view swiftui.Viewable, text string) swiftui.View {
	return swiftui.TranslationPresentation(view, text)
}
