//go:build darwin && arm64

// Command system-monitor displays live Go runtime metrics using SwiftUI gauges
// and progress bars, updated every two seconds from a background goroutine.
package main

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/tmc/swiftui"
)

type monitorApp struct {
	goroutines *swiftui.State[int]
	heapMB     *swiftui.State[float64]
	sysMB      *swiftui.State[float64]
	numGC      *swiftui.State[int]

	heapPct *swiftui.State[float64]
	sysPct  *swiftui.State[float64]
	gcPct   *swiftui.State[float64]
}

func newMonitorApp() *monitorApp {
	app := &monitorApp{
		goroutines: swiftui.NewState(runtime.NumGoroutine()),
		heapMB:     swiftui.NewState(0.0),
		sysMB:      swiftui.NewState(0.0),
		numGC:      swiftui.NewState(0),
		heapPct:    swiftui.NewState(0.0),
		sysPct:     swiftui.NewState(0.0),
		gcPct:      swiftui.NewState(0.0),
	}
	app.sample()
	return app
}

func (a *monitorApp) sample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	a.goroutines.Set(runtime.NumGoroutine())
	heap := float64(m.HeapAlloc) / (1 << 20)
	sys := float64(m.Sys) / (1 << 20)
	a.heapMB.Set(heap)
	a.sysMB.Set(sys)
	a.numGC.Set(int(m.NumGC))
	if sys > 0 {
		a.heapPct.Set(clamp(heap / sys))
	} else {
		a.heapPct.Set(0)
	}
	a.sysPct.Set(clamp(sys / 256.0))
	a.gcPct.Set(clamp(float64(m.NumGC) / 100.0))
}

func (a *monitorApp) startSampler() func() {
	stop := make(chan struct{})
	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				a.sample()
			}
		}
	}()
	return func() { close(stop) }
}

func (a *monitorApp) render() swiftui.Viewable {
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.HStack(
				swiftui.Label("System Monitor", "waveform.path.ecg").
					Font(swiftui.FontTitle).
					FontWeight(swiftui.WeightBold),
				swiftui.Spacer(),
			),
			swiftui.GroupBox("Runtime Gauges",
				swiftui.HStack(
					gaugeView("Goroutines", a.goroutines.Get(), 0.35, 0.65, 1.0),
					circleGauge("Heap", a.heapPct, "memorychip.fill", 0.9, 0.5, 0.2),
					circleGauge("Sys", a.sysPct, "cpu", 0.3, 0.7, 1.0),
					circleGauge("GC", a.gcPct, "arrow.triangle.2.circlepath", 0.3, 0.8, 0.4),
				).Spacing(24).Padding(12),
			).FillWidth(),
			swiftui.GroupBox("Memory",
				swiftui.VStack(
					metricRow("Heap Alloc", "memorychip.fill", a.heapMB.Get(), "MB", 256),
					metricRow("Sys Memory", "cpu", a.sysMB.Get(), "MB", 256),
				).Spacing(12).Padding(8),
			).FillWidth(),
			swiftui.GroupBox("Scheduling",
				swiftui.VStack(
					swiftui.HStack(
						swiftui.Label("Goroutines", "arrow.triangle.branch").
							Font(swiftui.FontBody),
						swiftui.Spacer(),
						swiftui.Textf("%d", a.goroutines.Get()).
							Font(swiftui.FontBody).
							FontWeight(swiftui.WeightSemibold).
							MonospacedDigit(),
					),
					swiftui.HStack(
						swiftui.Label("CPUs", "square.grid.3x3.fill").
							Font(swiftui.FontBody),
						swiftui.Spacer(),
						swiftui.Textf("%d", runtime.NumCPU()).
							Font(swiftui.FontBody).
							FontWeight(swiftui.WeightSemibold).
							MonospacedDigit(),
					),
					swiftui.HStack(
						swiftui.Label("GC Cycles", "arrow.triangle.2.circlepath").
							Font(swiftui.FontBody),
						swiftui.Spacer(),
						swiftui.Textf("%d", a.numGC.Get()).
							Font(swiftui.FontBody).
							FontWeight(swiftui.WeightSemibold).
							MonospacedDigit(),
					),
				).Spacing(12).Padding(8),
			).FillWidth(),
			swiftui.HStack(
				swiftui.Spacer(),
				swiftui.Button("Force GC", func() {
					runtime.GC()
					a.sample()
				}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
					ControlSize(swiftui.ControlSizeLarge),
				swiftui.Spacer(),
			),
		).Spacing(16).Padding(24),
	)
}

func main() {
	app := newMonitorApp()
	stop := app.startSampler()
	defer stop()

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "System Monitor",
			Width:  520,
			Height: 480,
			Render: app.render,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func clamp(v float64) float64 {
	if v > 1 {
		return 1
	}
	if v < 0 {
		return 0
	}
	return v
}

func gaugeView(label string, v int, r, g, b float64) swiftui.View {
	pct := clamp(float64(v) / 50.0)
	return swiftui.VStack(
		swiftui.VStack(
			swiftui.Gauge(label, pct).
				Tint(swiftui.ColorRGBA(r, g, b, 1.0)).
				FrameWidth(64).
				AccessibilityHidden(true),
			swiftui.Textf("%d", v).
				Font(swiftui.FontTitle2).
				FontWeight(swiftui.WeightBold).
				MonospacedDigit().
				ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)),
		).Spacing(4).AccessibilityLabel(label).
			AccessibilityValue(fmt.Sprintf("%d", v)),
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			ForegroundStyleNamed("secondary").
			AccessibilityHidden(true),
	).Spacing(4).View
}

func circleGauge(label string, pct *swiftui.State[float64], icon string, r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.GaugeRange(label, pct, 0, 1).
			Tint(swiftui.ColorRGBA(r, g, b, 1.0)).
			FrameWidth(64).
			AccessibilityHidden(true),
		swiftui.ImageSystem(icon).
			ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).
			ImageScale(swiftui.ImageScaleSmall).
			AccessibilityHidden(true),
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			ForegroundStyleNamed("secondary").
			AccessibilityHidden(true),
	).Spacing(4).AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%.0f percent", pct.Get()*100))
}

func metricRow(label, icon string, value float64, unit string, total float64) swiftui.View {
	return swiftui.HStack(
		swiftui.ImageSystem(icon).
			ForegroundStyleNamed("secondary").
			ImageScale(swiftui.ImageScaleSmall).
			FrameWidth(16).
			AccessibilityHidden(true),
		swiftui.Text(label).
			Font(swiftui.FontBody).
			Frame(swiftui.FrameOptions{Width: 90, Alignment: swiftui.AlignLeading}),
		swiftui.ProgressViewValue(min(value, total), total).
			Tint(swiftui.ColorRGBA(0.35, 0.65, 1.0, 1.0)),
	).AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%.1f of %.1f %s", value, total, unit))
}
