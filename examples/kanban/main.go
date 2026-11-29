//go:build darwin && arm64

// Command kanban demonstrates a three-column Kanban board with card management.
package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/tmc/swiftui"
)

type Priority int

const (
	PriorityHigh Priority = iota
	PriorityMedium
	PriorityLow
)

type Card struct {
	ID          int
	Title       string
	Description string
	Priority    Priority
	CreatedAt   time.Time
}

func priorityColor(p Priority) (r, g, b float64) {
	switch p {
	case PriorityHigh:
		return 0.9, 0.3, 0.3
	case PriorityMedium:
		return 0.9, 0.6, 0.2
	default:
		return 0.3, 0.8, 0.4
	}
}

func priorityLabel(p Priority) string {
	switch p {
	case PriorityHigh:
		return "High"
	case PriorityMedium:
		return "Medium"
	default:
		return "Low"
	}
}

var columnNames = [3]string{"To Do", "In Progress", "Done"}

type kanbanApp struct {
	mu      sync.Mutex
	nextID  int
	columns [3][]Card

	versions       [3]*swiftui.State[int]
	sheetCol       *swiftui.State[int]
	sheetPresented *swiftui.State[bool]
	titleInput     *swiftui.State[string]
	descInput      *swiftui.State[string]
	priorityPick   *swiftui.State[int]
	totalState     *swiftui.State[int]
}

func newKanbanApp() *kanbanApp {
	now := time.Now()
	return &kanbanApp{
		nextID: 5,
		columns: [3][]Card{
			{
				{ID: 1, Title: "Design mockups", Description: "Create wireframes for new feature", Priority: PriorityHigh, CreatedAt: now},
				{ID: 2, Title: "Write tests", Description: "Add unit tests for auth module", Priority: PriorityMedium, CreatedAt: now},
			},
			{
				{ID: 3, Title: "API endpoints", Description: "Implement REST handlers", Priority: PriorityHigh, CreatedAt: now},
			},
			{
				{ID: 4, Title: "Setup CI", Description: "Configure GitHub Actions", Priority: PriorityLow, CreatedAt: now},
			},
		},
		versions: [3]*swiftui.State[int]{
			swiftui.NewState(0),
			swiftui.NewState(0),
			swiftui.NewState(0),
		},
		sheetCol:       swiftui.NewState(-1),
		sheetPresented: swiftui.NewState(false),
		titleInput:     swiftui.NewState(""),
		descInput:      swiftui.NewState(""),
		priorityPick:   swiftui.NewState(1),
		totalState:     swiftui.NewState(0),
	}
}

func (a *kanbanApp) bumpStats() {
	a.totalState.Update(func(v int) int { return v + 1 })
}

func (a *kanbanApp) addCard(col int, title, desc string, p Priority) {
	a.mu.Lock()
	card := Card{
		ID:          a.nextID,
		Title:       title,
		Description: desc,
		Priority:    p,
		CreatedAt:   time.Now(),
	}
	a.nextID++
	a.columns[col] = append(a.columns[col], card)
	a.mu.Unlock()
	a.versions[col].Update(func(v int) int { return v + 1 })
	a.bumpStats()
}

