//go:build darwin && arm64

// Command quiz demonstrates an interactive Go trivia game with animated
// transitions, scoring, and results using pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/tmc/swiftui"
)

type question struct {
	text    string
	options [4]string
	answer  int
}

var questions = []question{
	{text: "What keyword starts a new goroutine?", options: [4]string{"async", "go", "spawn", "thread"}, answer: 1},
	{text: "Which type is used for communication between goroutines?", options: [4]string{"pipe", "mutex", "channel", "queue"}, answer: 2},
	{text: "What is the zero value of a slice?", options: [4]string{"[]", "empty slice", "nil", "undefined"}, answer: 2},
	{text: "How many values can a map lookup return?", options: [4]string{"1", "2", "3", "depends on the map"}, answer: 1},
	{text: "What does defer do?", options: [4]string{"Cancels a function", "Delays execution until return", "Runs in a goroutine", "Skips the next line"}, answer: 1},
	{text: "Which interface has zero methods?", options: [4]string{"any", "io.Reader", "error", "fmt.Stringer"}, answer: 0},
	{text: "What package provides formatted I/O?", options: [4]string{"io", "os", "fmt", "bufio"}, answer: 2},
	{text: "When does init() run?", options: [4]string{"When called explicitly", "After main()", "Before main()", "On goroutine start"}, answer: 2},
	{text: "What is the error interface method?", options: [4]string{"Err() string", "Error() string", "String() error", "Message() string"}, answer: 1},
	{text: "How do you make a buffered channel of size 5?", options: [4]string{"make(chan int, 5)", "chan(int, 5)", "new(chan int, 5)", "chan int{5}"}, answer: 0},
}

type quizApp struct {
	screen      *swiftui.State[int]
	questionIdx *swiftui.State[int]
	score       *swiftui.State[int]
	selected    *swiftui.State[int]
	correctMask *swiftui.State[int]
	total       int

	mu        sync.Mutex
	answering bool
}

func newQuizApp() *quizApp {
	return &quizApp{
		screen:      swiftui.NewState(0),
		questionIdx: swiftui.NewState(0),
		score:       swiftui.NewState(0),
		selected:    swiftui.NewState(-1),
		correctMask: swiftui.NewState(0),
		total:       len(questions),
	}
}

func (a *quizApp) root() swiftui.View {
	return swiftui.AnimatedDynamicViewByValue(a.screen, swiftui.TransitionPush, func(s int) swiftui.View {
		switch s {
		case 0:
			return a.startScreen()
		case 1:
			return a.playScreen()
		default:
			return a.resultsScreen()
		}
	})
}

