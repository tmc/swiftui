//go:build darwin && arm64

// Command layout demonstrates SwiftUI layout composition and visual styling from Go.
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

const (
	layoutWidth  = 720
	layoutHeight = 600
)

func main() {
	status := swiftui.NewState("Ready.")
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Layout Demo",
			Width:  layoutWidth,
			Height: layoutHeight,
			Root:   layoutView(status),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func layoutView(status *swiftui.State[string]) swiftui.View {
	return swiftui.ZStack(
		background(),
		swiftui.ScrollView(
			swiftui.VStack(
				header(),
				swiftui.HStack(
					statCard("Active Users", "42", "This week", "person.2.fill", 0.27, 0.62, 1.0),
					statCard("Open Events", "128", "Current total", "bolt.fill", 0.96, 0.47, 0.29),
					statCard("Monthly Revenue", "$9.8k", "Month to date", "banknote.fill", 0.28, 0.78, 0.44),
				).Spacing(12),
				swiftui.HStack(
					trafficPanel().FillWidth(),
					checklistPanel().FillWidth(),
				).Spacing(12),
				swiftui.HStack(
					activityPanel().FillWidth(),
					actionsPanel(status).FillWidth(),
				).Spacing(12),
			).Spacing(12).Padding(16),
		),
	).ColorScheme(swiftui.ColorSchemeDark)
}

func background() swiftui.View {
	return swiftui.ZStack(
		swiftui.ColorRGBA(0.07, 0.08, 0.10, 1.0).View(),
		swiftui.Circle().
			ForegroundStyle(swiftui.ColorRGBA(0.20, 0.34, 0.52, 0.08)).
			FrameSize(260, 260).
			Offset(-240, -220).
			Blur(96),
	).View
}

func header() swiftui.View {
	return swiftui.HStack(
		swiftui.VStack(
			swiftui.HStack(
				swiftui.Text("Operations").
					Font(swiftui.FontLargeTitle).
					FontWeight(swiftui.WeightBold),
				swiftui.Spacer(),
			),
			swiftui.HStack(
				swiftui.Text("A compact example built from stacks, cards, and panels.").
					Font(swiftui.FontSubheadline).
					ForegroundStyleNamed("secondary"),
				swiftui.Spacer(),
			),
		).Spacing(1),
	).Spacing(12).View
}

func statCard(title, value, note, icon string, r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.ImageSystem(icon).
				ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).
				ImageScale(swiftui.ImageScaleMedium),
			swiftui.Spacer(),
			swiftui.Text(note).
				Font(swiftui.FontCaption).
				FontWeight(swiftui.WeightSemibold).
				ForegroundStyleNamed("secondary"),
		),
		swiftui.HStack(
			swiftui.Text(value).
				Font(swiftui.SystemFont(26)).
				FontWeight(swiftui.WeightBold).
				MonospacedDigit().
				ForegroundStyle(swiftui.ColorRGBA(1, 1, 1, 0.96)),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(title).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
	).Spacing(6).Padding(12).
		FillWidth().
		BackgroundColor(swiftui.ColorRGBA(0.11, 0.13, 0.16, 0.92)).
		CornerRadius(16).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.10), 10, 0, 4)
}

func trafficPanel() swiftui.View {
	return panel("Weekly Snapshot",
		swiftui.VStack(
			swiftui.HStack(
				panelMetric("Visits", "18.4k"),
				panelMetric("Conversion", "4.8%"),
			).Spacing(10),
			progressLine("Monday", 0.82, 0.27, 0.62, 1.0),
			progressLine("Tuesday", 0.63, 0.96, 0.47, 0.29),
		).Spacing(10).View,
	)
}

func panelMetric(label, value string) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.Text(value).
				Font(swiftui.FontTitle3).
				FontWeight(swiftui.WeightBold).
				MonospacedDigit(),
			swiftui.Spacer(),
		),
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption2).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
		),
	).Spacing(4).Padding(8).
		FillWidth().
		BackgroundColor(swiftui.ColorRGBA(1, 1, 1, 0.04)).
		CornerRadius(12)
}

func progressLine(label string, value, r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.Text(label).
				Font(swiftui.FontCaption).
				ForegroundStyleNamed("secondary"),
			swiftui.Spacer(),
			swiftui.Text(percentString(value)).
				Font(swiftui.FontCaption).
				FontWeight(swiftui.WeightSemibold).
				MonospacedDigit(),
		),
		swiftui.ProgressViewValue(value, 1.0).
			Tint(swiftui.ColorRGBA(r, g, b, 1.0)),
	).Spacing(6).View
}

func checklistPanel() swiftui.View {
	return panel("Release Checklist",
		swiftui.VStack(
			checklistRow("Copy approved", "checkmark.circle.fill", 0.28, 0.78, 0.44),
			swiftui.Divider(),
			checklistRow("Demo build signed", "checkmark.circle.fill", 0.28, 0.78, 0.44),
			swiftui.Divider(),
			checklistRow("Assets exported", "clock.fill", 0.96, 0.68, 0.24),
		).Spacing(6).View,
	)
}

func checklistRow(label, icon string, r, g, b float64) swiftui.View {
	return swiftui.HStack(
		swiftui.ImageSystem(icon).
			ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1.0)).
			ImageScale(swiftui.ImageScaleSmall),
		swiftui.Text(label).
			Font(swiftui.FontBody),
		swiftui.Spacer(),
	).Spacing(10).View
}

func activityPanel() swiftui.View {
	return panel("Recent Activity",
		swiftui.VStack(
			activityRow("New enterprise signup", "person.crop.circle.badge.plus"),
			swiftui.Divider(),
			activityRow("Invoice batch cleared", "creditcard.fill"),
		).Spacing(6).View,
	)
}

func activityRow(label, icon string) swiftui.View {
	return swiftui.HStack(
		swiftui.ImageSystem(icon).
			ForegroundStyleNamed("secondary").
			ImageScale(swiftui.ImageScaleSmall),
		swiftui.Text(label).
			Font(swiftui.FontBody),
		swiftui.Spacer(),
	).Spacing(10).View
}

func actionsPanel(status *swiftui.State[string]) swiftui.View {
	return panel("Quick Actions",
		swiftui.VStack(
			swiftui.HStack(
				actionButton("Export", func() {
					status.Set("Exported weekly snapshot (42 users, 128 events).")
				}),
				actionButton("Status", func() {
					status.Set("All systems operational — 99.98% uptime.")
				}),
			).Spacing(8),
			swiftui.HStack(
				swiftui.DynamicView(status, func(msg string) swiftui.View {
					return swiftui.Text(msg).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary")
				}),
				swiftui.Spacer(),
			),
		).Spacing(8).View,
	)
}

func actionButton(title string, action func()) swiftui.View {
	return swiftui.Button(title, action).
		ButtonStyle(swiftui.ButtonStyleBordered).
		ControlSize(swiftui.ControlSizeRegular).
		FillWidth()
}

func panel(title string, content swiftui.View) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(
			swiftui.Text(title).
				Font(swiftui.FontHeadline).
				ForegroundStyle(swiftui.ColorRGBA(1, 1, 1, 0.94)),
			swiftui.Spacer(),
		),
		content,
	).Spacing(12).Padding(12).
		FillWidth().
		BackgroundColor(swiftui.ColorRGBA(0.10, 0.12, 0.15, 0.92)).
		CornerRadius(18).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.08), 10, 0, 4)
}

func percentString(v float64) string {
	return fmt.Sprintf("%.0f%%", v*100)
}