func (a *kanbanApp) moveCardByID(from, to, cardID int) {
	a.mu.Lock()
	idx := -1
	for i, c := range a.columns[from] {
		if c.ID == cardID {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.mu.Unlock()
		return
	}
	card := a.columns[from][idx]
	a.columns[from] = append(a.columns[from][:idx], a.columns[from][idx+1:]...)
	a.columns[to] = append(a.columns[to], card)
	a.mu.Unlock()
	a.versions[from].Update(func(v int) int { return v + 1 })
	a.versions[to].Update(func(v int) int { return v + 1 })
	a.bumpStats()
}

func (a *kanbanApp) deleteCardByID(col, cardID int) {
	a.mu.Lock()
	idx := -1
	for i, c := range a.columns[col] {
		if c.ID == cardID {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.mu.Unlock()
		return
	}
	a.columns[col] = append(a.columns[col][:idx], a.columns[col][idx+1:]...)
	a.mu.Unlock()
	a.versions[col].Update(func(v int) int { return v + 1 })
	a.bumpStats()
}

func (a *kanbanApp) root() swiftui.View {
	headerColors := [3][3]float64{
		{0.3, 0.55, 0.95},
		{0.9, 0.6, 0.2},
		{0.3, 0.75, 0.45},
	}

	cols := make([]swiftui.Viewable, 3)
	for col := range 3 {
		cols[col] = a.buildColumn(col, headerColors[col])
	}

	sheetContent := swiftui.DynamicView(a.sheetCol, func(colIdx int) swiftui.View {
		if colIdx < 0 || colIdx > 2 {
			return swiftui.Empty()
		}
		return swiftui.VStack(
			swiftui.Textf("Add Card to %s", columnNames[colIdx]).
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightBold),
			swiftui.TextField("Title", a.titleInput.Binding()),
			swiftui.TextField("Description", a.descInput.Binding()),
			swiftui.Picker("Priority", a.priorityPick.Binding(),
				swiftui.Text("High").Tag(0),
				swiftui.Text("Medium").Tag(1),
				swiftui.Text("Low").Tag(2),
			).PickerStyle(swiftui.PickerStyleSegmented),
			swiftui.HStack(
				swiftui.Button("Cancel", func() {
					a.sheetPresented.Set(false)
				}).ButtonStyle(swiftui.ButtonStyleBordered).
					KeyboardShortcut(swiftui.KeyEscape, swiftui.ModifierNone),
				swiftui.Button("Create", func() {
					t := a.titleInput.Get()
					if t == "" {
						return
					}
					d := a.descInput.Get()
					p := Priority(a.priorityPick.Get())
					a.addCard(colIdx, t, d, p)
					a.titleInput.Set("")
					a.descInput.Set("")
					a.priorityPick.Set(1)
					a.sheetPresented.Set(false)
				}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
					KeyboardShortcut(swiftui.KeyReturn, swiftui.ModifierNone),
			).Spacing(12),
			swiftui.Spacer(),
		).Spacing(16).Padding(24).FrameSize(350, 300)
	})

	statsView := swiftui.DynamicView(a.totalState, func(_ int) swiftui.View {
		a.mu.Lock()
		counts := [3]int{len(a.columns[0]), len(a.columns[1]), len(a.columns[2])}
		total := counts[0] + counts[1] + counts[2]
		a.mu.Unlock()
		return swiftui.HStack(
			swiftui.Label(fmt.Sprintf("%d cards total", total), "rectangle.stack.fill").
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
			swiftui.Label(fmt.Sprintf("%d to do", counts[0]), "circle.fill").
				Font(swiftui.FontCaption).
				ForegroundStyle(swiftui.ColorRGBA(0.3, 0.55, 0.95, 1)),
			swiftui.Label(fmt.Sprintf("%d active", counts[1]), "circle.fill").
				Font(swiftui.FontCaption).
				ForegroundStyle(swiftui.ColorRGBA(0.9, 0.6, 0.2, 1)),
			swiftui.Label(fmt.Sprintf("%d done", counts[2]), "circle.fill").
				Font(swiftui.FontCaption).
				ForegroundStyle(swiftui.ColorRGBA(0.3, 0.75, 0.45, 1)),
		).Padding(12)
	})

	return swiftui.VStack(
		swiftui.HStack(
			swiftui.Label("Kanban Board", "square.grid.3x1.below.line.grid.1x2.fill").
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightBold),
			swiftui.Spacer(),
		).Padding(16),
		swiftui.Divider(),
		swiftui.HStack(cols...).Spacing(12).Padding(12).FillSize(),
		swiftui.Divider(),
		statsView,
	).Sheet(a.sheetPresented.Binding(), sheetContent)
}

func (a *kanbanApp) buildColumn(col int, hc [3]float64) swiftui.View {
	header := swiftui.VStack(
		swiftui.HStack(
			swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(hc[0], hc[1], hc[2], 1)).FrameSize(10, 10),
			swiftui.Text(columnNames[col]).
				Font(swiftui.FontHeadline).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Spacer(),
			swiftui.ButtonView(swiftui.ImageSystem("plus.circle.fill"), func() {
				a.sheetCol.Set(col)
				a.sheetPresented.Set(true)
			}).Help(fmt.Sprintf("Add card to %s", columnNames[col])),
		),
	).Padding(10).BackgroundColor(swiftui.ColorRGBA(hc[0], hc[1], hc[2], 0.12)).CornerRadius(8)

	cardList := swiftui.ScrollView(
		swiftui.AnimatedDynamicViewByValue(a.versions[col], swiftui.TransitionOpacity, func(_ int) swiftui.View {
			a.mu.Lock()
			snapshot := make([]Card, len(a.columns[col]))
			copy(snapshot, a.columns[col])
			a.mu.Unlock()

			if len(snapshot) == 0 {
				return swiftui.VStack(
					swiftui.Spacer(),
					swiftui.ImageSystem("tray").
						ForegroundStyleNamed("secondary").
						ImageScale(swiftui.ImageScaleLarge),
					swiftui.Text("No cards").
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				).Padding(20)
			}

			var rows []swiftui.Viewable
			for _, card := range snapshot {
				rows = append(rows, a.buildCard(card, col))
			}
			return swiftui.VStack(rows...).Spacing(8).View
		}),
	)

	return swiftui.VStack(
		header,
		cardList,
	).FillSize()
}

