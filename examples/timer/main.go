//go:build darwin && arm64

// Command timer shows a Go ticker driving reactive SwiftUI updates.
package main

import (
	"fmt"
	"log"
	"time"

	ui "github.com/tmc/swiftui"
)

const windowID = "timer"

type timerState struct {
	elapsed int
	running bool
}

// The controls and dispatched ticks update state on the AppKit main thread.
type timer struct {
	state *ui.State[timerState]
	stop  chan struct{}
}

func newTimer() *timer {
	return &timer{state: ui.NewState(timerState{})}
}

func (t *timer) start() {
	if t.stop != nil {
		return
	}
	stop := make(chan struct{})
	t.stop = stop
	t.state.Update(func(state timerState) timerState {
		state.running = true
		return state
	})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if err := ui.WithWindowAnimation(windowID, ui.AnimationEaseInOut, func() {
					t.tick(stop)
				}); err != nil {
					return
				}
			}
		}
	}()
}

func (t *timer) tick(stop chan struct{}) {
	if t.stop != stop || stop == nil {
		return
	}
	t.state.Update(func(state timerState) timerState {
		state.elapsed++
		return state
	})
}

func (t *timer) halt() {
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
	}
	t.state.Update(func(state timerState) timerState {
		state.running = false
		return state
	})
}

func (t *timer) reset() {
	// Reset remains available before the application has created its window.
	if err := ui.WithWindowAnimation(windowID, ui.AnimationEaseInOut, t.clear); err != nil {
		t.clear()
	}
}

func (t *timer) clear() {
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
	}
	t.state.Set(timerState{})
}

func main() {
	ui.Main(func() {
		t := newTimer()
		defer t.halt()
		if err := ui.Run(ui.App{
			StandardMenus: true,
			Windows: []ui.WindowConfig{{
				ID: windowID, Title: "Timer", Width: 380, Height: 430, Render: t.render,
			}},
		}); err != nil {
			log.Fatal(err)
		}
	})
}

func (t *timer) render() ui.Viewable {
	state := t.state.Get()
	status, hint := "Idle", "Ready for a fresh run"
	statusColor := ui.ColorRGB(0.55, 0.58, 0.62)
	action := ui.Button("Start", t.start)
	if state.running {
		status = "Running"
		statusColor = ui.ColorRGB(0.3, 0.8, 0.4)
		action = ui.Button("Stop", t.halt).Tint(ui.ColorRGB(0.9, 0.3, 0.3))
	}
	if state.elapsed != 0 {
		hint = fmt.Sprintf("%d seconds elapsed", state.elapsed)
	}
	clamped := min(float64(state.elapsed), 60)
	return ui.VStack(
		ui.HStack(
			ui.VStack(
				ui.Text("Timer").Font(ui.FontTitle3).FontWeight(ui.WeightBold).FillWidthAligned(ui.AlignLeading),
				ui.Text("A one-minute reactive timer driven by a Go ticker.").
					Font(ui.FontCaption).ForegroundStyleNamed("secondary").FillWidthAligned(ui.AlignLeading),
			).Spacing(4).FillWidth(),
			ui.Label(status, "circle.fill").Font(ui.FontCaption).ForegroundStyle(statusColor),
		),
		ui.VStack(
			ui.ZStack(
				ui.Circle().ForegroundStyle(ui.ColorRGBA(0.2, 0.45, 0.9, 0.12)).FrameSize(210, 210),
				ui.Textf("%02d:%02d", state.elapsed/60, state.elapsed%60).
					Font(ui.FontSystemDesign(64, ui.WeightBold, ui.FontDesignRounded)).MonospacedDigit(),
			),
			ui.ProgressViewValue(clamped, 60).Tint(ui.ColorRGB(0.2, 0.6, 1)),
			ui.Text(hint).Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		).Spacing(10).Padding(16).BackgroundStyle(ui.BackgroundRegularMaterial).CornerRadius(18),
		ui.HStack(
			timerStatCard("Target", "60s"),
			timerStatCard("Remaining", fmt.Sprintf("%ds", max(0, 60-state.elapsed))),
		).Spacing(12),
		ui.HStack(
			action.ControlSize(ui.ControlSizeLarge).
				ButtonStyle(ui.ButtonStyleBorderedProminent).
				KeyboardShortcut(ui.KeySpace, ui.ModifierNone),
			ui.Button("Reset", t.reset).
				ControlSize(ui.ControlSizeLarge).
				ButtonStyle(ui.ButtonStyleBordered).
				KeyboardShortcut(ui.KeyChar('r'), ui.ModifierCommand),
		).Spacing(12),
	).Spacing(16).Padding(30)
}

func timerStatCard(label, value string) ui.View {
	return ui.VStack(
		ui.Text(label).Font(ui.FontCaption).ForegroundStyleNamed("secondary").FillWidthAligned(ui.AlignLeading),
		ui.Text(value).Font(ui.FontCallout).FontWeight(ui.WeightSemibold).MonospacedDigit().FillWidthAligned(ui.AlignLeading),
	).Spacing(4).Padding(12).BackgroundStyle(ui.BackgroundRegularMaterial).CornerRadius(14)
}
