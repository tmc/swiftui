//go:build darwin && arm64 && !legacy

package main

import ui "github.com/tmc/swiftui"

const showcaseRetrievalBlue = .86

func showcaseBenchmarkSections() []ui.Viewable {
	return []ui.Viewable{highlightsSection(benchmarkingTitle, benchmarkingSummary, benchstatStockCard())}
}
