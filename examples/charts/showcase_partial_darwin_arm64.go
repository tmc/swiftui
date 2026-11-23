//go:build chartssectorpure && !chartsfullstock

package main

import ui "github.com/tmc/swiftui/pure"

const (
	fullShowcase          = false
	showcaseRetrievalBlue = .84
)

func showcaseBenchmarkSections() []ui.Viewable { return nil }
