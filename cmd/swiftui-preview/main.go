//go:build darwin && arm64

// Command swiftui-preview compiles unmodified Swift source files and hosts
// their SwiftUI #Preview blocks in a live, interactive macOS preview app
// without Xcode or cgo.
//
// For full MCP server integration, remote ctl commands, and multi-agent
// preview workflows, see github.com/tmc/swiftpreview.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./cmd/swiftui-preview [flags] [file.swift ...]
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/preview"
)

// applyAppAppearance sets NSApplication.sharedApplication.appearance so the
// native macOS window titlebar, backing surface, and scrollbars match the
// requested dark/light scheme (preventing white-on-white chrome when toggling
// dark mode on a light-mode system).
func applyAppAppearance(dark bool) {
	name := "NSAppearanceNameAqua"
	if dark {
		name = "NSAppearanceNameDarkAqua"
	}
	set := func() {
		nsStr := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), name)
		app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
		if app == 0 {
			return
		}
		appearance := objc.ID(objc.GetClass("NSAppearance")).Send(objc.RegisterName("appearanceNamed:"), nsStr)
		if appearance != 0 {
			app.Send(objc.RegisterName("setAppearance:"), appearance)
		}
	}
	if err := ui.RunOnMain(set); err != nil {
		set()
	}
}

type pngRenderer string

const (
	rendererHosting       pngRenderer = "hosting"
	rendererImageRenderer pngRenderer = "imagerenderer"
)

func parsePNGRenderer(s string) (pngRenderer, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", string(rendererHosting):
		return rendererHosting, nil
	case string(rendererImageRenderer):
		return rendererImageRenderer, nil
	default:
		return "", fmt.Errorf("invalid -renderer %q (must be %q or %q)", s, rendererHosting, rendererImageRenderer)
	}
}

type pngExportConfig struct {
	Renderer pngRenderer
	Width    float64
	Height   float64
	Scale    float64
	Fit      bool
	Dark     bool
}

func (c pngExportConfig) hostingOptions() ui.RenderOptions {
	scale := c.Scale
	if scale <= 0 {
		scale = 2
	}
	opts := ui.RenderOptions{
		Scale: scale,
		Fit:   c.Fit,
		Dark:  c.Dark,
	}
	if !c.Fit {
		opts.Width = c.Width
		opts.Height = c.Height
	}
	return opts
}

func renderPreviewPNG(outPath string, view ui.View, cfg pngExportConfig) error {
	scheme := ui.ColorSchemeLight
	if cfg.Dark {
		scheme = ui.ColorSchemeDark
	}
	styled := view.ColorScheme(scheme)
	switch cfg.Renderer {
	case "", rendererHosting:
		_, err := ui.RenderHostingPNG(outPath, styled, cfg.hostingOptions())
		return err
	case rendererImageRenderer:
		scale := cfg.Scale
		if scale <= 0 {
			scale = 2
		}
		return ui.RenderPNG(outPath, styled, cfg.Width, cfg.Height, scale)
	default:
		return fmt.Errorf("unknown renderer %q", cfg.Renderer)
	}
}

