//go:build darwin && arm64

// Command dashboard demonstrates a multi-tab live dashboard with real-time
// Go runtime metrics and interactive controls using pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/swiftui"
)

const maxHistory = 10

type dashboardApp struct {
	mu          sync.Mutex
	heapHistory []float64
	ballast     [][]byte
	chartTicks  atomic.Int64

	goroutines   *swiftui.State[int]
	heapMB       *swiftui.State[int]
	sysMB        *swiftui.State[int]
	numGC        *swiftui.State[int]
	chartVersion *swiftui.State[int]
	memStats     *swiftui.State[runtime.MemStats]

	spawnCount  *swiftui.State[int]
	autoRefresh *swiftui.State[bool]
	refreshRate *swiftui.State[float64]
	lastUpdate  *swiftui.State[int]
}

func newDashboardApp() *dashboardApp {
	app := &dashboardApp{
		goroutines:   swiftui.NewState(runtime.NumGoroutine()),
		heapMB:       swiftui.NewState(0),
		sysMB:        swiftui.NewState(0),
		numGC:        swiftui.NewState(0),
		chartVersion: swiftui.NewState(0),
		memStats:     swiftui.NewStateFunc(runtime.MemStats{}, nil),
		spawnCount:   swiftui.NewState(10),
		autoRefresh:  swiftui.NewState(true),
		refreshRate:  swiftui.NewState(2.0),
		lastUpdate:   swiftui.NewState(0),
	}
	app.sample()
	return app
}

func (a *dashboardApp) sample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	h := float64(m.HeapAlloc) / (1 << 20)

	a.goroutines.Set(runtime.NumGoroutine())
	a.heapMB.Set(int(h))
	a.sysMB.Set(int(m.Sys / (1 << 20)))
	a.numGC.Set(int(m.NumGC))
	a.memStats.Set(m)
	a.lastUpdate.Set(int(time.Now().Unix()))

	a.mu.Lock()
	a.heapHistory = append(a.heapHistory, h)
	if len(a.heapHistory) > maxHistory {
		a.heapHistory = a.heapHistory[len(a.heapHistory)-maxHistory:]
	}
	a.mu.Unlock()
	a.chartVersion.Set(int(a.chartTicks.Add(1)))
}

func (a *dashboardApp) startSampler() func() {
	stop := make(chan struct{})
	go func() {
		for {
			rate := max(a.refreshRate.Get(), 0.25)
			timer := time.NewTimer(time.Duration(rate*1000) * time.Millisecond)
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
				if a.autoRefresh.Get() {
					a.sample()
				}
			}
		}
	}()
	return func() { close(stop) }
}

func (a *dashboardApp) root() swiftui.View {
	return swiftui.TabView(
		a.overviewTab(),
		a.detailsTab(),
		a.controlsTab(),
	)
}

func main() {
	app := newDashboardApp()
	stop := app.startSampler()
	defer stop()

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Dashboard",
			Width:  750,
			Height: 650,
			Root:   app.root(),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func (a *dashboardApp) overviewTab() swiftui.View {
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.HStack(
				swiftui.Text("Dashboard").Font(swiftui.FontTitle).FontWeight(swiftui.WeightBold),
				swiftui.Spacer(),
				swiftui.DynamicView(a.autoRefresh, func(active bool) swiftui.View {
					if active {
						return swiftui.HStack(
							swiftui.ProgressView().ControlSize(swiftui.ControlSizeSmall),
							swiftui.DynamicView(a.lastUpdate, func(ts int) swiftui.View {
								return swiftui.Text(time.Unix(int64(ts), 0).Format("15:04:05")).
									Font(swiftui.FontCaption).
									ForegroundStyleNamed("secondary").
									MonospacedDigit()
							}),
						).View
					}
					return swiftui.Text("Paused").Font(swiftui.FontCaption).ForegroundStyleNamed("secondary")
				}),
			),
			swiftui.HStack(
				metricCard("bolt.fill", "Goroutines", a.goroutines, 0.35, 0.65, 1.0),
				metricCard("memorychip.fill", "Heap MB", a.heapMB, 0.9, 0.5, 0.2),
				metricCard("cpu", "Sys MB", a.sysMB, 0.3, 0.7, 1.0),
				metricCard("arrow.triangle.2.circlepath", "GC Cycles", a.numGC, 0.3, 0.8, 0.4),
			).Spacing(12),
			swiftui.GroupBox("Heap History (last 10 readings)",
				swiftui.DynamicView(a.chartVersion, func(_ int) swiftui.View {
					return a.heapChart(125)
				}),
			).FillWidth(),
			swiftui.HStack(
				swiftui.GroupBox("Runtime Signals",
					swiftui.DynamicView(a.chartVersion, func(_ int) swiftui.View {
						return runtimeSignalsPanel(a.goroutines.Get(), a.heapMB.Get(), a.sysMB.Get(), a.numGC.Get())
					}),
				).FillWidth(),
				swiftui.GroupBox("Session", a.sessionPanel()).FillWidth(),
			).Spacing(12),
		).Spacing(16).Padding(24),
	).TabItem("Overview", "gauge.with.dots.needle.33percent")
}

