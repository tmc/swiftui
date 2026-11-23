//go:build darwin && arm64

package pure

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type nativeTableColumn struct {
	title string
	width float64
}

// nativeTableController owns one table and its delegate. Construction, use,
// and teardown all run on the AppKit main thread. The scroll view can be
// retained by a native host until that host dismantles the controller.
type nativeTableController struct {
	scroll, table, delegate objc.ID
	rows                    [][]string
	selection               *State[int]
	sortColumn              *State[int]
	sortAscending           *State[bool]
}

// AppKit invokes these delegates synchronously on the main thread. A
// retained late delegate call still has the original ObjC identity, whose
// route is removed before teardown.
var (
	nativeTableDelegate = sync.OnceValues(registerNativeTableDelegate)
	nativeTableRoutes   = make(map[objc.ID]*nativeTableController)
	nativeTableAppKit   = sync.OnceValues(func() (uintptr, error) {
		return purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	})
)

func newNativeTableController(selection, sortColumn *State[int], sortAscending *State[bool]) (*nativeTableController, error) {
	if selection == nil || sortColumn == nil || sortAscending == nil {
		return nil, fmt.Errorf("pure: native table requires selection and sort state")
	}
	if _, err := nativeTableAppKit(); err != nil {
		return nil, fmt.Errorf("pure: load AppKit: %w", err)
	}
	if !objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		return nil, fmt.Errorf("pure: native table requires the macOS main thread")
	}
	class, err := nativeTableDelegate()
	if err != nil {
		return nil, err
	}
	c := &nativeTableController{
		selection: selection, sortColumn: sortColumn, sortAscending: sortAscending,
		scroll:   objc.ID(objc.GetClass("NSScrollView")).Send(objc.RegisterName("new")),
		table:    objc.ID(objc.GetClass("NSTableView")).Send(objc.RegisterName("new")),
		delegate: objc.ID(class).Send(objc.RegisterName("new")),
	}
	header := objc.ID(objc.GetClass("NSTableHeaderView")).Send(objc.RegisterName("new"))
	if header == 0 || c.scroll == 0 || c.table == 0 || c.delegate == 0 {
		header.Send(objc.RegisterName("release"))
		c.close()
		return nil, fmt.Errorf("pure: allocate native table objects")
	}
	nativeTableRoutes[c.delegate] = c
	c.table.Send(objc.RegisterName("setDelegate:"), c.delegate)
	c.table.Send(objc.RegisterName("setDataSource:"), c.delegate)
	c.table.Send(objc.RegisterName("setUsesAlternatingRowBackgroundColors:"), true)
	c.table.Send(objc.RegisterName("setAllowsColumnResizing:"), true)
	c.table.Send(objc.RegisterName("setAllowsMultipleSelection:"), false)
	c.table.Send(objc.RegisterName("setHeaderView:"), header)
	header.Send(objc.RegisterName("release"))
	c.scroll.Send(objc.RegisterName("setHasVerticalScroller:"), true)
	c.scroll.Send(objc.RegisterName("setHasHorizontalScroller:"), true)
	c.scroll.Send(objc.RegisterName("setDocumentView:"), c.table)
	return c, nil
}

// update replaces the snapshot. Native sort actions publish intent through
// the states. The caller controls row order and supplies any reordered rows.
func (c *nativeTableController) update(rows [][]string, columns []nativeTableColumn) {
	if c.table == 0 {
		return
	}
	c.rows = make([][]string, len(rows))
	for i, row := range rows {
		c.rows[i] = append([]string(nil), row...)
	}
	sel := objc.RegisterName
	tableColumns := c.table.Send(sel("tableColumns"))
	count := objc.Send[uint](tableColumns, sel("count"))
	for count > uint(len(columns)) {
		count--
		column := c.table.Send(sel("tableColumns")).Send(sel("objectAtIndex:"), count)
		c.table.Send(sel("removeTableColumn:"), column)
	}
	for i, spec := range columns {
		identifier := nativeTableString("c" + strconv.Itoa(i))
		var column objc.ID
		if uint(i) < count {
			column = c.table.Send(sel("tableColumns")).Send(sel("objectAtIndex:"), uint(i))
		} else {
			column = objc.ID(objc.GetClass("NSTableColumn")).Send(sel("alloc")).Send(sel("initWithIdentifier:"), identifier)
			c.table.Send(sel("addTableColumn:"), column)
			column.Send(sel("release"))
		}
		column.Send(sel("setIdentifier:"), identifier)
		column.Send(sel("setTitle:"), nativeTableString(spec.title))
		if spec.width > 0 {
			column.Send(sel("setWidth:"), spec.width)
		}
		prototype := objc.ID(objc.GetClass("NSSortDescriptor")).Send(sel("sortDescriptorWithKey:ascending:"), identifier, true)
		column.Send(sel("setSortDescriptorPrototype:"), prototype)
	}
	c.table.Send(sel("reloadData"))
	selected := c.selection.Get()
	current := objc.Send[int](c.table, sel("selectedRow"))
	switch {
	case selected > 0 && selected <= len(c.rows) && selected-1 != current:
		indexSet := objc.ID(objc.GetClass("NSIndexSet")).Send(sel("indexSetWithIndex:"), uint(selected-1))
		c.table.Send(sel("selectRowIndexes:byExtendingSelection:"), indexSet, false)
	case selected == 0 && current != -1:
		c.table.Send(sel("deselectAll:"), objc.ID(0))
	}
}