const builtinSampleSwift = `import SwiftUI

struct InteractiveCounterPreview: View {
    @State private var count = 4
    @State private var step = 1.0
    @State private var accentOn = true

    var body: some View {
        VStack(spacing: 18) {
            HStack {
                Image(systemName: "swift")
                    .font(.title2)
                    .foregroundStyle(accentOn ? .orange : .secondary)
                Text("Live SwiftUI #Preview")
                    .font(.title2.bold())
                Spacer()
                Text("Step: \(Int(step))")
                    .font(.caption.monospacedDigit())
                    .padding(.horizontal, 10)
                    .padding(.vertical, 4)
                    .background(.thinMaterial, in: Capsule())
            }

            Text("\(count)")
                .font(.system(size: 56, weight: .bold, design: .rounded))
                .monospacedDigit()
                .contentTransition(.numericText())

            HStack(spacing: 12) {
                Button {
                    withAnimation(.spring(duration: 0.25)) { count -= Int(step) }
                } label: {
                    Label("Decrement", systemImage: "minus.circle.fill")
                }
                .buttonStyle(.bordered)

                Button {
                    withAnimation(.spring(duration: 0.25)) { count += Int(step) }
                } label: {
                    Label("Increment", systemImage: "plus.circle.fill")
                }
                .buttonStyle(.borderedProminent)

                Button("Reset") {
                    withAnimation(.spring(duration: 0.25)) { count = 0 }
                }
                .buttonStyle(.bordered)
            }

            Slider(value: $step, in: 1...10, step: 1) {
                Text("Step")
            }
            Toggle("Warm Accent", isOn: $accentOn)
        }
        .padding(24)
        .frame(width: 420)
        .background(
            RoundedRectangle(cornerRadius: 20, style: .continuous)
                .fill(.regularMaterial)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 20, style: .continuous)
                .strokeBorder(.primary.opacity(0.12), lineWidth: 1)
        )
        .padding(24)
    }
}

struct GradientHeroCard: View {
    @State private var expanded = false
    @State private var glow = 0.7

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Image(systemName: "sparkles")
                    .font(.title2)
                    .foregroundStyle(.yellow)
                Text("Pure Go Preview Canvas")
                    .font(.headline)
                    .foregroundStyle(.white)
                Spacer()
                Text("CGO=0")
                    .font(.caption.monospaced().bold())
                    .foregroundStyle(.white.opacity(0.9))
                    .padding(.horizontal, 8)
                    .padding(.vertical, 4)
                    .background(.white.opacity(0.18), in: Capsule())
            }

            Text("Compiled directly with swiftc and discovered from __TEXT,__swift5_proto without Xcode.")
                .font(.subheadline)
                .foregroundStyle(.white.opacity(0.88))

            if expanded {
                VStack(alignment: .leading, spacing: 8) {
                    Slider(value: $glow, in: 0.2...1.0)
                    Text("Glow intensity: \(Int(glow * 100))%")
                        .font(.caption.monospacedDigit())
                        .foregroundStyle(.white.opacity(0.85))
                }
                .transition(.opacity)
            }

            Button(expanded ? "Hide Controls" : "Show Controls") {
                withAnimation(.easeInOut(duration: 0.2)) { expanded.toggle() }
            }
            .buttonStyle(.borderedProminent)
            .tint(.white.opacity(0.24))
        }
        .padding(24)
        .frame(width: 440)
        .background(
            LinearGradient(
                colors: [
                    Color(red: 0.16, green: 0.24, blue: 0.68).opacity(glow),
                    Color(red: 0.45, green: 0.18, blue: 0.62).opacity(glow)
                ],
                startPoint: .topLeading,
                endPoint: .bottomTrailing
            ),
            in: RoundedRectangle(cornerRadius: 22, style: .continuous)
        )
        .shadow(color: .black.opacity(0.25), radius: 16, y: 8)
        .padding(24)
    }
}

struct QuickFormPreview: View {
    @State private var name = "Gopher"
    @State private var notifications = true
    @State private var theme = 0

    var body: some View {
        Form {
            TextField("Display Name", text: $name)
            Toggle("Enable Notifications", isOn: $notifications)
            Picker("Palette", selection: $theme) {
                Text("System").tag(0)
                Text("Ocean").tag(1)
                Text("Sunset").tag(2)
            }
            .pickerStyle(.segmented)
            HStack {
                Text("Greeting:")
                    .foregroundStyle(.secondary)
                Spacer()
                Text("Hello, \(name.isEmpty ? "World" : name)!")
                    .fontWeight(.semibold)
            }
        }
        .formStyle(.grouped)
        .frame(width: 420, height: 260)
    }
}

#Preview("Interactive Counter") {
    InteractiveCounterPreview()
}

#Preview("Gradient Hero Card") {
    GradientHeroCard()
}

#Preview("Quick Form") {
    QuickFormPreview()
}
`

type previewApp struct {
	files         []string
	tempDir       string
	renderer      pngRenderer
	baseBundle    *preview.Bundle
	reloadSeq     atomic.Int64
	swapSeq       atomic.Int64
	reloading     atomic.Bool
	pendingReload atomic.Bool

	bundle       *ui.State[*preview.Bundle]
	selected     *ui.State[int]
	darkMode     *ui.State[bool]
	watching     *ui.State[bool]
	isReloading  *ui.State[bool]
	justUpdated  *ui.State[bool]
	lastReloadMS *ui.State[int64]
	status       *ui.State[string]
	loadError    *ui.State[string]
}