func metricCard(icon, label string, state *swiftui.State[int], r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.ImageSystem(icon).ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).ImageScale(swiftui.ImageScaleSmall),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.DynamicView(state, func(v int) swiftui.View {
				return swiftui.Textf("%d", v).Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold).MonospacedDigit()
			}),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
	).Spacing(6).Padding(12).BackgroundStyle(swiftui.BackgroundRegularMaterial).CornerRadius(10)
}

func runtimeSignalsPanel(goroutines, heapMB, sysMB, numGC int) swiftui.View {
	heapRatio := 0.0
	if sysMB > 0 {
		heapRatio = float64(heapMB) / float64(sysMB)
	}
	targetGoroutines := max(runtime.NumCPU()*4, 8)
	goroutineRatio := clamp(float64(goroutines) / float64(targetGoroutines))
	gcRatio := clamp(float64(numGC) / 12.0)

	return swiftui.VStack(
		signalRow("Heap Pressure", "memorychip.fill", fmt.Sprintf("%d%% of sys", int(heapRatio*100+0.5)), heapRatio, 0.9, 0.5, 0.2),
		signalRow("Scheduler Load", "bolt.fill", fmt.Sprintf("%d goroutines", goroutines), goroutineRatio, 0.35, 0.65, 1.0),
		signalRow("GC Activity", "arrow.triangle.2.circlepath", fmt.Sprintf("%d cycles", numGC), gcRatio, 0.3, 0.8, 0.4),
	).Spacing(10).Padding(8)
}

func signalRow(label, icon, value string, ratio, r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.Label(label, icon).Font(swiftui.FontCallout),
			swiftui.Spacer(),
			swiftui.Text(value).Font(swiftui.FontCaption).FontWeight(swiftui.WeightSemibold).MonospacedDigit().ForegroundStyleNamed("secondary"),
		),
		swiftui.ProgressViewValue(clamp(ratio), 1.0).Tint(swiftui.ColorRGBA(r, g, b, 1.0)),
	).Spacing(6).View
}

func (a *dashboardApp) sessionPanel() swiftui.View {
	return swiftui.VStack(
		swiftui.DynamicView(a.refreshRate, func(rate float64) swiftui.View {
			return noteRow("clock.arrow.circlepath", "Cadence", fmt.Sprintf("Every %.1fs", rate), 0.35, 0.65, 1.0)
		}),
		swiftui.DynamicView(a.autoRefresh, func(active bool) swiftui.View {
			if active {
				return noteRow("play.circle.fill", "Mode", "Automatic", 0.3, 0.8, 0.4)
			}
			return noteRow("pause.circle.fill", "Mode", "Paused", 0.9, 0.5, 0.2)
		}),
		swiftui.DynamicView(a.lastUpdate, func(ts int) swiftui.View {
			lastSample := "Waiting for sample"
			if ts > 0 {
				lastSample = time.Unix(int64(ts), 0).Format("15:04:05")
			}
			return noteRow("clock", "Last Sample", lastSample, 0.6, 0.6, 0.75)
		}),
		swiftui.DynamicView(a.chartVersion, func(_ int) swiftui.View {
			trend, tr, tg, tb := a.heapTrend()
			return noteRow("chart.line.uptrend.xyaxis", "Trend", trend, tr, tg, tb)
		}),
	).Spacing(8).Padding(8)
}

func noteRow(icon, label, value string, r, g, b float64) swiftui.View {
	return swiftui.HStack(
		swiftui.ImageSystem(icon).ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).ImageScale(swiftui.ImageScaleSmall).FrameWidth(16),
		swiftui.Text(label).Font(swiftui.FontCallout).ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).Font(swiftui.FontCaption).FontWeight(swiftui.WeightMedium).MonospacedDigit(),
	).View
}

