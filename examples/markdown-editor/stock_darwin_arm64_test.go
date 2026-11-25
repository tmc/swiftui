//go:build darwin && arm64

package main

import "testing"

func TestPreviewRefresh(t *testing.T) {
	e := newEditor()
	if got := e.preview.Get(); got != initialText {
		t.Fatalf("initial preview = %q, want %q", got, initialText)
	}
	const draft = "# Revised\n\n- 東京"
	e.draft.Binding().Set(draft)
	if got := e.preview.Get(); got != initialText {
		t.Fatalf("uncommitted preview = %q, want %q", got, initialText)
	}
	e.refresh()
	if got := e.preview.Get(); got != draft {
		t.Fatalf("refreshed preview = %q, want %q", got, draft)
	}
}
