//go:build darwin && arm64

package translation

import "github.com/tmc/swiftui"

// TranslationPresentation applies a stock SwiftUI translationPresentation modifier.
func TranslationPresentation(view swiftui.Viewable, text string) swiftui.View {
	return swiftui.TranslationPresentation(view, text)
}
