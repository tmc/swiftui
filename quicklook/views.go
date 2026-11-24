//go:build darwin && arm64

package quicklook

import "github.com/tmc/swiftui"

// QuickLookPreview applies a stock SwiftUI quickLookPreview modifier for item.
func QuickLookPreview(view swiftui.View, item swiftui.Binding[string]) swiftui.View {
	return view.QuickLookPreview(item)
}