func (c *nativeTableController) close() {
	delete(nativeTableRoutes, c.delegate)
	sel := objc.RegisterName
	c.table.Send(sel("setDelegate:"), objc.ID(0))
	c.table.Send(sel("setDataSource:"), objc.ID(0))
	c.scroll.Send(sel("setDocumentView:"), objc.ID(0))
	c.delegate.Send(sel("release"))
	c.table.Send(sel("release"))
	c.scroll.Send(sel("release"))
	c.scroll, c.table, c.delegate = 0, 0, 0
	c.rows = nil
}

// nativeTableString is autoreleased. A length-based initializer preserves
// embedded NUL bytes from the Go snapshot.
func nativeTableString(s string) objc.ID {
	if !utf8.ValidString(s) {
		s = string([]rune(s))
	}
	const utf8Encoding = 4
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("alloc")).
		Send(objc.RegisterName("initWithBytes:length:encoding:"), []byte(s), uint(len(s)), uint(utf8Encoding)).
		Send(objc.RegisterName("autorelease"))
}

func nativeTableColumnIndex(identifier objc.ID) int {
	key := objc.Send[string](identifier, objc.RegisterName("UTF8String"))
	suffix, ok := strings.CutPrefix(key, "c")
	if !ok {
		return -1
	}
	i, err := strconv.Atoi(suffix)
	if err != nil || i < 0 {
		return -1
	}
	return i
}

func registerNativeTableDelegate() (objc.Class, error) {
	sel := objc.RegisterName
	return objc.RegisterClass("TMCPureSwiftUINativeTableDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("numberOfRowsInTableView:"), Fn: nativeTableRows},
		{Cmd: sel("tableView:viewForTableColumn:row:"), Fn: nativeTableCell},
		{Cmd: sel("tableViewSelectionDidChange:"), Fn: nativeTableSelectionChanged},
		{Cmd: sel("tableView:sortDescriptorsDidChange:"), Fn: nativeTableSortChanged},
	})
}

func nativeTableRows(delegate objc.ID, _ objc.SEL, table objc.ID) int {
	if c := nativeTableRoutes[delegate]; c != nil && c.table == table {
		return len(c.rows)
	}
	return 0
}

func nativeTableCell(delegate objc.ID, _ objc.SEL, table, column objc.ID, row int) objc.ID {
	c := nativeTableRoutes[delegate]
	if c == nil || c.table != table || row < 0 || row >= len(c.rows) {
		return 0
	}
	sel := objc.RegisterName
	identifier := nativeTableString("cell")
	cell := table.Send(sel("makeViewWithIdentifier:owner:"), identifier, delegate)
	if cell == 0 {
		cell = objc.ID(objc.GetClass("NSTextField")).Send(sel("labelWithString:"), nativeTableString(""))
		cell.Send(sel("setIdentifier:"), identifier)
		const truncatingTail = 4 // NSLineBreakByTruncatingTail
		cell.Send(sel("setLineBreakMode:"), truncatingTail)
	}
	i := 0
	if column != 0 {
		i = nativeTableColumnIndex(column.Send(sel("identifier")))
	}
	value := ""
	if i >= 0 && i < len(c.rows[row]) {
		value = c.rows[row][i]
	}
	cell.Send(sel("setStringValue:"), nativeTableString(value))
	return cell
}

func nativeTableSelectionChanged(delegate objc.ID, _ objc.SEL, notification objc.ID) {
	if c := nativeTableRoutes[delegate]; c != nil && notification.Send(objc.RegisterName("object")) == c.table {
		c.selection.Set(objc.Send[int](c.table, objc.RegisterName("selectedRow")) + 1)
	}
}

func nativeTableSortChanged(delegate objc.ID, _ objc.SEL, table objc.ID, _ objc.ID) {
	c := nativeTableRoutes[delegate]
	if c == nil || c.table != table {
		return
	}
	sel := objc.RegisterName
	descriptors := table.Send(sel("sortDescriptors"))
	if objc.Send[uint](descriptors, sel("count")) == 0 {
		return
	}
	first := descriptors.Send(sel("objectAtIndex:"), uint(0))
	i := nativeTableColumnIndex(first.Send(sel("key")))
	if i >= 0 && i < objc.Send[int](table, sel("numberOfColumns")) {
		ascending := objc.Send[bool](first, sel("ascending"))
		c.sortColumn.Set(i + 1)
		c.sortAscending.Set(ascending)
	}
}
