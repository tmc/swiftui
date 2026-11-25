//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// NativeTableColumnSpec describes a string column in a native table.
type NativeTableColumnSpec struct {
	Title string
	Width float64
}

// NativeTableColumn constructs a native table column. A nonpositive width
// leaves the AppKit column width unchanged.
func NativeTableColumn(title string, width float64) NativeTableColumnSpec {
	return NativeTableColumnSpec{Title: title, Width: width}
}

type nativeTableData struct {
	rows    [][]string
	columns []NativeTableColumnSpec
}

// NativeTableView is a native AppKit table embedded in SwiftUI. Unmount the
// view before calling Close. Except SetData, use its methods on the macOS main
// thread.
type NativeTableView struct {
	native    *NativeView
	data      *State[nativeTableData]
	selection *State[int]
}

// NewNativeTable constructs a table with string rows. Selection and sort
// column are one-based, and zero denotes none. The table reports sort intent
// through sortColumn and sortAscending. Call SetData to supply reordered rows.
// Use NewNativeTable on the macOS main thread.
func NewNativeTable(selection, sortColumn *State[int], sortAscending *State[bool], rows [][]string, columns ...NativeTableColumnSpec) (*NativeTableView, error) {
	if selection == nil || sortColumn == nil || sortAscending == nil {
		return nil, fmt.Errorf("swiftui: native table requires selection and sort state")
	}
	t := &NativeTableView{
		data: NewStateFunc(snapshotNativeTableData(rows, columns), nil), selection: selection,
	}
	mounts := make(map[objc.ID]*nativeTableController)
	native, err := NewNativeView(NativeViewCallbacks[objc.ID]{
		Make: func() (objc.ID, error) {
			c, err := newNativeTableController(selection, sortColumn, sortAscending)
			if err != nil {
				return 0, err
			}
			mounts[c.scroll] = c
			return c.scroll.Send(objc.RegisterName("retain")), nil
		},
		Update: func(scroll objc.ID) error {
			c := mounts[scroll]
			if c == nil {
				return fmt.Errorf("swiftui: native table update has no mounted controller")
			}
			data := t.data.Get()
			c.apply(data)
			return nil
		},
		Dismantle: func(scroll objc.ID) {
			if c := mounts[scroll]; c != nil {
				delete(mounts, scroll)
				c.close()
			}
		},
	})
	if err != nil {
		return nil, err
	}
	t.native = native
	return t, nil
}

// SetData snapshots rows and columns in supplied order and marks mounted hosts
// dirty. It may be called from any goroutine.
func (t *NativeTableView) SetData(rows [][]string, columns ...NativeTableColumnSpec) {
	t.data.Set(snapshotNativeTableData(rows, columns))
}

func snapshotNativeTableData(rows [][]string, columns []NativeTableColumnSpec) nativeTableData {
	data := nativeTableData{
		rows: make([][]string, len(rows)), columns: append([]NativeTableColumnSpec(nil), columns...),
	}
	for i, row := range rows {
		data.rows[i] = append([]string(nil), row...)
	}
	return data
}

func (t *NativeTableView) view() View {
	native := t.native.view()
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		// Observe both inputs in the host's tracked render pass. AppKit
		// may defer its update until after that pass finishes.
		t.data.Get()
		t.selection.Get()
		return native.materialize(s)
	}}
}

// Err returns the first native lifecycle error.
func (t *NativeTableView) Err() error { return t.native.Err() }

// Close releases lifecycle callbacks after SwiftUI has unmounted the table.
// Closing a mounted table returns an error and can be retried.
func (t *NativeTableView) Close() error {
	if t == nil {
		return nil
	}
	return t.native.Close()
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
		return nil, fmt.Errorf("swiftui: native table requires selection and sort state")
	}
	if _, err := nativeTableAppKit(); err != nil {
		return nil, fmt.Errorf("swiftui: load AppKit: %w", err)
	}
	if !objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		return nil, fmt.Errorf("swiftui: native table: %w", ErrMainThread)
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
		return nil, fmt.Errorf("swiftui: allocate native table objects")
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
func (c *nativeTableController) update(rows [][]string, columns []NativeTableColumnSpec) {
	c.apply(snapshotNativeTableData(rows, columns))
}

func (c *nativeTableController) apply(data nativeTableData) {
	if c.table == 0 {
		return
	}
	c.rows = data.rows
	columns := data.columns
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
		column.Send(sel("setTitle:"), nativeTableString(spec.Title))
		if spec.Width > 0 {
			column.Send(sel("setWidth:"), spec.Width)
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
