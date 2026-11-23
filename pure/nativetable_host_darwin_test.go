//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestNativeTableSwiftUIHosting(t *testing.T) {
	runOnMain(t, func() error {
		selection, sortColumn, ascending := ui.NewState(2), ui.NewState(0), ui.NewState(true)
		columns := []ui.NativeTableColumnSpec{ui.NativeTableColumn("Run", 160), ui.NativeTableColumn("Score", 80)}
		v, err := ui.NewNativeTable(selection, sortColumn, ascending, [][]string{{"Steered", "0.73"}, {"Clean"}}, columns...)
		if err != nil {
			return err
		}
		defer v.Close()
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		send(class("NSApplication"), "sharedApplication")

		show := ui.NewState(true)
		host, err := ui.NewHost(nil, func() ui.Viewable {
			if !show.Get() {
				return ui.Text("Unmounted")
			}
			return ui.VStack(ui.Text("Runs"), v).FrameSize(280, 180)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		if err := host.Render(); err != nil {
			return err
		}
		tables := findViews(root, "NSTableView")
		if len(tables) != 1 {
			return fmt.Errorf("found %d NSTableViews beneath SwiftUI host, want 1", len(tables))
		}
		table := tables[0]
		scroll := send(table, "enclosingScrollView")
		if scroll == 0 || send(scroll, "documentView") != table ||
			!contains(findViews(root, "NSScrollView"), scroll) || tableRow(table) != 1 {
			return fmt.Errorf("table is not configured and nested beneath its SwiftUI host")
		}
		if got := tableCell(table, 0, 0); got != "Steered" {
			return fmt.Errorf("first cell = %q, want Steered", got)
		}
		if err := v.Close(); err == nil {
			return fmt.Errorf("closed a mounted native table")
		}

		selection.Set(1)
		if dirty, err := host.RenderIfDirty(); err != nil || !dirty || tableRow(table) != 0 {
			return fmt.Errorf("Go selection did not render: dirty=%v row=%d err=%v", dirty, tableRow(table), err)
		}
		indexSet := send(class("NSIndexSet"), "indexSetWithIndex:", uint(1))
		send(table, "selectRowIndexes:byExtendingSelection:", indexSet, false)
		if selection.Get() != 2 || !host.Dirty() {
			return fmt.Errorf("native selection did not publish one-based row and invalidate host")
		}

		done := make(chan struct{})
		go func() {
			v.SetData([][]string{{"Clean", "0.42"}, {"Steered", "0.73"}, {"New", "1.00"}}, columns...)
			close(done)
		}()
		<-done
		if rendered, err := host.RenderIfDirty(); !rendered || err != nil {
			return fmt.Errorf("Go row update = %v, %v", rendered, err)
		}
		if !contains(findViews(root, "NSTableView"), table) ||
			!contains(findViews(root, "NSScrollView"), scroll) ||
			objc.Send[int](table, objc.RegisterName("numberOfRows")) != 3 ||
			tableCell(table, 0, 0) != "Clean" || tableRow(table) != 1 {
			return fmt.Errorf("Go data update replaced native table/scroll identity or lost data or positional selection")
		}

		send(table, "retain")
		defer send(table, "release")
		send(scroll, "retain")
		defer send(scroll, "release")
		show.Set(false)
		if rendered, err := host.RenderIfDirty(); !rendered || err != nil {
			return fmt.Errorf("unmount render = %v, %v", rendered, err)
		}
		pumpAppKit()
		if contains(findViews(root, "NSTableView"), table) ||
			send(table, "delegate") != 0 || send(table, "dataSource") != 0 ||
			send(scroll, "documentView") != 0 {
			return fmt.Errorf("unmount failed to remove table or detach native callbacks")
		}
		if err := v.Err(); err != nil {
			return err
		}
		return v.Close()
	})
}

func TestNativeTableSwiftUIHeaderClicks(t *testing.T) {
	runOnMain(t, func() error {
		selection, sortColumn, ascending := ui.NewState(0), ui.NewState(0), ui.NewState(false)
		v, err := ui.NewNativeTable(selection, sortColumn, ascending, [][]string{{"Z", "1"}, {"A", "2"}},
			ui.NativeTableColumn("Run", 140), ui.NativeTableColumn("Score", 80))
		if err != nil {
			return err
		}
		defer v.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		show := true
		host, err := ui.NewHost(nil, func() ui.Viewable {
			if !show {
				return ui.Text("Unmounted")
			}
			return ui.VStack(v).FrameSize(280, 180)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 280, 180}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		send(win, "setContentView:", root)
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		defer func() {
			send(win, "close")
			send(win, "release")
		}()
		pumpAppKit()
		if err := host.Render(); err != nil {
			return err
		}
		tables := findViews(root, "NSTableView")
		if len(tables) != 1 {
			return fmt.Errorf("visible host has %d NSTableViews", len(tables))
		}
		table := tables[0]
		header := send(table, "headerView")
		if header == 0 || send(header, "window") != win ||
			!objc.Send[bool](win, objc.RegisterName("isVisible")) {
			return fmt.Errorf("table header is not attached to the visible host window")
		}
		for _, step := range []struct {
			index     int
			ascending bool
		}{{0, true}, {0, false}, {1, true}} {
			rect := objc.Send[nsRect](header, objc.RegisterName("headerRectOfColumn:"), step.index)
			if rect.W <= 0 || rect.H <= 0 {
				return fmt.Errorf("empty native header rect for column %d: %+v", step.index, rect)
			}
			point := swiftui.CGPoint{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			location := objc.Send[swiftui.CGPoint](header, objc.RegisterName("convertPoint:toView:"), point, objc.ID(0))
			if !clickNativeTableHeader(app, win, header, location) {
				return fmt.Errorf("could not create native header mouse events")
			}
			pumpAppKit()
			if sortColumn.Get() != step.index+1 || ascending.Get() != step.ascending ||
				tableCell(table, 0, 0) != "Z" || tableCell(table, 0, 1) != "A" {
				return fmt.Errorf("column %d header click gave sort %d/%t or changed row order", step.index, sortColumn.Get(), ascending.Get())
			}
		}
		show = false
		if err := host.Render(); err != nil {
			return err
		}
		pumpAppKit()
		if err := v.Err(); err != nil {
			return err
		}
		return v.Close()
	})
}

func tableRow(table objc.ID) int {
	return objc.Send[int](table, objc.RegisterName("selectedRow"))
}

func tableCell(table objc.ID, column, row int) string {
	view := send(table, "viewAtColumn:row:makeIfNecessary:", column, row, true)
	return objc.Send[string](send(view, "stringValue"), objc.RegisterName("UTF8String"))
}

func clickNativeTableHeader(app, win, header objc.ID, location swiftui.CGPoint) bool {
	number := objc.Send[int](win, objc.RegisterName("windowNumber"))
	now := objc.Send[float64](send(class("NSProcessInfo"), "processInfo"), objc.RegisterName("systemUptime"))
	mouse := func(kind uint, timestamp float64) objc.ID {
		return send(class("NSEvent"), "mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			kind, location, uint(0), timestamp, number, objc.ID(0), 0, 1, float32(1))
	}
	down, up := mouse(1, now), mouse(2, now+0.01)
	if down == 0 || up == 0 {
		return false
	}
	// Header mouse-down can synchronously track AppKit events. Queue its
	// matching mouse-up before delivering the mouse-down.
	send(app, "postEvent:atStart:", up, true)
	send(header, "mouseDown:", down)
	return true
}
