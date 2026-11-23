//go:build darwin && arm64

// Command pure-tabs demonstrates native SwiftUI tabs and Go-backed preferences.
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui/pure"
)

type workspace struct {
	darkMode, compactMode, notifications *pure.State[bool]
	fontSize                             *pure.State[int]
}

func newWorkspace() *workspace {
	return &workspace{
		darkMode:      pure.NewState(true),
		compactMode:   pure.NewState(false),
		notifications: pure.NewState(true),
		fontSize:      pure.NewState(15),
	}
}

func main() {
	w := newWorkspace()
	pure.Main(func() {
		if err := pure.RunWindow("Tabs Demo", 720, 560, w.render); err != nil {
			log.Fatal(err)
		}
	})
}

func (w *workspace) render() pure.Viewable {
	return pure.TabView(homeTab(), w.settingsTab(), aboutTab())
}

func vStack(spacing float64, children ...pure.Viewable) pure.View {
	return pure.VStack(children...).Spacing(spacing).View
}

func hStack(spacing float64, children ...pure.Viewable) pure.View {
	return pure.HStack(children...).Spacing(spacing).View
}

func (w *workspace) fontSizeBinding() pure.Binding[float64] {
	return pure.NewBinding(
		func() float64 { return float64(w.fontSize.Get()) },
		func(size float64) { w.fontSize.Set(int(size)) },
	)
}

func homeTab() pure.View {
	return pure.ScrollView(
		vStack(18,
			vStack(4,
				pure.HStack(
					pure.Text("Workspace").
						Font(pure.FontTitle).
						FontWeight(pure.WeightBold),
					pure.Spacer(),
				),
				pure.HStack(
					pure.Text("A tabbed shell with overview cards, shared controls, and compact supporting detail.").
						Font(pure.FontCallout).
						ForegroundStyle(pure.ColorSecondary),
					pure.Spacer(),
				),
			),

			hStack(12,
				summaryCard("bolt.fill", "Launch Time", "280 ms", "Cold start", 0.35, 0.65, 1.0),
				summaryCard("shippingbox.fill", "Bridges", "14", "Loaded overlays", 0.95, 0.55, 0.25),
				summaryCard("checkmark.seal.fill", "Checks", "26", "Example suite", 0.3, 0.8, 0.4),
			),

			hStack(12,
				pure.GroupBox("Flow",
					vStack(10,
						flowRow("1", "Build in Go", "Compose native views with familiar structs and functions."),
						flowRow("2", "Bridge through purego", "State updates cross into Swift without cgo."),
						flowRow("3", "Render in SwiftUI", "macOS layout, animation, and controls stay native."),
					).Padding(10),
				).MaxFrame(-1, 0),
				pure.GroupBox("Active Surfaces",
					vStack(10,
						infoRow("Overview", "High-level status and quick context"),
						infoRow("Preferences", "Controls that reshape the current workspace"),
						infoRow("About", "Purpose, constraints, and provenance"),
					).Padding(10),
				).MaxFrame(-1, 0),
			),

			pure.GroupBox("Architecture Snapshot",
				hStack(18,
					architectureStep("Go", "State + layout"),
					architectureArrow(),
					architectureStep("Bridge", "Callbacks + views"),
					architectureArrow(),
					architectureStep("SwiftUI", "Native rendering"),
				).Padding(12),
			).MaxFrame(-1, 0),
		).Padding(24),
	).View.TabItem("Home", "square.grid.2x2.fill")
}

func (w *workspace) settingsTab() pure.View {
	return pure.ScrollView(
		vStack(16,
			vStack(4,
				pure.HStack(
					pure.Text("Preferences").
						Font(pure.FontTitle2).
						FontWeight(pure.WeightBold),
					pure.Spacer(),
				),
				pure.HStack(
					pure.Text("Form controls do not need to be bare. Group them around real decisions and visible outcomes.").
						Font(pure.FontCallout).
						ForegroundStyle(pure.ColorSecondary),
					pure.Spacer(),
				),
			),

			hStack(12,
				pure.GroupBox("Appearance",
					vStack(12,
						pure.Toggle("Dark palette", w.darkMode.Binding()),
						pure.Slider("Font size", w.fontSizeBinding(), 11, 24),
						pure.Toggle("Compact density", w.compactMode.Binding()),
						infoRow("Preview", w.previewSummary()),
					).Padding(10),
				).MaxFrame(-1, 0),

				pure.GroupBox("Behavior",
					vStack(12,
						pure.Toggle("Notifications", w.notifications.Binding()),
						infoRow("Autosave", "Enabled every 30 seconds"),
						infoRow("Sync", "Local-first with remote replay"),
						infoRow("Keyboard", "Command palette + tab navigation"),
					).Padding(10),
				).MaxFrame(-1, 0),
			),

			pure.GroupBox("Current Selection",
				vStack(10,
					infoRow("Theme", onOffLabel(w.darkMode.Get(), "Dark", "Light")),
					infoRow("Type Scale", fmt.Sprintf("%d pt", w.fontSize.Get())),
					infoRow("Density", onOffLabel(w.compactMode.Get(), "Compact", "Comfortable")),
					infoRow("Notifications", onOffLabel(w.notifications.Get(), "Enabled", "Muted")),
				).Padding(10),
			).MaxFrame(-1, 0),
		).Padding(24),
	).View.TabItem("Settings", "slider.horizontal.3")
}