func (a *dashboardApp) heapTrend() (string, float64, float64, float64) {
	a.mu.Lock()
	history := make([]float64, len(a.heapHistory))
	copy(history, a.heapHistory)
	a.mu.Unlock()
	if len(history) < 2 {
		return "Collecting window", 0.6, 0.6, 0.75
	}
	delta := history[len(history)-1] - history[0]
	if math.Abs(delta) < 0.1 {
		return "Stable window", 0.35, 0.65, 1.0
	}
	if delta > 0 {
		return fmt.Sprintf("+%.1f MB in window", delta), 0.9, 0.5, 0.2
	}
	return fmt.Sprintf("%.1f MB in window", delta), 0.3, 0.8, 0.4
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (a *dashboardApp) heapChart(maxHeight float64) swiftui.View {
	a.mu.Lock()
	history := make([]float64, len(a.heapHistory))
	copy(history, a.heapHistory)
	a.mu.Unlock()
	if len(history) == 0 {
		return swiftui.Text("No data yet").ForegroundStyleNamed("secondary").Padding(20)
	}
	maxVal := 0.0
	for _, v := range history {
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal == 0 {
		maxVal = 1
	}
	var columns []swiftui.Viewable
	for i, v := range history {
		h := math.Max((v/maxVal)*maxHeight, 4)
		columns = append(columns, swiftui.VStack(
			swiftui.Spacer(),
			swiftui.Textf("%.1f", v).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary").MonospacedDigit(),
			swiftui.RoundedRectangle(4).ForegroundStyle(swiftui.ColorRGBA(0.35, 0.65, 1.0, 0.85)).FrameSize(30, h),
			swiftui.Textf("%d", i+1).Font(swiftui.FontCaption2).ForegroundStyleNamed("tertiary"),
		).FillWidth())
	}
	return swiftui.HStack(columns...).Spacing(4).FillWidth().Padding(12)
}

func (a *dashboardApp) detailsTab() swiftui.View {
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.VStack(
				swiftui.HStack(
					swiftui.Text("Runtime Details").Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold),
					swiftui.Spacer(),
					swiftui.DynamicView(a.lastUpdate, func(ts int) swiftui.View {
						return swiftui.Text("Updated " + time.Unix(int64(ts), 0).Format("15:04:05")).
							Font(swiftui.FontCaption).ForegroundStyleNamed("secondary").MonospacedDigit()
					}),
				),
				swiftui.HStack(
					swiftui.Text("A compact view of runtime health, memory layout, and GC behavior.").
						Font(swiftui.FontCallout).ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).Spacing(4),
			swiftui.HStack(
				swiftui.GroupBox("Runtime Snapshot",
					swiftui.VStack(
						infoRow("Version", runtime.Version()),
						infoRow("OS / Arch", runtime.GOOS+"/"+runtime.GOARCH),
						infoRow("CPUs", fmt.Sprintf("%d", runtime.NumCPU())),
						swiftui.DynamicView(a.goroutines, func(g int) swiftui.View {
							return infoRow("Goroutines", fmt.Sprintf("%d", g))
						}),
						swiftui.DynamicView(a.refreshRate, func(rate float64) swiftui.View {
							return infoRow("Refresh", fmt.Sprintf("%.1fs", rate))
						}),
					).Spacing(10).Padding(10),
				).FillWidth(),
				swiftui.GroupBox("Pressure Signals",
					swiftui.DynamicView(a.chartVersion, func(_ int) swiftui.View {
						return runtimeSignalsPanel(a.goroutines.Get(), a.heapMB.Get(), a.sysMB.Get(), a.numGC.Get())
					}),
				).FillWidth(),
			).Spacing(12),
			swiftui.HStack(
				swiftui.GroupBox("Memory Layout",
					swiftui.DynamicView(a.memStats, func(ms runtime.MemStats) swiftui.View {
						return swiftui.VStack(
							infoRow("Heap Alloc", fmtBytes(ms.HeapAlloc)),
							infoRow("Heap Sys", fmtBytes(ms.HeapSys)),
							infoRow("Heap Idle", fmtBytes(ms.HeapIdle)),
							infoRow("Heap In Use", fmtBytes(ms.HeapInuse)),
							infoRow("Stack In Use", fmtBytes(ms.StackInuse)),
							infoRow("Stack Sys", fmtBytes(ms.StackSys)),
						).Spacing(10).Padding(10)
					}),
				).FillWidth(),
				swiftui.GroupBox("Garbage Collection",
					swiftui.DynamicView(a.memStats, func(ms runtime.MemStats) swiftui.View {
						lastGC := "N/A"
						if ms.LastGC > 0 {
							lastGC = time.Unix(0, int64(ms.LastGC)).Format("15:04:05")
						}
						trend, _, _, _ := a.heapTrend()
						return swiftui.VStack(
							infoRow("Cycles", fmt.Sprintf("%d", ms.NumGC)),
							infoRow("Pause Total", fmt.Sprintf("%.2f ms", float64(ms.PauseTotalNs)/1e6)),
							infoRow("Last GC", lastGC),
							infoRow("Heap Trend", trend),
							infoRow("Next GC Goal", fmtBytes(ms.NextGC)),
						).Spacing(10).Padding(10)
					}),
				).FillWidth(),
			).Spacing(12),
			swiftui.GroupBox("Environment",
				swiftui.VStack(
					infoRow("Toolchain", runtime.Version()),
					infoRow("Process Model", "Pure-Go SwiftUI via swiftgo"),
					infoRow("Update Loop", "Background sampler + goroutine-safe state"),
					infoRow("Primary Signals", "Heap, scheduler load, system bytes, GC"),
				).Spacing(10).Padding(10),
			).FillWidth(),
		).Spacing(16).Padding(24),
	).TabItem("Details", "list.bullet.rectangle")
}

