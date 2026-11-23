//go:build chartssectorpure

package main

import "testing"

func TestHighlightsCardOrder(t *testing.T) {
	cards := highlightsStockCards()
	want := []struct {
		title  string
		height float64
	}{
		{trainingLossTitle, tallChart},
		{trainingThroughputTitle, tallChart},
		{tokenShareTitle, shortChart},
		{regionalErrorsTitle, tallChart},
	}
	for i, card := range cards {
		if card.title != want[i].title || card.width != chartWidth || card.height != want[i].height {
			t.Errorf("card %d: %q %g×%g, want %q %d×%g", i, card.title, card.width, card.height, want[i].title, chartWidth, want[i].height)
		}
	}
}
