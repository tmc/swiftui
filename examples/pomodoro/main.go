//go:build darwin && arm64

// Command pomodoro demonstrates a Pomodoro technique timer built with pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/tmc/swiftui"
)

const (
	modeWork       = 0
	modeShortBreak = 1
	modeLongBreak  = 2
)

func modeDuration(mode int) int {
	switch mode {
	case modeShortBreak:
		return 5 * 60
	case modeLongBreak:
		return 15 * 60
	default:
		return 25 * 60
	}
}

func modeLabel(mode int) string {
	switch mode {
	case modeShortBreak:
		return "Short Break"
	case modeLongBreak:
		return "Long Break"
	default:
		return "Work"
	}
}

func main() {
	mode := swiftui.NewState(modeWork)
	seconds := swiftui.NewState(modeDuration(modeWork))
	progress := swiftui.NewState(0.0)
	running := swiftui.NewState(false)
	sessions := swiftui.NewState(0)

	var stop atomic.Bool
	var autoStartToken atomic.Uint64
	var startTimer func()
	cancelAutoStart := func() {
		autoStartToken.Add(1)
	}
	updateMenuLabel := func(secs int) {
		swiftui.UpdateMenuBarLabelStyled(
			fmt.Sprintf("%02d:%02d", secs/60, secs%60),
			swiftui.MenuBarLabelStyle{
				MonospacedDigits: true,
				Animate:          true,
			},
		)
	}

	advanceMode := func(autoStart bool) {
		cancelAutoStart()
		stop.Store(true)
		running.Set(false)
		cur := mode.Get()
		done := sessions.Get()
		if cur == modeWork {
			done++
			sessions.Set(done)
			swiftui.PlaySystemSound("Glass")
			if done%4 == 0 {
				mode.Set(modeLongBreak)
				seconds.Set(modeDuration(modeLongBreak))
			} else {
				mode.Set(modeShortBreak)
				seconds.Set(modeDuration(modeShortBreak))
			}
		} else {
			swiftui.PlaySystemSound("Blow")
			mode.Set(modeWork)
			seconds.Set(modeDuration(modeWork))
		}
		progress.Set(0)
		dur := modeDuration(mode.Get())
		updateMenuLabel(dur)
		if autoStart {
			token := autoStartToken.Add(1)
			time.AfterFunc(500*time.Millisecond, func() {
				if autoStartToken.Load() != token {
					return
				}
				startTimer()
			})
		}
	}

	startTimer = func() {
		cancelAutoStart()
		if running.Get() {
			return
		}
		swiftui.PlaySystemSound("Tink")
		stop.Store(false)
		running.Set(true)
		total := modeDuration(mode.Get())
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for range ticker.C {
				if stop.Load() {
					return
				}
				rem := seconds.Get() - 1
				if rem < 0 {
					advanceMode(true)
					return
				}
				seconds.Set(rem)
				progress.Set(1.0 - float64(rem)/float64(total))
				updateMenuLabel(rem)
			}
		}()
	}

	pauseTimer := func() {
		cancelAutoStart()
		stop.Store(true)
		running.Set(false)
	}

	resetTimer := func() {
		cancelAutoStart()
		stop.Store(true)
		running.Set(false)
		dur := modeDuration(mode.Get())
		seconds.Set(dur)
		progress.Set(0)
		updateMenuLabel(dur)
	}

	swiftui.Main(func() {
		if err := swiftui.RunMenuBar(swiftui.MenuBarConfig{
			Label:        "25:00",
			SystemImage:  "timer",
			Width:        280,
			Height:       340,
			OpenOnLaunch: true,
		}, swiftui.VStack(
			swiftui.DynamicView(mode, func(m int) swiftui.View {
				return swiftui.Text(modeLabel(m)).
					Font(swiftui.FontTitle3).
					FontWeight(swiftui.WeightSemibold).
					ForegroundStyle(modeColor(m))
			}),
			swiftui.ZStack(
				swiftui.Circle().Stroke(swiftui.ColorRGBA(0.5, 0.5, 0.5, 0.3), 6).
					FrameSize(160, 160),
				swiftui.DynamicView(seconds, func(secs int) swiftui.View {
					return swiftui.Textf("%02d:%02d", secs/60, secs%60).
						Font(swiftui.FontSystemDesign(36, swiftui.WeightBold, swiftui.FontDesignRounded)).
						MonospacedDigit()
				}),
			),
			swiftui.DynamicView(running, func(active bool) swiftui.View {
				if !active {
					return swiftui.HStack(
						swiftui.Button("Start", startTimer).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
						swiftui.Button("Reset", resetTimer).ButtonStyle(swiftui.ButtonStyleBordered),
						swiftui.Button("Skip", func() { advanceMode(false) }).ButtonStyle(swiftui.ButtonStyleBordered),
					).Spacing(10).View
				}
				return swiftui.HStack(
					swiftui.Button("Pause", pauseTimer).
						ButtonStyle(swiftui.ButtonStyleBorderedProminent).
						Tint(swiftui.ColorRGBA(0.9, 0.6, 0.1, 1.0)),
					swiftui.Button("Reset", resetTimer).ButtonStyle(swiftui.ButtonStyleBordered),
					swiftui.Button("Skip", func() { advanceMode(false) }).ButtonStyle(swiftui.ButtonStyleBordered),
				).Spacing(10).View
			}),
			swiftui.DynamicView(sessions, func(done int) swiftui.View {
				cycle := done % 4
				dots := make([]swiftui.Viewable, 4)
				for i := range 4 {
					if i < cycle {
						dots[i] = swiftui.Circle().
							ForegroundStyle(swiftui.ColorRGBA(0.9, 0.3, 0.3, 1.0)).
							FrameSize(10, 10)
					} else {
						dots[i] = swiftui.Circle().Stroke(swiftui.ColorRGBA(0.5, 0.5, 0.5, 0.5), 1.5).
							FrameSize(10, 10)
					}
				}
				return swiftui.VStack(
					swiftui.Textf("Session %d of 4", cycle+1).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.HStack(dots...).Spacing(6),
				).Spacing(6).View
			}),
		).Spacing(16).Padding(20)); err != nil {
			log.Fatal(err)
		}
	})
}

func modeColor(m int) swiftui.Color {
	switch m {
	case modeShortBreak:
		return swiftui.ColorRGBA(0.2, 0.8, 0.4, 1.0)
	case modeLongBreak:
		return swiftui.ColorRGBA(0.3, 0.5, 0.9, 1.0)
	default:
		return swiftui.ColorRGBA(0.9, 0.3, 0.3, 1.0)
	}
}
