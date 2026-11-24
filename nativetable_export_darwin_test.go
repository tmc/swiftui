//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
)

func ExerciseNativeTable() error {
	if _, err := nativeTableAppKit(); err != nil {
		return err
	}
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	sharedApplication()
	selection, sortColumn, ascending := NewState(2), NewState(2), NewState(false)
	c, err := newNativeTableController(selection, sortColumn, ascending)
	if err != nil {
		return err
	}
	defer c.close()
	table, scroll := c.table, c.scroll
	rows := [][]string{{"z", "1"}, {"a\x00🌱"}, {"z", "3"}}
	columns := []NativeTableColumnSpec{{"Run", 160}, {"Score", 80}}
	c.update(rows, columns)
	if scroll.Send(sel("documentView")) != table || !objc.Send[bool](scroll, sel("hasVerticalScroller")) ||
		!objc.Send[bool](scroll, sel("hasHorizontalScroller")) ||
		!objc.Send[bool](table, sel("usesAlternatingRowBackgroundColors")) ||
		!objc.Send[bool](table, sel("allowsColumnResizing")) || objc.Send[bool](table, sel("allowsMultipleSelection")) {
		return fmt.Errorf("native table or scroll configuration was not applied")
	}
	if got := objc.Send[int](table, sel("numberOfRows")); got != 3 {
		return fmt.Errorf("row count = %d, want 3", got)
	}
	if got := objc.Send[int](table, sel("selectedRow")); got != 1 {
		return fmt.Errorf("selected row = %d, want 1", got)
	}
	if got := objc.Send[uint](table.Send(sel("sortDescriptors")), sel("count")); got != 0 {
		return fmt.Errorf("input sort state set %d native descriptors", got)
	}
	getColumn := func(index uint) objc.ID {
		return table.Send(sel("tableColumns")).Send(sel("objectAtIndex:"), index)
	}
	first, second := getColumn(0), getColumn(1)
	if w := objc.Send[float64](first, sel("width")); w != 160 {
		return fmt.Errorf("first column width = %g, want 160", w)
	}
	if title := objc.Send[string](first.Send(sel("title")), sel("UTF8String")); title != "Run" {
		return fmt.Errorf("first column title = %q, want Run", title)
	}

	// Exercise AppKit's delegate dispatch with a requested native row view.
	// The direct delegate call below covers a ragged row even when AppKit
	// has not laid it out in an offscreen table.
	cell := table.Send(sel("viewAtColumn:row:makeIfNecessary:"), 0, 0, true)
	if cell == 0 {
		return fmt.Errorf("AppKit returned no first cell")
	}
	if got := objc.Send[string](cell.Send(sel("stringValue")), sel("UTF8String")); got != "z" {
		return fmt.Errorf("first cell = %q, want z", got)
	}
	cell = c.delegate.Send(sel("tableView:viewForTableColumn:row:"), table, second, 1)
	if got := objc.Send[uint](cell.Send(sel("stringValue")), sel("length")); cell == 0 || got != 0 {
		return fmt.Errorf("ragged row cell %#x length = %d, want empty", cell, got)
	}
	rows[1][0] = "after construction"
	cell = c.delegate.Send(sel("tableView:viewForTableColumn:row:"), table, first, 1)
	want := nativeTableString("a\x00🌱")
	if !objc.Send[bool](cell.Send(sel("stringValue")), sel("isEqualToString:"), want) ||
		objc.Send[uint](want, sel("length")) != 4 {
		return fmt.Errorf("native cell did not preserve Unicode, NUL, or snapshot")
	}

	indexSet := objc.ID(objc.GetClass("NSIndexSet")).Send(sel("indexSetWithIndex:"), uint(2))
	table.Send(sel("selectRowIndexes:byExtendingSelection:"), indexSet, false)
	if got := selection.Get(); got != 3 {
		return fmt.Errorf("selection callback = %d, want 3", got)
	}
	table.Send(sel("deselectAll:"), objc.ID(0))
	if got := selection.Get(); got != 0 {
		return fmt.Errorf("deselection callback = %d, want 0", got)
	}

	descriptor := func(column objc.ID, ascending bool) objc.ID {
		return objc.ID(objc.GetClass("NSSortDescriptor")).Send(sel("sortDescriptorWithKey:ascending:"), column.Send(sel("identifier")), ascending)
	}
	setSort := func(d objc.ID) {
		array := objc.ID(objc.GetClass("NSArray")).Send(sel("arrayWithObject:"), d)
		table.Send(sel("setSortDescriptors:"), array)
	}
	setSort(descriptor(first, true))
	if sortColumn.Get() != 1 || !ascending.Get() || c.rows[0][0] != "z" || c.rows[1][0] != "a\x00🌱" {
		return fmt.Errorf("ascending sort changed rows or missed state: column %d direction %v rows %v", sortColumn.Get(), ascending.Get(), c.rows)
	}
	setSort(descriptor(second, false))
	cell = table.Send(sel("viewAtColumn:row:makeIfNecessary:"), 0, 0, true)
	if got := objc.Send[string](cell.Send(sel("stringValue")), sel("UTF8String")); got != "z" {
		return fmt.Errorf("AppKit reordered row 0 after sort intent: %q", got)
	}
	if sortColumn.Get() != 2 || ascending.Get() {
		return fmt.Errorf("descending sort state = %d, %v", sortColumn.Get(), ascending.Get())
	}
	table.Send(sel("setSortDescriptors:"), objc.ID(objc.GetClass("NSArray")).Send(sel("array")))
	if sortColumn.Get() != 2 || ascending.Get() {
		return fmt.Errorf("clearing descriptors changed sort state")
	}

	first.Send(sel("setWidth:"), 100.0)
	selection.Set(1)
	c.update([][]string{{"new"}}, columns[:1])
	if count := objc.Send[int](table, sel("numberOfColumns")); count != 1 ||
		first != getColumn(0) || objc.Send[float64](first, sel("width")) != 160 ||
		objc.Send[int](table, sel("selectedRow")) != 0 {
		return fmt.Errorf("column reuse, positive width reset, or positional selection failed")
	}
	c.update([][]string{{"new"}}, []NativeTableColumnSpec{{"Renamed", 0}, {"Second", 60}})
	if count := objc.Send[int](table, sel("numberOfColumns")); count != 2 ||
		first != getColumn(0) || objc.Send[float64](first, sel("width")) != 160 ||
		objc.Send[string](first.Send(sel("title")), sel("UTF8String")) != "Renamed" {
		return fmt.Errorf("column growth, title update, or zero width behavior failed")
	}
	return nil
}

