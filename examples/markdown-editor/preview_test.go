//go:build darwin && arm64

package main

import (
	"slices"
	"testing"
)

func TestPreviewLines(t *testing.T) {
	input := "  # 東京  \n \t\n - First item\n  regular **text** \n#\n"
	want := []previewLine{
		{heading, "東京"},
		{kind: blank},
		{listItem, "First item"},
		{paragraph, "regular **text**"},
		{paragraph, "#"},
		{kind: blank},
	}
	if got := previewLines(input); !slices.Equal(got, want) {
		t.Errorf("previewLines(%q) = %#v, want %#v", input, got, want)
	}
}