func main() {
	app := newQuizApp()
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Go Quiz",
			Width:  500,
			Height: 650,
			Root:   app.root(),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func (a *quizApp) startScreen() swiftui.View {
	return swiftui.VStack(
		swiftui.Spacer(),
		swiftui.ImageSystem("brain.head.profile").
			ForegroundStyle(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
			ImageScale(swiftui.ImageScaleLarge),
		swiftui.Text("Go Quiz").
			Font(swiftui.FontLargeTitle).
			FontWeight(swiftui.WeightBold),
		swiftui.Text("Test your Go knowledge").
			Font(swiftui.FontBody).
			ForegroundStyleNamed("secondary"),
		swiftui.Label(fmt.Sprintf("%d Questions", len(questions)), "list.number").
			Font(swiftui.FontCaption).
			ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Button("Start Quiz", func() {
			a.screen.Set(1)
		}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
			ControlSize(swiftui.ControlSizeLarge).
			KeyboardShortcut(swiftui.KeyReturn, swiftui.ModifierNone),
		swiftui.Spacer(),
	).Spacing(16).Padding(30)
}

func (a *quizApp) playScreen() swiftui.View {
	return swiftui.DynamicView(a.questionIdx, func(qi int) swiftui.View {
		if qi < 0 || qi >= a.total {
			return swiftui.Empty()
		}
		q := questions[qi]
		return swiftui.DynamicView(a.selected, func(sel int) swiftui.View {
			answered := sel >= 0
			return swiftui.VStack(
				swiftui.ProgressViewValue(float64(qi+1), float64(a.total)).
					Tint(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)),
				swiftui.HStack(
					swiftui.Textf("Question %d of %d", qi+1, a.total).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
					swiftui.Textf("Score: %d/%d", a.score.Get(), qi).
						Font(swiftui.FontCaption).
						FontWeight(swiftui.WeightMedium),
				),
				swiftui.Text(q.text).
					Font(swiftui.FontTitle2).
					FontWeight(swiftui.WeightSemibold).
					FillWidth(),
				swiftui.Spacer(),
				a.answerButton(q, 0, sel, answered, qi),
				a.answerButton(q, 1, sel, answered, qi),
				a.answerButton(q, 2, sel, answered, qi),
				a.answerButton(q, 3, sel, answered, qi),
				swiftui.Spacer(),
			).Spacing(12).Padding(30)
		})
	})
}

func (a *quizApp) answerButton(q question, idx, sel int, answered bool, qi int) swiftui.View {
	label := fmt.Sprintf("  %s  %s", string(rune('A'+idx)), q.options[idx])
	if answered {
		switch idx {
		case q.answer:
			label = "  \u2713  " + q.options[idx]
		case sel:
			label = "  \u2717  " + q.options[idx]
		}
	}

	btn := swiftui.Button(label, func() {
		a.mu.Lock()
		if a.answering {
			a.mu.Unlock()
			return
		}
		a.answering = true
		a.mu.Unlock()

		a.selected.Set(idx)
		if idx == q.answer {
			a.score.Update(func(v int) int { return v + 1 })
			a.correctMask.Update(func(v int) int { return v | (1 << qi) })
		}

		go func() {
			time.Sleep(1500 * time.Millisecond)
			a.selected.Set(-1)
			if qi+1 >= a.total {
				a.screen.Set(2)
			} else {
				a.questionIdx.Set(qi + 1)
			}
			a.mu.Lock()
			a.answering = false
			a.mu.Unlock()
		}()
	}).ButtonStyle(swiftui.ButtonStyleBordered).
		ControlSize(swiftui.ControlSizeLarge).
		FillWidth().
		Disabled(answered).
		KeyboardShortcut(swiftui.KeyChar(rune('1'+idx)), swiftui.ModifierNone)

	if answered && idx == q.answer {
		btn = btn.ForegroundStyle(swiftui.ColorRGBA(0.2, 0.75, 0.3, 1.0))
	} else if answered && idx == sel {
		btn = btn.ForegroundStyle(swiftui.ColorRGBA(0.9, 0.25, 0.2, 1.0))
	}
	return btn
}

func buildScoreRing(pct float64) *swiftui.CanvasState {
	ops := swiftui.NewCanvasOps()
	track := swiftui.NewPath().Arc(60, 60, 52, 0, 2*math.Pi, false)
	ops.Stroke(track, swiftui.RGBA{Red: 0.85, Green: 0.85, Blue: 0.85, Alpha: 0.3}, 8, nil)
	clamped := min(max(pct, 0), 1)
	if clamped > 0 {
		start := -math.Pi / 2
		end := start + 2*math.Pi*clamped
		arc := swiftui.NewPath().Arc(60, 60, 52, start, end, false)
		ops.Stroke(arc, swiftui.RGBA{
			Red:   scoreColor(pct, 0),
			Green: scoreColor(pct, 1),
			Blue:  scoreColor(pct, 2),
			Alpha: 1.0,
		}, 8, nil)
	}
	return swiftui.NewCanvasState(ops)
}

func (a *quizApp) resultsScreen() swiftui.View {
	s := a.score.Get()
	pct := float64(s) / float64(a.total)
	grade := gradeFor(pct)
	pctText := fmt.Sprintf("%d%%", int(math.Round(pct*100)))

	resultRows := make([]swiftui.Viewable, a.total)
	mask := a.correctMask.Get()
	for i := range a.total {
		correct := (mask & (1 << i)) != 0
		dot := "\u25cf"
		c := swiftui.ColorRGBA(0.9, 0.25, 0.2, 1.0)
		if correct {
			c = swiftui.ColorRGBA(0.2, 0.75, 0.3, 1.0)
		}
		resultRows[i] = swiftui.HStack(
			swiftui.Text(dot).ForegroundStyle(c),
			swiftui.Textf(" Q%d: %s", i+1, questions[i].text).Font(swiftui.FontCaption),
			swiftui.Spacer(),
		)
	}

	sc := swiftui.ColorRGBA(scoreColor(pct, 0), scoreColor(pct, 1), scoreColor(pct, 2), 1.0)
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.Spacer(),
			swiftui.ZStack(
				swiftui.Canvas(buildScoreRing(pct), 120, 120),
				swiftui.VStack(
					swiftui.Text(pctText).Font(swiftui.FontTitle).FontWeight(swiftui.WeightBold),
					swiftui.Text(grade).Font(swiftui.FontLargeTitle).FontWeight(swiftui.WeightHeavy).ForegroundStyle(sc),
				),
			),
			swiftui.Textf("%d out of %d correct", s, a.total).
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Divider(),
			swiftui.Text("Results").Font(swiftui.FontHeadline).FontWeight(swiftui.WeightMedium),
			swiftui.VStack(resultRows...).Spacing(4),
			swiftui.Spacer(),
			swiftui.Button("Play Again", func() {
				a.score.Set(0)
				a.correctMask.Set(0)
				a.questionIdx.Set(0)
				a.selected.Set(-1)
				a.mu.Lock()
				a.answering = false
				a.mu.Unlock()
				a.screen.Set(0)
			}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
				ControlSize(swiftui.ControlSizeLarge).
				KeyboardShortcut(swiftui.KeyReturn, swiftui.ModifierNone),
			swiftui.Spacer(),
		).Spacing(16).Padding(30),
	).View
}

func gradeFor(pct float64) string {
	switch {
	case pct >= 0.9:
		return "A"
	case pct >= 0.8:
		return "B"
	case pct >= 0.7:
		return "C"
	case pct >= 0.6:
		return "D"
	default:
		return "F"
	}
}

func scoreColor(pct float64, component int) float64 {
	colors := [3][3]float64{
		{0.2, 0.75, 0.3},
		{0.95, 0.65, 0.15},
		{0.9, 0.25, 0.2},
	}
	idx := 0
	if pct < 0.7 {
		idx = 1
	}
	if pct < 0.4 {
		idx = 2
	}
	return colors[idx][component]
}