func newPreviewApp(files []string, watch bool) (*previewApp, error) {
	var tempDir string
	if len(files) == 0 {
		dir, err := os.MkdirTemp("", "swiftui-preview-sample")
		if err != nil {
			return nil, err
		}
		samplePath := filepath.Join(dir, "SamplePreviews.swift")
		if err := os.WriteFile(samplePath, []byte(builtinSampleSwift), 0o644); err != nil {
			_ = os.RemoveAll(dir)
			return nil, err
		}
		tempDir = dir
		files = []string{samplePath}
	}

	app := &previewApp{
		files:        files,
		tempDir:      tempDir,
		renderer:     rendererHosting,
		bundle:       ui.NewState[*preview.Bundle](nil),
		selected:     ui.NewState(0),
		darkMode:     ui.NewState(true),
		watching:     ui.NewState(watch),
		isReloading:  ui.NewState(false),
		justUpdated:  ui.NewState(false),
		lastReloadMS: ui.NewState[int64](0),
		status:       ui.NewState("Compiling…"),
		loadError:    ui.NewState(""),
	}
	if err := app.reload(); err != nil {
		return app, err
	}
	return app, nil
}

func (a *previewApp) cleanup() {
	if a.tempDir != "" {
		_ = os.RemoveAll(a.tempDir)
	}
}

func animateState(anim ui.Animation, update func()) {
	if err := ui.WithAnimation(anim, update); err != nil {
		update()
	}
}

func (a *previewApp) reloadAsync() {
	a.pendingReload.Store(true)
	if !a.reloading.CompareAndSwap(false, true) {
		return
	}
	go a.runReloadLoop()
}

func (a *previewApp) runReloadLoop() {
	for {
		a.pendingReload.Store(false)
		_ = a.reload()
		if a.pendingReload.Load() {
			continue
		}
		a.reloading.Store(false)
		if !a.pendingReload.Load() || !a.reloading.CompareAndSwap(false, true) {
			return
		}
	}
}

func (a *previewApp) reload() error {
	start := time.Now()
	seq := a.reloadSeq.Add(1)
	animateState(ui.EaseInOutAnimation(0.2), func() {
		a.isReloading.Set(true)
		a.justUpdated.Set(false)
		a.status.Set("Compiling…")
	})

	opts := preview.CompileOptions{
		Salt: fmt.Sprintf("r%d", seq),
	}
	if a.baseBundle != nil && a.baseBundle.ModuleName != "" {
		opts.ModuleName = a.baseBundle.ModuleName
	}
	b, err := preview.CompileAndLoadWithOptions(opts, a.files...)
	if err != nil {
		animateState(ui.EaseInOutAnimation(0.2), func() {
			a.isReloading.Set(false)
			a.justUpdated.Set(false)
			a.loadError.Set(err.Error())
			a.status.Set("Build failed")
		})
		return err
	}

	elapsed := time.Since(start)
	elapsedMS := elapsed.Milliseconds()
	entries := b.Entries()
	showUpdated := seq > 1

	// Try in-place TX hot patch first to preserve @State across body/layout edits.
	hotPatched := false
	if a.baseBundle != nil && a.baseBundle.CanHotPatch(b) {
		if n, patchErr := a.baseBundle.ApplyHotPatch(b); patchErr == nil && n > 0 {
			hotPatched = true
		}
	}

	animateState(ui.EaseInOutAnimation(0.18), func() {
		if !hotPatched {
			var prevEntries []*preview.Entry
			if prevBundle := a.bundle.Peek(); prevBundle != nil {
				prevEntries = prevBundle.Entries()
			}
			nextSel := selectEntryIndex(prevEntries, a.selected.Peek(), entries)
			a.baseBundle = b
			a.swapSeq.Add(1)
			a.bundle.Set(b)
			a.selected.Set(nextSel)
		}
		a.loadError.Set("")
		a.lastReloadMS.Set(elapsedMS)
		a.isReloading.Set(false)
		a.justUpdated.Set(showUpdated)
		if hotPatched {
			a.status.Set(formatHotReloadStatus(elapsed))
		} else {
			a.status.Set(formatReloadStatus(len(entries), elapsed))
		}
	})
	if hotPatched {
		_ = preview.InvalidateAllGraphs()
	}

	if showUpdated {
		go func(doneSeq int64) {
			time.Sleep(1800 * time.Millisecond)
			if a.reloadSeq.Load() != doneSeq || a.isReloading.Peek() {
				return
			}
			animateState(ui.EaseInOutAnimation(0.25), func() {
				if a.reloadSeq.Load() == doneSeq && !a.isReloading.Peek() {
					a.justUpdated.Set(false)
				}
			})
		}(seq)
	}
	return nil
}