func infoRow(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).FontWeight(swiftui.WeightMedium).MonospacedDigit(),
	).View
}

func fmtBytes(b uint64) string {
	return fmt.Sprintf("%.2f MB", float64(b)/(1<<20))
}

func (a *dashboardApp) controlsTab() swiftui.View {
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.VStack(
				swiftui.HStack(
					swiftui.Text("Controls").Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold),
					swiftui.Spacer(),
				),
				swiftui.HStack(
					swiftui.Text("Drive load, tune the refresh loop, and watch the runtime respond in the other tabs.").
						Font(swiftui.FontCallout).ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).Spacing(4),
			swiftui.HStack(
				metricCard("bolt.fill", "Goroutines", a.goroutines, 0.35, 0.65, 1.0),
				metricCard("memorychip.fill", "Heap MB", a.heapMB, 0.9, 0.5, 0.2),
				metricCard("cpu", "Sys MB", a.sysMB, 0.3, 0.7, 1.0),
				metricCard("arrow.triangle.2.circlepath", "GC Cycles", a.numGC, 0.3, 0.8, 0.4),
			).Spacing(12),
			swiftui.HStack(
				swiftui.GroupBox("Load Injection",
					swiftui.VStack(
						swiftui.Text("Create visible movement in the sampler by forcing collection, allocating heap, or adding temporary workers.").
							Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
						swiftui.Button("Force GC", func() {
							go func() {
								runtime.GC()
								a.sample()
							}()
						}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).
							ControlSize(swiftui.ControlSizeLarge),
						swiftui.Button("Allocate 10 MB", func() {
							go func() {
								b := make([]byte, 10<<20)
								for i := range b {
									b[i] = byte(i)
								}
								a.mu.Lock()
								a.ballast = append(a.ballast, b)
								a.mu.Unlock()
								a.sample()
							}()
						}).ButtonStyle(swiftui.ButtonStyleBordered),
						swiftui.Button("Release Ballast", func() {
							go func() {
								a.mu.Lock()
								a.ballast = nil
								a.mu.Unlock()
								runtime.GC()
								a.sample()
							}()
						}).ButtonStyle(swiftui.ButtonStyleBordered),
						swiftui.Stepper("Spawn Count", a.spawnCount.Binding(), 1, 100),
						swiftui.Button("Spawn Goroutines", func() {
							for range a.spawnCount.Get() {
								go func() { time.Sleep(30 * time.Second) }()
							}
							go a.sample()
						}).ButtonStyle(swiftui.ButtonStyleBordered),
					).Spacing(12).Padding(10),
				).FillWidth(),
				swiftui.GroupBox("Refresh Loop",
					swiftui.VStack(
						swiftui.Toggle("Auto-Refresh", a.autoRefresh.Binding()),
						swiftui.Slider("Refresh Rate (s)", a.refreshRate.Binding(), 0.5, 5.0),
						swiftui.VStack(
							swiftui.DynamicView(a.autoRefresh, func(active bool) swiftui.View {
								mode := "Paused"
								if active {
									mode = "Running"
								}
								return infoRow("Mode", mode)
							}),
							swiftui.DynamicView(a.refreshRate, func(rate float64) swiftui.View {
								return infoRow("Cadence", fmt.Sprintf("%.1fs", rate))
							}),
							infoRow("Recommended Flow", "Force load, then inspect Overview"),
						).Spacing(10).Padding(10),
					).Spacing(12).Padding(10),
				).FillWidth(),
			).Spacing(12),
			swiftui.GroupBox("Suggested Checks",
				swiftui.VStack(
					infoRow("1", "Force GC and confirm cycles rise without a heap spike."),
					infoRow("2", "Allocate memory and watch Heap Pressure grow in Overview."),
					infoRow("3", "Spawn workers and confirm Scheduler Load reacts immediately."),
				).Spacing(10).Padding(10),
			).FillWidth(),
		).Spacing(16).Padding(24),
	).TabItem("Controls", "slider.horizontal.3")
}
