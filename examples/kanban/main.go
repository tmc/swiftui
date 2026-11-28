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
	Title       string
	Description string
	Priority    Priority
	CreatedAt   time.Time
}

var (
	mu      sync.Mutex
	columns = [3][]Card{
		{
			{Title: "Design mockups", Description: "Create wireframes for new feature", Priority: PriorityHigh, CreatedAt: time.Now()},
			{Title: "Write tests", Description: "Add unit tests for auth module", Priority: PriorityMedium, CreatedAt: time.Now()},
		},
		{
			{Title: "API endpoints", Description: "Implement REST handlers", Priority: PriorityHigh, CreatedAt: time.Now()},
		},
		{
			{Title: "Setup CI", Description: "Configure GitHub Actions", Priority: PriorityLow, CreatedAt: time.Now()},
		},
	}
)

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

func main() {
	versions := [3]*swiftui.State[int]{
		swiftui.NewState(0),
		swiftui.NewState(0),
		swiftui.NewState(0),
	}
	sheetCol := swiftui.NewState(-1)
	sheetPresented := swiftui.NewState(false)
	titleInput := swiftui.NewState("")
	descInput := swiftui.NewState("")
	priorityPick := swiftui.NewState(1)
	totalState := swiftui.NewState(0)

	headerColors := [3][3]float64{
		{0.3, 0.55, 0.95},
		{0.9, 0.6, 0.2},
		{0.3, 0.75, 0.45},
	}

	bumpStats := func() {
		totalState.Update(func(v int) int { return v + 1 })
	}

	var cols []swiftui.Viewable
	for i := 0; i < 3; i++ {
		col := i
		cols = append(cols, buildColumn(col, headerColors[col], versions, sheetCol, sheetPresented, bumpStats))
	}

	sheetContent := swiftui.DynamicView(sheetCol, func(colIdx int) swiftui.View {
		if colIdx < 0 || colIdx > 2 {
			return swiftui.Empty()
		}
		return swiftui.VStack(
			swiftui.Textf("Add Card to %s", columnNames[colIdx]).
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightBold),
			swiftui.TextField("Title", titleInput.Binding()),
			swiftui.TextField("Description", descInput.Binding()),
			swiftui.Picker("Priority", priorityPick.Binding(),
				swiftui.Text("High").Tag(0),
				swiftui.Text("Medium").Tag(1),
				swiftui.Text("Low").Tag(2),
			).PickerStyle(swiftui.PickerStyleSegmented),
			swiftui.HStack(
				swiftui.Button("Cancel", func() {
					sheetPresented.Set(false)
				}).ButtonStyle(swiftui.ButtonStyleBordered),
				swiftui.Button("Create", func() {
					t := titleInput.Get()
					if t == "" {
						return
					}
					d := descInput.Get()
					p := Priority(priorityPick.Get())
					mu.Lock()
					columns[colIdx] = append(columns[colIdx], Card{
						Title:       t,
						Description: d,
						Priority:    p,
						CreatedAt:   time.Now(),
					})
					mu.Unlock()
					titleInput.Set("")
					descInput.Set("")
					priorityPick.Set(1)
					versions[colIdx].Update(func(v int) int { return v + 1 })
					bumpStats()
					sheetPresented.Set(false)
				}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
			).Spacing(12),
			swiftui.Spacer(),
		).Spacing(16).Padding(24).FrameSize(350, 300)
	})

	statsView := swiftui.DynamicView(totalState, func(_ int) swiftui.View {
		mu.Lock()
		counts := [3]int{len(columns[0]), len(columns[1]), len(columns[2])}
		total := counts[0] + counts[1] + counts[2]
		mu.Unlock()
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

	board := swiftui.VStack(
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
	).Sheet(sheetPresented.Binding(), sheetContent)

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Kanban Board",
			Width:  900,
			Height: 600,
			Root:   board,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func buildColumn(col int, hc [3]float64, versions [3]*swiftui.State[int], sheetCol *swiftui.State[int], sheetPresented *swiftui.State[bool], bumpStats func()) swiftui.View {
	header := swiftui.VStack(
		swiftui.HStack(
			swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(hc[0], hc[1], hc[2], 1)).FrameSize(10, 10),
			swiftui.Text(columnNames[col]).
				Font(swiftui.FontHeadline).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Spacer(),
			swiftui.ButtonView(swiftui.ImageSystem("plus.circle.fill"), func() {
				sheetCol.Set(col)
				sheetPresented.Set(true)
			}).Help(fmt.Sprintf("Add card to %s", columnNames[col])),
		),
	).Padding(10).BackgroundColor(swiftui.ColorRGBA(hc[0], hc[1], hc[2], 0.12)).CornerRadius(8)

	cardList := swiftui.ScrollView(
		swiftui.AnimatedDynamicViewByValue(versions[col], swiftui.TransitionOpacity, func(_ int) swiftui.View {
			mu.Lock()
			snapshot := make([]Card, len(columns[col]))
			copy(snapshot, columns[col])
			mu.Unlock()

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
			for ci, card := range snapshot {
				rows = append(rows, buildCard(card, col, ci, versions, bumpStats))
			}
			return swiftui.VStack(rows...).Spacing(8).View
		}),
	)

	return swiftui.VStack(
		header,
		cardList,
	).FillSize()
}

func buildCard(card Card, col, idx int, versions [3]*swiftui.State[int], bumpStats func()) swiftui.View {
	pr, pg, pb := priorityColor(card.Priority)
	timeStr := card.CreatedAt.Format("3:04 PM")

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
		BackgroundColor(swiftui.ColorRGBA(0.2, 0.2, 0.22, 0.6)).
		CornerRadius(8).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.15), 3, 0, 1)

	var menuItems []swiftui.Viewable
	if col < 2 {
		targetCol := col + 1
		cardIdx := idx
		menuItems = append(menuItems,
			swiftui.Button(fmt.Sprintf("Move to %s →", columnNames[targetCol]), func() {
				moveCard(col, targetCol, cardIdx, versions, bumpStats)
			}),
		)
	}
	if col > 0 {
		targetCol := col - 1
		cardIdx := idx
		menuItems = append(menuItems,
			swiftui.Button(fmt.Sprintf("← Move to %s", columnNames[targetCol]), func() {
				moveCard(col, targetCol, cardIdx, versions, bumpStats)
			}),
		)
	}
	cardIdx := idx
	menuItems = append(menuItems,
		swiftui.Divider(),
		swiftui.Button("Delete", func() {
			mu.Lock()
			if cardIdx < len(columns[col]) {
				columns[col] = append(columns[col][:cardIdx], columns[col][cardIdx+1:]...)
			}
			mu.Unlock()
			versions[col].Update(func(v int) int { return v + 1 })
			bumpStats()
		}).ForegroundStyle(swiftui.ColorRGBA(0.9, 0.3, 0.3, 1)),
	)

	contextMenu := swiftui.VStack(menuItems...)
	if col == 2 {
		return cardView.Opacity(0.7).ContextMenu(contextMenu)
	}
	return cardView.ContextMenu(contextMenu)
}

func moveCard(from, to, idx int, versions [3]*swiftui.State[int], bumpStats func()) {
	mu.Lock()
	if idx >= len(columns[from]) {
		mu.Unlock()
		return
	}
	card := columns[from][idx]
	columns[from] = append(columns[from][:idx], columns[from][idx+1:]...)
	columns[to] = append(columns[to], card)
	mu.Unlock()
	versions[from].Update(func(v int) int { return v + 1 })
	versions[to].Update(func(v int) int { return v + 1 })
	bumpStats()
}
