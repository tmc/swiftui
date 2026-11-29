//go:build darwin && arm64

// Command tabs demonstrates a polished tabbed workspace built with pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

const (
	tabsWidth  = 720
	tabsHeight = 560
)

type workspaceStyle struct {
	darkMode bool
	fontSize float64
	compact  bool
}

func (s workspaceStyle) spacing(comfortable, compact float64) float64 {
	if s.compact {
		return compact
	}
	return comfortable
}

func (s workspaceStyle) padding(comfortable, compact float64) float64 {
	if s.compact {
		return compact
	}
	return comfortable
}

func main() {
	darkMode := swiftui.NewState(true)
	fontSize := swiftui.NewState(15.0)
	compactMode := swiftui.NewState(false)
	notifications := swiftui.NewState(true)

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Tabs Demo",
			Width:  tabsWidth,
			Height: tabsHeight,
			Render: func() swiftui.Viewable {
				return tabsView(darkMode, fontSize, compactMode, notifications)
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func tabsView(darkMode *swiftui.State[bool], fontSize *swiftui.State[float64], compactMode, notifications *swiftui.State[bool]) swiftui.View {
	style := workspaceStyle{
		darkMode: darkMode.Get(),
		fontSize: fontSize.Get(),
		compact:  compactMode.Get(),
	}
	scheme := swiftui.ColorSchemeLight
	if style.darkMode {
		scheme = swiftui.ColorSchemeDark
	}
	return swiftui.TabView(
		homeTab(style),
		settingsTab(darkMode, fontSize, compactMode, notifications, style),
		aboutTab(style),
	).Font(swiftui.SystemFont(style.fontSize)).ColorScheme(scheme)
}

func homeTab(style workspaceStyle) swiftui.View {
	gap := style.spacing(18, 10)
	cardGap := style.spacing(12, 8)
	pad := style.padding(24, 14)
	boxPad := style.padding(10, 6)
	rowGap := style.spacing(10, 6)
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.VStack(
				swiftui.HStack(
					swiftui.Text("Workspace").
						Font(swiftui.SystemFont(style.fontSize+10)).
						FontWeight(swiftui.WeightBold),
					swiftui.Spacer(),
				),
				swiftui.HStack(
					swiftui.Text("A tabbed shell with overview cards, shared controls, and compact supporting detail.").
						Font(swiftui.SystemFont(style.fontSize)).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).Spacing(4),

			swiftui.HStack(
				summaryCard("bolt.fill", "Launch Time", "280 ms", "Cold start", 0.35, 0.65, 1.0, style),
				summaryCard("shippingbox.fill", "Bindings", "Pure Go", "Zero bridge", 0.95, 0.55, 0.25, style),
				summaryCard("checkmark.seal.fill", "Checks", "32", "Example suite", 0.3, 0.8, 0.4, style),
			).Spacing(cardGap),

			swiftui.HStack(
				swiftui.GroupBox("Flow",
					swiftui.VStack(
						flowRow("1", "Build in Go", "Compose native views with familiar structs and functions.", style),
						flowRow("2", "Call stock SwiftUI", "State updates cross into SwiftUI via swiftgo without cgo.", style),
						flowRow("3", "Render natively", "macOS layout, animation, and controls stay native.", style),
					).Spacing(rowGap).Padding(boxPad),
				).FillWidth(),
				swiftui.GroupBox("Active Surfaces",
					swiftui.VStack(
						infoRow("Overview", "High-level status and quick context"),
						infoRow("Preferences", "Controls that reshape the current workspace"),
						infoRow("About", "Purpose, constraints, and provenance"),
					).Spacing(rowGap).Padding(boxPad),
				).FillWidth(),
			).Spacing(cardGap),

			swiftui.GroupBox("Architecture Snapshot",
				swiftui.HStack(
					architectureStep("Go", "State + layout"),
					architectureArrow(),
					architectureStep("SwiftGo", "Direct ABI calls"),
					architectureArrow(),
					architectureStep("SwiftUI", "Native rendering"),
				).Spacing(style.spacing(18, 10)).Padding(style.padding(12, 8)),
			).FillWidth(),
		).Spacing(gap).Padding(pad),
	).TabItem("Home", "square.grid.2x2.fill")
}

func settingsTab(darkMode *swiftui.State[bool], fontSize *swiftui.State[float64], compactMode, notifications *swiftui.State[bool], style workspaceStyle) swiftui.View {
	gap := style.spacing(16, 10)
	pad := style.padding(24, 14)
	boxPad := style.padding(10, 6)
	rowGap := style.spacing(12, 6)
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.VStack(
				swiftui.HStack(
					swiftui.Text("Preferences").
						Font(swiftui.SystemFont(style.fontSize+7)).
						FontWeight(swiftui.WeightBold),
					swiftui.Spacer(),
				),
				swiftui.HStack(
					swiftui.Text("Form controls do not need to be bare. Group them around real decisions and visible outcomes.").
						Font(swiftui.SystemFont(style.fontSize)).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).Spacing(4),

			swiftui.HStack(
				swiftui.GroupBox("Appearance",
					swiftui.VStack(
						swiftui.Toggle("Dark palette", darkMode.Binding()),
						swiftui.Slider("Font size", fontSize.Binding(), 11, 24),
						swiftui.Toggle("Compact density", compactMode.Binding()),
						infoRow("Preview", previewSummary(darkMode, fontSize, compactMode)),
					).Spacing(rowGap).Padding(boxPad),
				).FillWidth(),

				swiftui.GroupBox("Behavior",
					swiftui.VStack(
						swiftui.Toggle("Notifications", notifications.Binding()),
						infoRow("Autosave", "Enabled every 30 seconds"),
						infoRow("Sync", "Local-first with remote replay"),
						infoRow("Keyboard", "Command palette + tab navigation"),
					).Spacing(rowGap).Padding(boxPad),
				).FillWidth(),
			).Spacing(style.spacing(12, 8)),

			swiftui.GroupBox("Current Selection",
				swiftui.VStack(
					infoRow("Theme", onOffLabel(darkMode.Get(), "Dark", "Light")),
					infoRow("Type Scale", fmt.Sprintf("%.0f pt", fontSize.Get())),
					infoRow("Density", onOffLabel(compactMode.Get(), "Compact", "Comfortable")),
					infoRow("Notifications", onOffLabel(notifications.Get(), "Enabled", "Muted")),
				).Spacing(style.spacing(10, 6)).Padding(boxPad),
			).FillWidth(),
		).Spacing(gap).Padding(pad),
	).TabItem("Settings", "slider.horizontal.3")
}

