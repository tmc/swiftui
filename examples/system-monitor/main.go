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

func main() {
	goroutines := swiftui.NewState(runtime.NumGoroutine())
	heapMB := swiftui.NewState(0.0)
	sysMB := swiftui.NewState(0.0)
	numGC := swiftui.NewState(0)

	heapPct := swiftui.NewState(0.0)
	sysPct := swiftui.NewState(0.0)
	gcPct := swiftui.NewState(0.0)

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	heapMB.Set(float64(ms.HeapAlloc) / (1 << 20))
	sysMB.Set(float64(ms.Sys) / (1 << 20))
	numGC.Set(int(ms.NumGC))

	go func() {
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for range tick.C {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			goroutines.Set(runtime.NumGoroutine())
			heap := float64(m.HeapAlloc) / (1 << 20)
			sys := float64(m.Sys) / (1 << 20)
			heapMB.Set(heap)
			sysMB.Set(sys)
			numGC.Set(int(m.NumGC))
			if sys > 0 {
				heapPct.Set(heap / sys)
			}
			sysPct.Set(clamp(sys / 256.0))
			gcPct.Set(clamp(float64(m.NumGC) / 100.0))
		}
	}()

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "System Monitor",
			Width:  520,
			Height: 480,
			Render: func() swiftui.Viewable {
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
								gaugeView("Goroutines", goroutines.Get(), 0.35, 0.65, 1.0),
								circleGauge("Heap", heapPct, "memorychip.fill", 0.9, 0.5, 0.2),
								circleGauge("Sys", sysPct, "cpu", 0.3, 0.7, 1.0),
								circleGauge("GC", gcPct, "arrow.triangle.2.circlepath", 0.3, 0.8, 0.4),
							).Spacing(24).Padding(12),
						).MaxFrame(-1, 0),
						swiftui.GroupBox("Memory",
							swiftui.VStack(
								metricRow("Heap Alloc", "memorychip.fill", heapMB.Get(), "MB", 256),
								metricRow("Sys Memory", "cpu", sysMB.Get(), "MB", 256),
							).Spacing(12).Padding(8),
						).MaxFrame(-1, 0),
						swiftui.GroupBox("Scheduling",
							swiftui.VStack(
								swiftui.HStack(
									swiftui.Label("Goroutines", "arrow.triangle.branch").
										Font(swiftui.FontBody),
									swiftui.Spacer(),
									swiftui.Textf("%d", goroutines.Get()).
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
									swiftui.Textf("%d", numGC.Get()).
										Font(swiftui.FontBody).
										FontWeight(swiftui.WeightSemibold).
										MonospacedDigit(),
								),
							).Spacing(12).Padding(8),
						).MaxFrame(-1, 0),
						swiftui.HStack(
							swiftui.Spacer(),
							swiftui.Button("Force GC", func() {
								runtime.GC()
							}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
								ControlSize(swiftui.ControlSizeLarge),
							swiftui.Spacer(),
						),
					).Spacing(16).Padding(24),
				)
			},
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
	w := 64.0
	return swiftui.VStack(
		swiftui.VStack(
			swiftui.Gauge(pct, label).
				Tint(swiftui.ColorRGBA(r, g, b, 1.0)).
				Frame(&w, nil, swiftui.AlignCenter).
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
			SecondaryForeground().
			AccessibilityHidden(true),
	).Spacing(4).View
}

func circleGauge(label string, pct *swiftui.State[float64], icon string, r, g, b float64) swiftui.View {
	w := 64.0
	return swiftui.VStack(
		swiftui.FloatGauge(label, pct, 0, 1).
			Tint(swiftui.ColorRGBA(r, g, b, 1.0)).
			Frame(&w, nil, swiftui.AlignCenter).
			AccessibilityHidden(true),
		swiftui.ImageSystem(icon).
			ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).
			ImageScale(swiftui.ImageScaleSmall).
			AccessibilityHidden(true),
		swiftui.Text(label).
			Font(swiftui.FontCaption2).
			SecondaryForeground().
			AccessibilityHidden(true),
	).Spacing(4).AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%.0f percent", pct.Get()*100))
}

func metricRow(label, icon string, value float64, unit string, total float64) swiftui.View {
	iconW := 16.0
	labelW := 90.0
	return swiftui.HStack(
		swiftui.ImageSystem(icon).
			SecondaryForeground().
			ImageScale(swiftui.ImageScaleSmall).
			Frame(&iconW, nil, swiftui.AlignCenter).
			AccessibilityHidden(true),
		swiftui.Text(label).
			Font(swiftui.FontBody).
			Frame(&labelW, nil, swiftui.AlignLeading),
		swiftui.ProgressViewValue(value, total).
			Tint(swiftui.ColorRGBA(0.35, 0.65, 1.0, 1.0)),
	).AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%.1f of %.1f %s", value, total, unit))
}
