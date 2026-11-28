//go:build darwin && arm64

// Command dynamic-list demonstrates reactive SwiftUI list updates.
package main

import (
	"log"
	"runtime"
	"strings"

	ui "github.com/tmc/swiftui"
)

type task struct {
	id   int
	text string
}

type todoList struct {
	items  *ui.State[[]task]
	input  *ui.State[string]
	nextID int
}

func newTodoList() *todoList {
	return &todoList{
		items:  ui.NewStateFunc([]task{{0, "Buy groceries"}, {1, "Write tests"}, {2, "Review PR"}}, nil),
		input:  ui.NewState(""),
		nextID: 3,
	}
}

func (l *todoList) add() {
	text := strings.TrimSpace(l.input.Get())
	if text == "" {
		return
	}
	l.items.Update(func(items []task) []task {
		result := append([]task(nil), items...)
		result = append(result, task{l.nextID, text})
		l.nextID++
		return result
	})
	l.input.Set("")
}

func (l *todoList) clear() {
	l.items.Set(nil)
}

func (l *todoList) view() ui.Viewable {
	return ui.VStack(
		ui.VStack(
			ui.HStack(
				ui.Text("Todo List").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
				ui.Spacer(),
				ui.Label("Synced", "checkmark.circle.fill").Font(ui.FontCaption).
					ForegroundStyle(ui.ColorRGBA(0.3, 0.8, 0.4, 1.0)),
			),
			ui.HStack(
				ui.Text("A simple reactive list with inline add and clear actions.").
					Font(ui.FontCallout).ForegroundStyleNamed("secondary"),
				ui.Spacer(),
			),
		).Spacing(4),
		ui.HStack(
			ui.TextField("New item...", l.input.Binding()).TextFieldStyle(ui.TextFieldStyleRoundedBorder).OnSubmit(l.add),
			ui.Button("Add", l.add).ButtonStyle(ui.ButtonStyleBorderedProminent),
		).Spacing(8),
		ui.DynamicView(l.items, func(items []task) ui.View {
			return summaryBar(len(items))
		}),
		ui.GroupBox("Items", ui.DynamicView(l.items, taskRows).FrameSize(440, 320)).FillWidth(),
		ui.HStack(
			ui.Text("Keep the list small and explicit. This example is about state, not data modeling.").
				Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
			ui.Spacer(),
			ui.Button("Clear All", l.clear).ButtonStyle(ui.ButtonStyleBordered).
				ForegroundStyle(ui.ColorRGBA(1, 0.35, 0.35, 1)),
		),
	).Spacing(12).Padding(20).MinFrame(500, 600)
}

func taskRows(items []task) ui.View {
	if len(items) == 0 {
		return ui.VStack(
			ui.Spacer(),
			ui.ImageSystem("tray").ForegroundStyleNamed("secondary").ImageScale(ui.ImageScaleLarge),
			ui.Text("Nothing queued").Font(ui.FontBody).ForegroundStyleNamed("secondary"),
			ui.Text("Add a task above to repopulate the list.").Font(ui.FontCaption).ForegroundStyleNamed("tertiary"),
			ui.Spacer(),
		).Spacing(8).Padding(36)
	}
	rows := make([]ui.Viewable, len(items))
	for i, item := range items {
		rows[i] = ui.HStack(
			ui.ZStack(
				ui.Circle().ForegroundStyle(ui.ColorRGBA(0.3, 0.6, 1.0, 0.16)).FrameSize(24, 24),
				ui.Text(rowOrdinal(i+1)).Font(ui.FontCaption).FontWeight(ui.WeightBold),
			),
			ui.Text(item.text).Font(ui.FontBody),
			ui.Spacer(),
		).Spacing(10).Padding(10).BackgroundStyle(ui.BackgroundRegularMaterial).CornerRadius(10).ID(item.id)
	}
	return ui.List(rows...)
}

// rowOrdinal keeps the original demo's single-character row marker.
func rowOrdinal(index int) string {
	return string(rune('0' + index))
}

func summaryBar(n int) ui.View {
	label := "Open items"
	if n == 1 {
		label = "Open item"
	}
	status := "Busy"
	if n == 0 {
		status = "Cleared"
	} else if n < 4 {
		status = "On track"
	}
	return ui.HStack(
		statCard("Count", ui.Textf("%d %s", n, label)),
		statCard("Status", ui.Text(status)),
	).Spacing(12).View
}

func statCard(label string, value ui.View) ui.View {
	return ui.VStack(
		ui.HStack(ui.Text(label).Font(ui.FontCaption).ForegroundStyleNamed("secondary"), ui.Spacer()),
		ui.HStack(value.Font(ui.FontCallout).FontWeight(ui.WeightSemibold), ui.Spacer()),
	).Spacing(4).Padding(12).BackgroundStyle(ui.BackgroundRegularMaterial).CornerRadius(10)
}

func main() {
	runtime.LockOSThread()
	list := newTodoList()
	if err := ui.Run(ui.App{
		Windows: []ui.WindowConfig{{
			Title: "Todo List", Width: 500, Height: 600, Centered: true, Render: list.view,
		}},
		StandardMenus: true,
	}); err != nil {
		log.Fatal(err)
	}
}
