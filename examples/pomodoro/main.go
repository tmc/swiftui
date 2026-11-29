//go:build darwin && arm64

// Command pomodoro demonstrates a Pomodoro technique timer built with pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"math"
	"sync"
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

func modeRGBA(m int) swiftui.RGBA {
	switch m {
	case modeShortBreak:
		return swiftui.RGBA{Red: 0.2, Green: 0.8, Blue: 0.4, Alpha: 1.0}
	case modeLongBreak:
		return swiftui.RGBA{Red: 0.3, Green: 0.5, Blue: 0.9, Alpha: 1.0}
	default:
		return swiftui.RGBA{Red: 0.9, Green: 0.3, Blue: 0.3, Alpha: 1.0}
	}
}

func modeColor(m int) swiftui.Color {
	c := modeRGBA(m)
	return swiftui.ColorRGBA(c.Red, c.Green, c.Blue, c.Alpha)
}

type pomodoroApp struct {
	mode     *swiftui.State[int]
	seconds  *swiftui.State[int]
	progress *swiftui.State[float64]
	running  *swiftui.State[bool]
	sessions *swiftui.State[int]
	ringOps  *swiftui.CanvasState

	mu             sync.Mutex
	stopCh         chan struct{}
	autoStartToken atomic.Uint64
}

func newPomodoroApp() *pomodoroApp {
	p := &pomodoroApp{
		mode:     swiftui.NewState(modeWork),
		seconds:  swiftui.NewState(modeDuration(modeWork)),
		progress: swiftui.NewState(0.0),
		running:  swiftui.NewState(false),
		sessions: swiftui.NewState(0),
		ringOps:  swiftui.NewCanvasState(buildProgressRing(0, modeWork)),
	}
	return p
}

func buildProgressRing(progress float64, mode int) *swiftui.CanvasOps {
	ops := swiftui.NewCanvasOps()
	track := swiftui.NewPath().Arc(80, 80, 72, 0, 2*math.Pi, false)
	ops.Stroke(track, swiftui.RGBA{Red: 0.5, Green: 0.5, Blue: 0.5, Alpha: 0.28}, 8, nil)
	if progress > 0 {
		clamped := min(max(progress, 0), 1)
		start := -math.Pi / 2
		end := start + 2*math.Pi*clamped
		arc := swiftui.NewPath().Arc(80, 80, 72, start, end, false)
		ops.Stroke(arc, modeRGBA(mode), 8, nil)
	}
	return ops
}

func (p *pomodoroApp) setProgress(v float64) {
	p.progress.Set(v)
	p.ringOps.Set(buildProgressRing(v, p.mode.Get()))
}

func (p *pomodoroApp) cancelAutoStart() {
	p.autoStartToken.Add(1)
}

func (p *pomodoroApp) stopActiveLocked() {
	if p.stopCh != nil {
		close(p.stopCh)
		p.stopCh = nil
	}
}

func (p *pomodoroApp) updateMenuLabel(secs int) {
	swiftui.UpdateMenuBarLabelStyled(
		fmt.Sprintf("%02d:%02d", secs/60, secs%60),
		swiftui.MenuBarLabelStyle{
			MonospacedDigits: true,
			Animate:          true,
		},
	)
}

func (p *pomodoroApp) advanceMode(autoStart bool) {
	p.cancelAutoStart()
	p.mu.Lock()
	p.stopActiveLocked()
	p.mu.Unlock()
	p.running.Set(false)

	cur := p.mode.Get()
	done := p.sessions.Get()
	if cur == modeWork {
		done++
		p.sessions.Set(done)
		swiftui.PlaySystemSound("Glass")
		if done%4 == 0 {
			p.mode.Set(modeLongBreak)
			p.seconds.Set(modeDuration(modeLongBreak))
		} else {
			p.mode.Set(modeShortBreak)
			p.seconds.Set(modeDuration(modeShortBreak))
		}
	} else {
		swiftui.PlaySystemSound("Blow")
		p.mode.Set(modeWork)
		p.seconds.Set(modeDuration(modeWork))
	}
	p.setProgress(0)
	dur := modeDuration(p.mode.Get())
	p.updateMenuLabel(dur)
	if autoStart {
		token := p.autoStartToken.Add(1)
		time.AfterFunc(500*time.Millisecond, func() {
			if p.autoStartToken.Load() != token {
				return
			}
			p.startTimer()
		})
	}
}

