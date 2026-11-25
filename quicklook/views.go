//go:build darwin && arm64

package quicklook

import "github.com/tmc/swiftui"

// Preview applies a SwiftUI quickLookPreview modifier for item.
func Preview(view swiftui.Viewable, item swiftui.Binding[string]) swiftui.View {
	if v, ok := view.(swiftui.View); ok {
		return v.QuickLookPreview(item)
	}
	return swiftui.Group(view).QuickLookPreview(item)
}