func formatReloadStatus(count int, d time.Duration) string {
	noun := "previews"
	if count == 1 {
		noun = "preview"
	}
	var dur string
	if d < time.Second {
		dur = fmt.Sprintf("%dms", d.Milliseconds())
	} else {
		dur = fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%d %s · %s", count, noun, dur)
}

func formatHotReloadStatus(d time.Duration) string {
	var dur string
	if d < time.Second {
		dur = fmt.Sprintf("%dms", d.Milliseconds())
	} else {
		dur = fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("Hot reload · %s · state kept", dur)
}

const renameLineTolerance = 15

// selectEntryIndex preserves the user's selected #Preview across reloads:
//  1. Exact match on (FileID, Name), breaking ties by closest Line.
//  2. If renamed (no exact match), match a newly-named entry in the same FileID
//     with the closest Line within ±15 lines (or same index if entry count is unchanged).
//  3. Otherwise clamp prevSel into [0, len(next)-1].
func selectEntryIndex(prev []*preview.Entry, prevSel int, next []*preview.Entry) int {
	if len(next) == 0 {
		return 0
	}
	if prevSel < 0 || prevSel >= len(prev) {
		return clampIndex(prevSel, len(next))
	}
	cur := prev[prevSel]

	// 1. Exact match on (FileID, Name), preferring closest line if duplicated.
	bestIdx := -1
	bestDist := 0
	for i, e := range next {
		if e.FileID == cur.FileID && e.Name == cur.Name {
			dist := absInt(e.Line - cur.Line)
			if bestIdx < 0 || dist < bestDist {
				bestIdx = i
				bestDist = dist
			}
		}
	}
	if bestIdx >= 0 {
		return bestIdx
	}

	// Build set of previous (FileID, Name) pairs so existing unchanged entries
	// are not mistaken for a renamed version of cur.
	type entryKey struct {
		fileID string
		name   string
	}
	prevKeys := make(map[entryKey]struct{}, len(prev))
	for _, e := range prev {
		prevKeys[entryKey{fileID: e.FileID, name: e.Name}] = struct{}{}
	}

	// 2. Rename match: new name in the same FileID with closest Line within ±15 lines.
	bestIdx = -1
	bestDist = renameLineTolerance + 1
	for i, e := range next {
		if e.FileID != cur.FileID {
			continue
		}
		if _, existed := prevKeys[entryKey{fileID: e.FileID, name: e.Name}]; existed {
			continue
		}
		dist := absInt(e.Line - cur.Line)
		if dist <= renameLineTolerance && dist < bestDist {
			bestIdx = i
			bestDist = dist
		}
	}
	if bestIdx >= 0 {
		return bestIdx
	}

	// 2b. If count is unchanged and the entry at prevSel in the same file was renamed
	// (even if it shifted by more than renameLineTolerance lines), keep prevSel.
	if len(prev) == len(next) && prevSel < len(next) {
		cand := next[prevSel]
		if cand.FileID == cur.FileID {
			if _, existed := prevKeys[entryKey{fileID: cand.FileID, name: cand.Name}]; !existed {
				return prevSel
			}
		}
	}

	// 3. Clamp to [0, len(next)-1].
	return clampIndex(prevSel, len(next))
}

func clampIndex(idx, n int) int {
	if n <= 0 || idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (a *previewApp) currentEntry() *preview.Entry {
	b := a.bundle.Get()
	if b == nil {
		return nil
	}
	entries := b.Entries()
	if len(entries) == 0 {
		return nil
	}
	idx := a.selected.Get()
	if idx < 0 || idx >= len(entries) {
		idx = 0
	}
	return entries[idx]
}

func (a *previewApp) exportPNG() {
	entry := a.currentEntry()
	if entry == nil {
		return
	}
	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("swiftui-preview-%d.png", time.Now().Unix()))
	cfg := pngExportConfig{
		Renderer: a.renderer,
		Width:    640,
		Height:   480,
		Scale:    2,
		Fit:      true,
		Dark:     a.darkMode.Peek(),
	}
	if err := renderPreviewPNG(outPath, entry.View(), cfg); err != nil {
		a.status.Set(fmt.Sprintf("Export failed: %v", err))
		return
	}
	a.status.Set("Saved " + outPath)
}

func (a *previewApp) view() ui.View {
	b := a.bundle.Get()
	sel := a.selected.Get()
	dark := a.darkMode.Get()
	isWatching := a.watching.Get()
	reloading := a.isReloading.Get()
	updated := a.justUpdated.Get()
	statusText := a.status.Get()
	errText := a.loadError.Get()

	var entries []*preview.Entry
	if b != nil {
		entries = b.Entries()
	}

	sidebarBg := ui.ColorRGB(0.95, 0.95, 0.96)
	detailBg := ui.ColorWhite
	scheme := ui.ColorSchemeLight
	schemeIcon := "sun.max.fill"
	if dark {
		sidebarBg = ui.ColorRGB(0.13, 0.13, 0.15)
		detailBg = ui.ColorRGB(0.10, 0.10, 0.11)
		scheme = ui.ColorSchemeDark
		schemeIcon = "moon.fill"
	}

	sidebarHeader := ui.HStack(
		ui.ImageSystem("eye.fill").ForegroundStyle(ui.ColorBlue),
		ui.Text("Previews").Font(ui.FontHeadline),
		ui.Spacer(),
	).Spacing(6).PaddingEdges(ui.EdgeHorizontal, 12).PaddingEdges(ui.EdgeTop, 12).PaddingEdges(ui.EdgeBottom, 6)

	sidebarListRows := make([]ui.Viewable, 0, len(entries)+1)
	for i, entry := range entries {
		idx := i
		active := idx == sel
		row := ui.HStack(
			ui.VStack(
				ui.Text(entry.Name).Font(ui.FontBody).FontWeight(ui.WeightMedium).LineLimit(1),
				ui.Text(entry.Location()).Font(ui.FontCaption2).ForegroundStyleNamed("secondary").LineLimit(1),
			).Alignment(ui.HorizontalLeading).Spacing(2),
			ui.Spacer(),
		).PaddingEdges(ui.EdgeHorizontal, 10).PaddingEdges(ui.EdgeVertical, 8).FillWidth()
		if active {
			row = row.BackgroundColor(ui.ColorBlue.Opacity(0.28)).CornerRadius(8)
		}
		sidebarListRows = append(sidebarListRows,
			ui.ButtonView(row, func() { a.selected.Set(idx) }).
				ButtonStyle(ui.ButtonStylePlain),
		)
	}
	if len(entries) == 0 {
		sidebarListRows = append(sidebarListRows,
			ui.Text("No #Preview blocks found.").
				Font(ui.FontCaption).
				ForegroundStyleNamed("secondary"),
		)
	}

	sidebar := ui.VStack(
		sidebarHeader,
		ui.ScrollView(
			ui.VStack(sidebarListRows...).
				Alignment(ui.HorizontalLeading).
				Spacing(4).
				PaddingEdges(ui.EdgeHorizontal, 10).
				PaddingEdges(ui.EdgeBottom, 12).
				FillWidth(),
		).Axes(ui.AxisVertical),
	).Alignment(ui.HorizontalLeading).
		Spacing(0).
		FrameWidth(230).
		FillHeight().
		BackgroundColor(sidebarBg).
		Clipped()

	statusIcon := "checkmark.circle.fill"
	statusIconColor := ui.ColorGreen
	statusIconOpacity := 0.0
	if reloading {
		statusIcon = "arrow.triangle.2.circlepath"
		statusIconColor = ui.ColorBlue
		statusIconOpacity = 1.0
	} else if updated && errText == "" {
		statusIconOpacity = 1.0
	}
	statusView := ui.HStack(
		ui.ImageSystem(statusIcon).
			Font(ui.FontCaption).
			ForegroundStyle(statusIconColor).
			Opacity(statusIconOpacity),
		ui.Text(statusText).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1),
	).Spacing(5)

	liveDot := ui.ColorGray.Opacity(0.55)
	liveLabel := "Paused"
	liveBg := ui.ColorGray.Opacity(0.14)
	if isWatching {
		liveDot = ui.ColorGreen
		liveLabel = "Live"
		liveBg = ui.ColorGreen.Opacity(0.14)
	}
	liveToggle := ui.ButtonView(
		ui.HStack(
			ui.Circle().ForegroundStyle(liveDot).FrameSize(7, 7),
			ui.Text(liveLabel).Font(ui.FontCaption).FontWeight(ui.WeightMedium),
		).Spacing(5).
			PaddingEdges(ui.EdgeHorizontal, 8).
			PaddingEdges(ui.EdgeVertical, 3).
			BackgroundRoundedRect(liveBg, 10),
		func() {
			animateState(ui.EaseInOutAnimation(0.15), func() {
				ui.ToggleState(a.watching)
			})
		},
	).ButtonStyle(ui.ButtonStylePlain).Help("Pause / resume live auto-reload on file save")

	toolbar := ui.HStack(
		ui.Text(func() string {
			if sel >= 0 && sel < len(entries) {
				return entries[sel].Name
			}
			return "SwiftUI Preview"
		}()).Font(ui.FontHeadline),
		ui.Spacer(),
		statusView,
		liveToggle,
		ui.ButtonView(ui.ImageSystem(schemeIcon), func() {
			nextDark := !a.darkMode.Peek()
			a.darkMode.Set(nextDark)
			applyAppAppearance(nextDark)
		}).
			ButtonStyle(ui.ButtonStyleBorderless).
			Help("Toggle Light / Dark appearance"),
		ui.ButtonView(ui.ImageSystem("arrow.clockwise"), a.reloadAsync).
			ButtonStyle(ui.ButtonStyleBorderless).
			Help("Recompile & reload Swift files"),
		ui.ButtonView(ui.ImageSystem("camera"), a.exportPNG).
			ButtonStyle(ui.ButtonStyleBorderless).
			Help("Export PNG snapshot"),
	).Spacing(10).PaddingEdges(ui.EdgeHorizontal, 16).PaddingEdges(ui.EdgeVertical, 10)

	var stage ui.View
	switch {
	case errText != "":
		stage = ui.ScrollView(
			ui.Text(errText).
				Font(ui.FontSystemDesign(12, ui.WeightRegular, ui.FontDesignMonospaced)).
				ForegroundStyle(ui.ColorRed).
				Padding(16),
		).FillSize()
	case sel >= 0 && sel < len(entries):
		previewView := entries[sel].View().ID(fmt.Sprintf("preview-%d-%d", a.swapSeq.Load(), sel))
		// A scroll view proposes no size along its axes, which would shrink
		// flexible previews (maxWidth/maxHeight .infinity) to their ideal
		// size. Give the content at least the visible stage size so they
		// fill it, while larger fixed-size previews still scroll.
		stage = ui.GeometryReader(func(geo ui.GeometryProxy) ui.Viewable {
			size := geo.Size()
			return ui.ScrollView(
				previewView.Padding(16).Frame(ui.FrameOptions{
					MinWidth:  size.Width,
					MinHeight: size.Height,
				}),
			).Axes(ui.AxisHorizontal | ui.AxisVertical)
		}).FillSize()
	default:
		stage = ui.VStack(
			ui.Spacer(),
			ui.Text("Select a #Preview from the sidebar.").
				ForegroundStyleNamed("secondary"),
			ui.Spacer(),
		).FillSize()
	}

	// Keep stage's SwiftUI view type structurally identical across reloading
	// transitions so SwiftUI updates in place and preserves @State instead of
	// tearing down and recreating the subtree.
	stageOpacity := 1.0
	stageScale := 1.0
	pillOpacity := 0.0
	if reloading {
		stageOpacity = 0.82
		stageScale = 0.992
		pillOpacity = 1.0
	}
	pillBg := ui.ColorBlack.Opacity(0.72)
	pillFg := ui.ColorWhite
	if !dark {
		pillBg = ui.ColorWhite.Opacity(0.92)
		pillFg = ui.ColorBlack
	}
	pill := ui.HStack(
		ui.ProgressView().ControlSize(ui.ControlSizeSmall),
		ui.Text("Compiling…").
			Font(ui.FontCaption).
			FontWeight(ui.WeightMedium).
			ForegroundStyle(pillFg),
	).Spacing(6).
		PaddingEdges(ui.EdgeHorizontal, 12).
		PaddingEdges(ui.EdgeVertical, 6).
		BackgroundRoundedRect(pillBg, 14).
		Shadow(ui.ColorBlack.Opacity(0.18), 8, 0, 2).
		Padding(12).
		Opacity(pillOpacity)

	stage = stage.
		Opacity(stageOpacity).
		ScaleEffect(stageScale).
		OverlayAligned(pill, ui.AlignTopTrailing)

	detail := ui.VStack(
		toolbar,
		ui.Divider(),
		stage,
	).Spacing(0).FillSize().BackgroundColor(detailBg)

	// Use an HStack split instead of NavigationSplitView so the detail preview
	// remains in the same SwiftUI AttributeGraph across Go state updates,
	// preserving @State inside hot-patched #Preview views.
	return ui.HStack(
		sidebar,
		ui.Divider(),
		detail,
	).Spacing(0).FillSize().BackgroundColor(detailBg).ColorScheme(scheme)
}

func main() {
	pngOut := flag.String("png", "", "render the selected #Preview headlessly to a PNG path and exit")
	index := flag.Int("index", 0, "0-based index of #Preview to select")
	width := flag.Float64("width", 640, "PNG render width in points")
	height := flag.Float64("height", 480, "PNG render height in points")
	renderer := flag.String("renderer", string(rendererHosting), "PNG renderer: hosting (AppKit-backed, default) or imagerenderer (SwiftUI ImageRenderer)")
	fit := flag.Bool("fit", false, "size -png output to the preview's intrinsic fittingSize (hosting renderer)")
	watch := flag.Bool("watch", true, "watch input .swift files and auto-reload on save")
	flag.Parse()

	selectedRenderer, err := parsePNGRenderer(*renderer)
	if err != nil {
		log.Fatal(err)
	}

	files := flag.Args()

	ui.Main(func() {
		app, err := newPreviewApp(files, *watch)
		if err != nil && *pngOut != "" {
			log.Fatal(err)
		}
		defer app.cleanup()
		app.renderer = selectedRenderer

		if *index > 0 {
			app.selected.Set(*index)
		}

		if *pngOut != "" {
			entry := app.currentEntry()
			if entry == nil {
				log.Fatal("no #Preview blocks found")
			}
			cfg := pngExportConfig{
				Renderer: selectedRenderer,
				Width:    *width,
				Height:   *height,
				Scale:    2,
				Fit:      *fit,
				Dark:     app.darkMode.Peek(),
			}
			if err := renderPreviewPNG(*pngOut, entry.View(), cfg); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Rendered %q (%s) -> %s\n", entry.Name, entry.Location(), *pngOut)
			return
		}

		applyAppAppearance(app.darkMode.Peek())

		if len(app.files) > 0 {
			go watchFiles(app.files, app.watching.Peek, app.reloadAsync)
		}

		if err := ui.Run(ui.App{
			StandardMenus: true,
			Windows: []ui.WindowConfig{{
				ID:     "preview",
				Title:  "SwiftUI Preview",
				Width:  960,
				Height: 640,
				Render: func() ui.Viewable { return app.view() },
			}},
		}); err != nil {
			log.Fatal(err)
		}
	})
}

type fileStamp struct {
	modTime time.Time
	size    int64
	exists  bool
}

func statFileStamp(path string) (fileStamp, bool) {
	st, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, false
	}
	return fileStamp{
		modTime: st.ModTime(),
		size:    st.Size(),
		exists:  true,
	}, true
}

func stampChanged(prev, cur fileStamp) bool {
	return !prev.exists || !cur.modTime.Equal(prev.modTime) || cur.size != prev.size
}

func watchFiles(paths []string, shouldReload func() bool, onChange func()) {
	stamps := make(map[string]fileStamp, len(paths))
	for _, p := range paths {
		if st, ok := statFileStamp(p); ok {
			stamps[p] = st
		}
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		changed := false
		for _, p := range paths {
			cur, ok := statFileStamp(p)
			if !ok {
				continue
			}
			if stampChanged(stamps[p], cur) {
				stamps[p] = cur
				changed = true
			}
		}
		if changed && (shouldReload == nil || shouldReload()) {
			onChange()
		}
	}
}