func (p *pomodoroApp) startTimer() {
	p.cancelAutoStart()
	p.mu.Lock()
	if p.stopCh != nil {
		p.mu.Unlock()
		return
	}
	stopCh := make(chan struct{})
	p.stopCh = stopCh
	p.mu.Unlock()

	swiftui.PlaySystemSound("Tink")
	p.running.Set(true)
	total := modeDuration(p.mode.Get())
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				p.mu.Lock()
				active := p.stopCh == stopCh
				p.mu.Unlock()
				if !active {
					return
				}
				rem := p.seconds.Get() - 1
				if rem < 0 {
					p.advanceMode(true)
					return
				}
				p.seconds.Set(rem)
				p.setProgress(1.0 - float64(rem)/float64(total))
				p.updateMenuLabel(rem)
			}
		}
	}()
}

func (p *pomodoroApp) pauseTimer() {
	p.cancelAutoStart()
	p.mu.Lock()
	p.stopActiveLocked()
	p.mu.Unlock()
	p.running.Set(false)
}

func (p *pomodoroApp) resetTimer() {
	p.cancelAutoStart()
	p.mu.Lock()
	p.stopActiveLocked()
	p.mu.Unlock()
	p.running.Set(false)
	dur := modeDuration(p.mode.Get())
	p.seconds.Set(dur)
	p.setProgress(0)
	p.updateMenuLabel(dur)
}

func (p *pomodoroApp) view() swiftui.View {
	return swiftui.VStack(
		swiftui.DynamicView(p.mode, func(m int) swiftui.View {
			return swiftui.Text(modeLabel(m)).
				Font(swiftui.FontTitle3).
				FontWeight(swiftui.WeightSemibold).
				ForegroundStyle(modeColor(m))
		}),
		swiftui.ZStack(
			swiftui.Canvas(p.ringOps, 160, 160),
			swiftui.DynamicView(p.seconds, func(secs int) swiftui.View {
				return swiftui.Textf("%02d:%02d", secs/60, secs%60).
					Font(swiftui.FontSystemDesign(36, swiftui.WeightBold, swiftui.FontDesignRounded)).
					MonospacedDigit()
			}),
		),
		swiftui.DynamicView(p.running, func(active bool) swiftui.View {
			if !active {
				return swiftui.HStack(
					swiftui.Button("Start", p.startTimer).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
					swiftui.Button("Reset", p.resetTimer).ButtonStyle(swiftui.ButtonStyleBordered),
					swiftui.Button("Skip", func() { p.advanceMode(false) }).ButtonStyle(swiftui.ButtonStyleBordered),
				).Spacing(10).View
			}
			return swiftui.HStack(
				swiftui.Button("Pause", p.pauseTimer).
					ButtonStyle(swiftui.ButtonStyleBorderedProminent).
					Tint(swiftui.ColorRGBA(0.9, 0.6, 0.1, 1.0)),
				swiftui.Button("Reset", p.resetTimer).ButtonStyle(swiftui.ButtonStyleBordered),
				swiftui.Button("Skip", func() { p.advanceMode(false) }).ButtonStyle(swiftui.ButtonStyleBordered),
			).Spacing(10).View
		}),
		swiftui.DynamicView(p.sessions, func(done int) swiftui.View {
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
	).Spacing(16).Padding(20)
}

func main() {
	p := newPomodoroApp()
	defer p.pauseTimer()
	swiftui.Main(func() {
		if err := swiftui.RunMenuBar(swiftui.MenuBarConfig{
			Label:        "25:00",
			SystemImage:  "timer",
			Width:        280,
			Height:       340,
			OpenOnLaunch: true,
		}, p.view()); err != nil {
			log.Fatal(err)
		}
	})
}
