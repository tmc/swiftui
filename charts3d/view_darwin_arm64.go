package charts3d

import "github.com/tmc/swiftui"

// Chart3DView describes a chart that can be composed into a SwiftUI view.
type Chart3DView struct {
	view swiftui.View
}

// View returns the SwiftUI view for the chart.
func (c Chart3DView) View() swiftui.View { return c.view }
