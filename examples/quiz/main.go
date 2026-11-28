//go:build darwin && arm64

// Command quiz demonstrates an interactive Go trivia game with animated
// transitions, scoring, and results using pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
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

func main() {
	screen := swiftui.NewState(0)
	questionIdx := swiftui.NewState(0)
	score := swiftui.NewState(0)
	selected := swiftui.NewState(-1)
	correctMask := swiftui.NewState(0)
	total := len(questions)

	var mu sync.Mutex
	answering := false

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Go Quiz",
			Width:  500,
			Height: 650,
			Root: swiftui.AnimatedDynamicViewByValue(screen, swiftui.TransitionPush, func(s int) swiftui.View {
				switch s {
				case 0:
					return startScreen(screen)
				case 1:
					return playScreen(questionIdx, score, selected, screen, correctMask, total, &mu, &answering)
				default:
					return resultsScreen(score, correctMask, screen, questionIdx, selected, total, &mu, &answering)
				}
			}),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func startScreen(screen *swiftui.State[int]) swiftui.View {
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
			screen.Set(1)
		}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
			ControlSize(swiftui.ControlSizeLarge),
		swiftui.Spacer(),
	).Spacing(16).Padding(30)
}

func playScreen(
	questionIdx, score, selected, screen, correctMask *swiftui.State[int],
	total int,
	mu *sync.Mutex, answering *bool,
) swiftui.View {
	return swiftui.DynamicView(questionIdx, func(qi int) swiftui.View {
		if qi >= total {
			screen.Set(2)
			return swiftui.Empty()
		}
		q := questions[qi]
		return swiftui.DynamicView(selected, func(sel int) swiftui.View {
			answered := sel >= 0
			return swiftui.VStack(
				swiftui.ProgressViewValue(float64(qi+1), float64(total)).
					Tint(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)),
				swiftui.HStack(
					swiftui.Textf("Question %d of %d", qi+1, total).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
					swiftui.Textf("Score: %d/%d", score.Get(), qi).
						Font(swiftui.FontCaption).
						FontWeight(swiftui.WeightMedium),
				),
				swiftui.Text(q.text).
					Font(swiftui.FontTitle2).
					FontWeight(swiftui.WeightSemibold).
					FillWidth(),
				swiftui.Spacer(),
				answerButton(q, 0, sel, answered, q.answer, score, selected, questionIdx, correctMask, qi, mu, answering),
				answerButton(q, 1, sel, answered, q.answer, score, selected, questionIdx, correctMask, qi, mu, answering),
				answerButton(q, 2, sel, answered, q.answer, score, selected, questionIdx, correctMask, qi, mu, answering),
				answerButton(q, 3, sel, answered, q.answer, score, selected, questionIdx, correctMask, qi, mu, answering),
				swiftui.Spacer(),
			).Spacing(12).Padding(30)
		})
	})
}

func answerButton(
	q question, idx, sel int, answered bool, correct int,
	score, selected, questionIdx, correctMask *swiftui.State[int],
	qi int,
	mu *sync.Mutex, answering *bool,
) swiftui.View {
	label := fmt.Sprintf("  %s  %s", string(rune('A'+idx)), q.options[idx])
	if answered {
		if idx == correct {
			label = "  \u2713  " + q.options[idx]
		} else if idx == sel {
			label = "  \u2717  " + q.options[idx]
		}
	}

	btn := swiftui.Button(label, func() {
		mu.Lock()
		if *answering {
			mu.Unlock()
			return
		}
		*answering = true
		mu.Unlock()

		selected.Set(idx)
		if idx == correct {
			score.Update(func(v int) int { return v + 1 })
			correctMask.Update(func(v int) int { return v | (1 << qi) })
		}

		go func() {
			time.Sleep(1500 * time.Millisecond)
			selected.Set(-1)
			questionIdx.Set(qi + 1)
			mu.Lock()
			*answering = false
			mu.Unlock()
		}()
	}).ButtonStyle(swiftui.ButtonStyleBordered).
		ControlSize(swiftui.ControlSizeLarge).
		FillWidth().
		Disabled(answered)

	if answered && idx == correct {
		btn = btn.ForegroundStyle(swiftui.ColorRGBA(0.2, 0.75, 0.3, 1.0))
	} else if answered && idx == sel {
		btn = btn.ForegroundStyle(swiftui.ColorRGBA(0.9, 0.25, 0.2, 1.0))
	}
	return btn
}

func resultsScreen(
	score, correctMask, screen, questionIdx, selected *swiftui.State[int],
	total int,
	mu *sync.Mutex, answering *bool,
) swiftui.View {
	s := score.Get()
	pct := float64(s) / float64(total)
	grade := gradeFor(pct)
	pctText := fmt.Sprintf("%d%%", int(pct*100))

	resultRows := make([]swiftui.Viewable, total)
	mask := correctMask.Get()
	for i := 0; i < total; i++ {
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
				swiftui.Circle().Stroke(swiftui.ColorRGBA(0.85, 0.85, 0.85, 0.3), 8).FrameSize(120, 120),
				swiftui.Circle().Stroke(sc, 8).FrameSize(120, 120),
				swiftui.VStack(
					swiftui.Text(pctText).Font(swiftui.FontTitle).FontWeight(swiftui.WeightBold),
					swiftui.Text(grade).Font(swiftui.FontLargeTitle).FontWeight(swiftui.WeightHeavy).ForegroundStyle(sc),
				),
			),
			swiftui.Textf("%d out of %d correct", s, total).
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightSemibold),
			swiftui.Divider(),
			swiftui.Text("Results").Font(swiftui.FontHeadline).FontWeight(swiftui.WeightMedium),
			swiftui.VStack(resultRows...).Spacing(4),
			swiftui.Spacer(),
			swiftui.Button("Play Again", func() {
				score.Set(0)
				correctMask.Set(0)
				questionIdx.Set(0)
				selected.Set(-1)
				mu.Lock()
				*answering = false
				mu.Unlock()
				screen.Set(0)
			}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
				ControlSize(swiftui.ControlSizeLarge),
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