func ExerciseNativeTableLifetime() error {
	if _, err := nativeTableAppKit(); err != nil {
		return err
	}
	sel := objc.RegisterName
	sharedApplication()
	before := len(nativeTableRoutes)
	for i := 0; i < 32; i++ {
		err := func() error {
			pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
			defer pool.Send(sel("drain"))
			selection, column, ascending := NewState(0), NewState(0), NewState(true)
			c, err := newNativeTableController(selection, column, ascending)
			if err != nil {
				return err
			}
			defer c.close()
			other, err := newNativeTableController(NewState(0), NewState(0), NewState(true))
			if err != nil {
				return err
			}
			defer other.close()
			c.update([][]string{{"left"}}, []NativeTableColumnSpec{{"A", 100}})
			other.update([][]string{{"one"}, {"two"}}, []NativeTableColumnSpec{{"B", 100}})
			delegate := c.delegate.Send(sel("retain"))
			defer delegate.Send(sel("release"))
			table := c.table.Send(sel("retain"))
			defer table.Send(sel("release"))
			class := delegate.Send(sel("class"))
			if class != other.delegate.Send(sel("class")) || len(nativeTableRoutes) != before+2 ||
				objc.Send[int](delegate, sel("numberOfRowsInTableView:"), table) != 1 ||
				objc.Send[int](delegate, sel("numberOfRowsInTableView:"), other.table) != 0 {
				return fmt.Errorf("wrong shared delegate class, route count, or cross-table routing")
			}
			c.close()
			c.close()
			if len(nativeTableRoutes) != before+1 ||
				table.Send(sel("delegate")) != 0 || table.Send(sel("dataSource")) != 0 ||
				objc.Send[int](delegate, sel("numberOfRowsInTableView:"), table) != 0 ||
				objc.Send[int](other.table, sel("numberOfRows")) != 2 {
				return fmt.Errorf("stale route survived close or live sibling was affected")
			}
			return nil
		}()
		if err != nil {
			return fmt.Errorf("native table lifetime iteration %d: %w", i, err)
		}
	}
	if len(nativeTableRoutes) != before {
		return fmt.Errorf("native table routes = %d, want %d", len(nativeTableRoutes), before)
	}
	return nil
}