func aboutTab() pure.View {
	return vStack(20,
		pure.Spacer(),
		pure.ZStack(
			pure.Circle().
				ForegroundStyle(pure.ColorRGBA(0.2, 0.45, 0.9, 0.16)).
				FrameSize(132, 132),
			pure.ImageSystem("swift").
				ForegroundStyle(pure.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
				ImageScale(pure.ImageScaleLarge),
		),
		pure.Text("SwiftUI for Go").
			Font(pure.FontTitle).
			FontWeight(pure.WeightBold),
		pure.Text("Native macOS interfaces from plain Go.\nThe point is not novelty. The point is staying productive without giving up platform quality.").
			Font(pure.FontBody).
			ForegroundStyle(pure.ColorSecondary),
		hStack(12,
			aboutPillar("No cgo", "purego bridge"),
			aboutPillar("Native", "SwiftUI surfaces"),
			aboutPillar("Runnable", "go run examples"),
		),
		pure.Link("View Repository", "https://github.com/tmc/swiftui").
			ButtonStyle(pure.ButtonStyleBordered),
		pure.Spacer(),
	).Padding(40).TabItem("About", "info.circle.fill")
}

func summaryCard(icon, label, value, note string, r, g, b float64) pure.View {
	return vStack(8,
		pure.HStack(
			pure.ImageSystem(icon).
				ForegroundStyle(pure.ColorRGBA(r, g, b, 1.0)).
				ImageScale(pure.ImageScaleSmall).
				AccessibilityHidden(true),
			pure.Spacer(),
		),
		pure.HStack(
			pure.Text(value).
				Font(pure.FontTitle2).
				FontWeight(pure.WeightBold),
			pure.Spacer(),
		),
		pure.HStack(
			pure.Text(label).
				Font(pure.FontCaption).
				ForegroundStyle(pure.ColorSecondary),
			pure.Spacer(),
		),
		pure.HStack(
			pure.Text(note).
				Font(pure.FontCaption2).
				ForegroundStyle(pure.ColorSecondary),
			pure.Spacer(),
		),
	).Padding(12).
		BackgroundStyle("regularMaterial").
		CornerRadius(10).
		AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%s, %s", value, note))
}

func flowRow(step, title, body string) pure.View {
	return hStack(10,
		pure.Text(step).
			Font(pure.FontCaption).
			FontWeight(pure.WeightBold).
			ForegroundStyle(pure.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
			FrameSize(18, 18),
		vStack(2,
			pure.HStack(
				pure.Text(title).
					Font(pure.FontCallout).
					FontWeight(pure.WeightSemibold),
				pure.Spacer(),
			),
			pure.HStack(
				pure.Text(body).
					Font(pure.FontCaption).
					ForegroundStyle(pure.ColorSecondary),
				pure.Spacer(),
			),
		).MaxFrame(-1, 0),
	).AccessibilityLabel(fmt.Sprintf("Step %s: %s", step, title)).
		AccessibilityValue(body)
}

func architectureStep(title, body string) pure.View {
	return vStack(6,
		pure.Text(title).
			Font(pure.FontHeadline).
			FontWeight(pure.WeightBold),
		pure.Text(body).
			Font(pure.FontCaption).
			ForegroundStyle(pure.ColorSecondary),
	).MaxFrame(-1, 0).
		AccessibilityLabel(title).
		AccessibilityValue(body)
}

func architectureArrow() pure.View {
	return pure.ImageSystem("arrow.right").
		ForegroundStyle(pure.ColorSecondary).
		ImageScale(pure.ImageScaleSmall).
		AccessibilityHidden(true)
}

func aboutPillar(title, body string) pure.View {
	return vStack(6,
		pure.Text(title).
			Font(pure.FontHeadline).
			FontWeight(pure.WeightSemibold),
		pure.Text(body).
			Font(pure.FontCaption).
			ForegroundStyle(pure.ColorSecondary),
	).Padding(12).
		BackgroundStyle("thinMaterial").
		CornerRadius(10).
		AccessibilityLabel(title).
		AccessibilityValue(body)
}

func (w *workspace) previewSummary() string {
	theme := onOffLabel(w.darkMode.Get(), "dark", "light")
	density := onOffLabel(w.compactMode.Get(), "compact", "comfortable")
	return fmt.Sprintf("%s, %d pt, %s", theme, w.fontSize.Get(), density)
}

func onOffLabel(v bool, on, off string) string {
	if v {
		return on
	}
	return off
}

func infoRow(label, value string) pure.View {
	return pure.HStack(
		pure.Text(label).
			ForegroundStyle(pure.ColorSecondary),
		pure.Spacer(),
		pure.Text(value).
			FontWeight(pure.WeightMedium),
	).AccessibilityLabel(label).
		AccessibilityValue(value)
}