func aboutTab(style workspaceStyle) swiftui.View {
	return swiftui.VStack(
		swiftui.Spacer(),
		swiftui.ZStack(
			swiftui.Circle().
				ForegroundStyle(swiftui.ColorRGBA(0.2, 0.45, 0.9, 0.16)).
				FrameSize(132, 132),
			swiftui.Circle().Stroke(swiftui.ColorRGBA(0.2, 0.45, 0.9, 0.35), 1.5).
				FrameSize(132, 132),
			swiftui.ImageSystem("swift").
				ForegroundStyle(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
				ImageScale(swiftui.ImageScaleLarge),
		),
		swiftui.Text("SwiftUI for Go").
			Font(swiftui.SystemFont(style.fontSize+10)).
			FontWeight(swiftui.WeightBold),
		swiftui.Text("Native macOS interfaces from plain Go.\nThe point is not novelty. The point is staying productive without giving up platform quality.").
			Font(swiftui.SystemFont(style.fontSize)).
			ForegroundStyleNamed("secondary").
			MultilineTextAlignment(swiftui.TextAlignmentCenter),
		swiftui.HStack(
			aboutPillar("No cgo", "pure-Go swiftgo", style),
			aboutPillar("Native", "SwiftUI surfaces", style),
			aboutPillar("Runnable", "go run examples", style),
		).Spacing(style.spacing(12, 8)),
		swiftui.Link("View Repository", "https://github.com/tmc/swiftui").
			ButtonStyle(swiftui.ButtonStyleBordered),
		swiftui.Spacer(),
	).Spacing(style.spacing(20, 12)).Padding(style.padding(40, 20)).TabItem("About", "info.circle.fill")
}

func summaryCard(icon, label, value, note string, r, g, b float64, style workspaceStyle) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.ImageSystem(icon).
				ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).
				ImageScale(swiftui.ImageScaleSmall).
				AccessibilityHidden(true),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(value).
				Font(swiftui.SystemFont(style.fontSize+6)).
				FontWeight(swiftui.WeightBold),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(note).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("tertiary"),
			swiftui.Spacer(),
		),
	).Spacing(style.spacing(8, 4)).Padding(style.padding(12, 8)).
		BackgroundStyle(swiftui.BackgroundRegularMaterial).
		CornerRadius(10).
		AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%s, %s", value, note))
}

func flowRow(step, title, body string, style workspaceStyle) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(step).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightBold).
			ForegroundStyle(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
			FrameSize(18, 18),
		swiftui.VStack(
			swiftui.HStack(
				swiftui.Text(title).
					Font(swiftui.SystemFont(style.fontSize)).
					FontWeight(swiftui.WeightSemibold),
				swiftui.Spacer(),
			),
			swiftui.HStack(
				swiftui.Text(body).
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Spacer(),
			),
		).Spacing(2).FillWidth(),
	).Spacing(style.spacing(10, 6)).AccessibilityLabel(fmt.Sprintf("Step %s: %s", step, title)).
		AccessibilityValue(body)
}

func architectureStep(title, body string) swiftui.View {
	return swiftui.VStack(
		swiftui.Text(title).
			Font(swiftui.FontHeadline).
			FontWeight(swiftui.WeightBold),
		swiftui.Text(body).
			Font(swiftui.FontCaption).
			ForegroundStyleNamed("secondary"),
	).Spacing(6).FillWidth().
		AccessibilityLabel(title).
		AccessibilityValue(body)
}

func architectureArrow() swiftui.View {
	return swiftui.ImageSystem("arrow.right").
		ForegroundStyleNamed("tertiary").
		ImageScale(swiftui.ImageScaleSmall).
		AccessibilityHidden(true)
}

func aboutPillar(title, body string, style workspaceStyle) swiftui.View {
	return swiftui.VStack(
		swiftui.Text(title).
			Font(swiftui.FontHeadline).
			FontWeight(swiftui.WeightSemibold),
		swiftui.Text(body).
			Font(swiftui.FontCaption).
			ForegroundStyleNamed("secondary"),
	).Spacing(6).Padding(style.padding(12, 8)).
		BackgroundStyle(swiftui.BackgroundThinMaterial).
		CornerRadius(10).
		AccessibilityLabel(title).
		AccessibilityValue(body)
}

func previewSummary(darkMode *swiftui.State[bool], fontSize *swiftui.State[float64], compactMode *swiftui.State[bool]) string {
	theme := onOffLabel(darkMode.Get(), "dark", "light")
	density := onOffLabel(compactMode.Get(), "compact", "comfortable")
	return fmt.Sprintf("%s, %.0f pt, %s", theme, fontSize.Get(), density)
}

func onOffLabel(v bool, on, off string) string {
	if v {
		return on
	}
	return off
}

func infoRow(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).FontWeight(swiftui.WeightMedium),
	).AccessibilityLabel(label).
		AccessibilityValue(value)
}
