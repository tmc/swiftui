package charts

import "github.com/tmc/swiftui"

// ChartView describes a chart that can be composed into a SwiftUI view.
type ChartView struct {
	view swiftui.View
}

// View returns the SwiftUI view for the chart.
func (c ChartView) View() swiftui.View { return c.view }