func (a *kanbanApp) buildCard(card Card, col int) swiftui.View {
	pr, pg, pb := priorityColor(card.Priority)
	timeStr := card.CreatedAt.Format("3:04 PM")
	cardID := card.ID

	cardView := swiftui.VStack(
		swiftui.HStack(
			swiftui.Text(card.Title).
				Font(swiftui.FontBody).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Spacer(),
			swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(pr, pg, pb, 1)).FrameSize(8, 8),
		),
		swiftui.Text(card.Description).
			Font(swiftui.FontCaption).
			ForegroundStyleNamed("secondary"),
		swiftui.HStack(
			swiftui.Text(priorityLabel(card.Priority)).
				Font(swiftui.FontCaption2).
				ForegroundStyle(swiftui.ColorRGBA(pr, pg, pb, 1)),
			swiftui.Spacer(),
			swiftui.Label(timeStr, "clock").
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("tertiary"),
		),
	).Spacing(4).Padding(10).
		BackgroundStyle(swiftui.BackgroundRegularMaterial).
		CornerRadius(8).
		Overlay(swiftui.RoundedRectangle(8).Stroke(swiftui.ColorRGBA(0.5, 0.5, 0.5, 0.2), 1)).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.1), 2, 0, 1).
		ID(cardID)

	var menuItems []swiftui.Viewable
	if col < 2 {
		targetCol := col + 1
		menuItems = append(menuItems,
			swiftui.Button(fmt.Sprintf("Move to %s →", columnNames[targetCol]), func() {
				a.moveCardByID(col, targetCol, cardID)
			}),
		)
	}
	if col > 0 {
		targetCol := col - 1
		menuItems = append(menuItems,
			swiftui.Button(fmt.Sprintf("← Move to %s", columnNames[targetCol]), func() {
				a.moveCardByID(col, targetCol, cardID)
			}),
		)
	}
	menuItems = append(menuItems,
		swiftui.Divider(),
		swiftui.Button("Delete", func() {
			a.deleteCardByID(col, cardID)
		}).ForegroundStyle(swiftui.ColorRGBA(0.9, 0.3, 0.3, 1)),
	)

	contextMenu := swiftui.VStack(menuItems...)
	if col == 2 {
		return cardView.Opacity(0.75).ContextMenu(contextMenu)
	}
	return cardView.ContextMenu(contextMenu)
}

func main() {
	app := newKanbanApp()
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Kanban Board",
			Width:  900,
			Height: 600,
			Root:   app.root(),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}
