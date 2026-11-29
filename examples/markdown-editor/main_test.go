//go:build darwin && arm64

package main

import "testing"

func TestEditorDraftBinding(t *testing.T) {
	e := newEditor()
	if got := e.draft.Get(); got != initialText {
		t.Fatalf("initial draft = %q, want %q", got, initialText)
	}
	const updated = "# Revised\n\n- 東京"
	e.draft.Binding().Set(updated)
	if got := e.draft.Get(); got != updated {
		t.Fatalf("updated draft = %q, want %q", got, updated)
	}
}
