//go:build darwin && arm64

package main

import (
	"slices"
	"testing"
)

func TestTodoList(t *testing.T) {
	list := newTodoList()
	initial := slices.Clone(list.items.Get())
	list.input.Set("  ")
	list.add()
	if got := list.items.Get(); !slices.Equal(got, initial) {
		t.Fatalf("blank input changed list: %v", got)
	}
	for _, input := range []string{"  Write tests ", "Write tests"} {
		list.input.Set(input)
		list.add()
		if got := list.input.Get(); got != "" {
			t.Fatalf("input after add = %q", got)
		}
	}
	items := list.items.Get()
	if !slices.Equal(items[:3], initial) || items[3] != (task{3, "Write tests"}) || items[4] != (task{4, "Write tests"}) {
		t.Fatalf("existing or duplicate row keys changed: %v", items)
	}
	list.clear()
	if got := list.items.Get(); len(got) != 0 {
		t.Fatalf("clear left tasks: %v", got)
	}
	list.input.Set("Next")
	list.add()
	if got := list.items.Get(); !slices.Equal(got, []task{{5, "Next"}}) {
		t.Fatalf("repopulated list = %v", got)
	}
}

func TestRowOrdinal(t *testing.T) {
	for _, test := range []struct {
		index int
		want  string
	}{{1, "1"}, {9, "9"}, {10, "10"}, {11, "11"}} {
		if got := rowOrdinal(test.index); got != test.want {
			t.Errorf("rowOrdinal(%d) = %q, want %q", test.index, got, test.want)
		}
	}
}
