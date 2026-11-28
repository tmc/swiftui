//go:build darwin && arm64

// Command counter demonstrates reactive state management with SwiftUI.
package main

import (
	"errors"
	"log"
	"sync"
	"time"

	ui "github.com/tmc/swiftui"
)

const (
	counterWindow = "counter"
	counterWidth  = 380
	counterHeight = 360
	haloDelay     = 140 * time.Millisecond
)

func main() {
	ui.Main(func() {
		if err := runCounter(); err != nil {
			log.Fatal(err)
		}
	})
}

func runCounter() error {
	c := newCounter(func(curve ui.Animation, update func()) error {
		return ui.WithWindowAnimation(counterWindow, curve, update)
	})
	defer c.close()
	return ui.Run(ui.App{
		Windows: []ui.WindowConfig{{
			ID: counterWindow, Title: "Counter", Width: counterWidth, Height: counterHeight,
			Centered: true, Root: c.view(),
		}},
		StandardMenus: true,
	})
}

type animationStep struct {
	curve  ui.Animation
	update func()
}

type counter struct {
	count                      *ui.State[int]
	halo                       *ui.State[float64]
	haloView, number, footnote ui.View
	animate                    func(ui.Animation, func()) error

	mu     sync.Mutex
	steps  []animationStep
	timers map[*time.Timer]struct{}
	wake   chan struct{}
	done   chan struct{}
	closed bool
}

func newCounter(animate func(ui.Animation, func()) error) *counter {
	c := &counter{
		count:   ui.NewState(0),
		halo:    ui.NewState(1.0),
		animate: animate,
		timers:  make(map[*time.Timer]struct{}),
		wake:    make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	c.haloView = ui.AnimatedDynamicViewByValue(c.halo, ui.TransitionScale, func(scale float64) ui.View {
		return ui.ZStack(
			ui.Circle().ForegroundStyle(ui.ColorRGBA(0.2, 0.45, 0.9, 0.09)).FrameSize(164, 164).ScaleEffect(scale),
			ui.Circle().ForegroundStyle(ui.ColorRGBA(0.2, 0.45, 0.9, 0.16)).FrameSize(132, 132).ScaleEffect((scale+1)/2),
		).View
	})
	c.number = ui.AnimatedDynamicViewByValue(c.count, ui.TransitionScale, counterNumber)
	c.footnote = ui.AnimatedDynamicViewByValue(c.count, ui.TransitionOpacity, counterFootnote)
	go c.run()
	return c
}

func (c *counter) adjust(delta int, curve ui.Animation) {
	// Read the count in the queued transaction so successive clicks use
	// the most recent update even if several clicks are already pending.
	c.pulse(curve, func() { c.count.Update(func(value int) int { return value + delta }) })
}

func (c *counter) reset() {
	c.pulse(ui.AnimationEaseInOut, func() { c.count.Set(0) })
}

func (c *counter) pulse(curve ui.Animation, update func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.enqueue(animationStep{curve, update}, animationStep{curve, func() { c.halo.Set(1.04) }})
	var timer *time.Timer
	timer = time.AfterFunc(haloDelay, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.timers, timer)
		if !c.closed {
			c.enqueue(animationStep{ui.AnimationEaseOut, func() { c.halo.Set(1) }})
		}
	})
	c.timers[timer] = struct{}{}
}

// enqueue wakes the single worker. The caller holds c.mu.
func (c *counter) enqueue(steps ...animationStep) {
	c.steps = append(c.steps, steps...)
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *counter) run() {
	defer close(c.done)
	for range c.wake {
		for {
			c.mu.Lock()
			if c.closed {
				c.mu.Unlock()
				return
			}
			if len(c.steps) == 0 {
				c.steps = nil
				c.mu.Unlock()
				break
			}
			step := c.steps[0]
			c.steps[0] = animationStep{}
			c.steps = c.steps[1:]
			c.mu.Unlock()
			if err := c.animate(step.curve, step.update); err != nil &&
				!errors.Is(err, ui.ErrNoWindow) && !errors.Is(err, ui.ErrAppNotRunning) {
				log.Printf("counter animation: %v", err)
			}
		}
	}
}

func (c *counter) close() {
	c.mu.Lock()
	c.closed = true
	for timer := range c.timers {
		timer.Stop()
	}
	c.timers = nil
	c.steps = nil
	c.enqueue()
	c.mu.Unlock()
	<-c.done
}

func (c *counter) view() ui.View {
	return ui.VStack(
		ui.HStack(
			ui.VStack(
				ui.HStack(
					ui.Text("Counter").
						Font(ui.FontTitle2).
						FontWeight(ui.WeightBold),
					ui.Spacer(),
				),
				ui.HStack(
					ui.Text("A tiny reactive view with clear state transitions.").
						Font(ui.FontCallout).
						ForegroundStyleNamed("secondary"),
					ui.Spacer(),
				),
			).Spacing(4).FillWidth(),
		),
		ui.ZStack(
			c.haloView,
			c.number,
		),
		ui.HStack(
			ui.Button("Subtract", func() {
				c.adjust(-1, ui.AnimationEaseInOut)
			}).
				ControlSize(ui.ControlSizeLarge).
				ButtonStyle(ui.ButtonStyleBordered),
			ui.Button("Reset", func() {
				c.reset()
			}).
				ControlSize(ui.ControlSizeLarge).
				ButtonStyle(ui.ButtonStyleBordered),
			ui.Button("Add", func() {
				c.adjust(1, ui.AnimationSpring)
			}).
				ControlSize(ui.ControlSizeLarge).
				ButtonStyle(ui.ButtonStyleBorderedProminent),
		).Spacing(12),
		c.footnote,
	).Spacing(18).Padding(24).MinFrame(counterWidth, counterHeight)
}

func counterNumber(v int) ui.View {
	return ui.Textf("%d", v).Font(ui.FontSystemDesign(72, ui.WeightBold, ui.FontDesignRounded)).MonospacedDigit()
}

func counterFootnote(v int) ui.View {
	message := "Balanced state with nowhere to hide."
	switch {
	case v > 0:
		message = "Positive values spring in with a little extra energy."
	case v < 0:
		message = "Negative values settle with the same UI rhythm."
	}
	return ui.Text(message).
		Font(ui.FontCaption).
		ForegroundStyleNamed("secondary").
		MultilineTextAlignment(ui.TextAlignmentCenter)
}
