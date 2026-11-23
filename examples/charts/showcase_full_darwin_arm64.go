//go:build chartssectorpure && chartsfullstock

package main

import ui "github.com/tmc/swiftui/pure"

const (
	fullShowcase          = true
	showcaseRetrievalBlue = .86
)

func showcaseBenchmarkSections() []ui.Viewable {
	return []ui.Viewable{highlightsSection(benchmarkingTitle, benchmarkingSummary, benchstatStockCard())}
}
