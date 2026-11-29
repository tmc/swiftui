//go:build darwin && arm64

// Command accessibility demonstrates SwiftUI accessibility modifiers from Go.
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

const (
	accessibilityWidth  = 520
	accessibilityHeight = 680
)

func main() {
	name := swiftui.NewState("")
	volume := swiftui.NewState(50.0)
	status := swiftui.NewState("Activate an action below to hear and inspect status feedback.")
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Accessibility",
			Width:  accessibilityWidth,
			Height: accessibilityHeight,
			Render: func() swiftui.Viewable {
				return accessibilityView(name, volume, status)
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func accessibilityView(name *swiftui.State[string], volume *swiftui.State[float64], status *swiftui.State[string]) swiftui.View {
	return swiftui.ScrollView(accessibilityContent(name, volume, status)).View
}

func accessibilityContent(name *swiftui.State[string], volume *swiftui.State[float64], status *swiftui.State[string]) swiftui.View {
	vol := volume.Get()
	return swiftui.VStack(
		swiftui.Text("Accessibility Showcase").
			Font(swiftui.FontTitle).
			FontWeight(swiftui.WeightBold),

		swiftui.GroupBox("AccessibilityLabel",
			swiftui.VStack(
				swiftui.Text("Overrides the default VoiceOver description. Use it to give meaningful names to icons and images.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.ImageSystem("heart.fill").
					ImageScale(swiftui.ImageScaleLarge).
					ForegroundStyle(swiftui.ColorRGBA(0.9, 0.3, 0.3, 1.0)).
					AccessibilityLabel("Favorite heart icon"),
				swiftui.ImageSystem("globe").
					ImageScale(swiftui.ImageScaleLarge).
					ForegroundStyle(swiftui.ColorRGBA(0.3, 0.6, 1.0, 1.0)).
					AccessibilityLabel("Globe representing international content"),
			).Spacing(10).Padding(8),
		).FillWidth(),

		swiftui.GroupBox("AccessibilityHint",
			swiftui.VStack(
				swiftui.Text("Provides extra context about what happens when an element is activated. VoiceOver reads the hint after a brief pause.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.Button("Save Document", func() {
					label := name.Get()
					if label == "" {
						label = "Untitled"
					}
					status.Set(fmt.Sprintf("Saved document %q (volume %.0f%%).", label, volume.Get()))
				}).
					ButtonStyle(swiftui.ButtonStyleBorderedProminent).
					ControlSize(swiftui.ControlSizeLarge).
					AccessibilityLabel("Save").
					AccessibilityHint("Saves the current document to disk"),
				swiftui.Button("Delete All", func() {
					name.Set("")
					volume.Set(0)
					status.Set("Deleted all items and cleared form state.")
				}).
					ButtonStyle(swiftui.ButtonStyleBordered).
					ForegroundStyle(swiftui.ColorRGBA(0.9, 0.3, 0.3, 1.0)).
					AccessibilityLabel("Delete all items").
					AccessibilityHint("Permanently removes all items from the list"),
				swiftui.Text(status.Get()).
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary").
					AccessibilityLabel("Status").
					AccessibilityValue(status.Get()),
			).Spacing(10).Padding(8),
		).FillWidth(),

		swiftui.GroupBox("AccessibilityHidden",
			swiftui.VStack(
				swiftui.Text("Removes purely decorative elements from the accessibility tree so VoiceOver skips them entirely.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.HStack(
					swiftui.Text("Decorative dividers below are hidden from VoiceOver:").
						Font(swiftui.FontFootnote),
					swiftui.Spacer(),
				),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.ImageSystem("sparkles").
					ImageScale(swiftui.ImageScaleLarge).
					ForegroundStyle(swiftui.ColorRGBA(0.9, 0.75, 0.2, 1.0)).
					AccessibilityHidden(true),
				swiftui.Text("The sparkle icon above is decorative and hidden from assistive technology.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
			).Spacing(10).Padding(8),
		).FillWidth(),

		swiftui.GroupBox("Accessible Form Controls",
			swiftui.VStack(
				swiftui.Text("Form controls with accessibility labels and values provide clear descriptions for screen readers.").
					Font(swiftui.FontCaption).
					ForegroundStyleNamed("secondary"),
				swiftui.Divider().AccessibilityHidden(true),
				swiftui.TextField("Enter your name", name.Binding()).
					AccessibilityLabel("Full name").
					AccessibilityHint("Type your first and last name").
					AccessibilityValue(name.Get()).
					AccessibilityIdentifier("full-name-field"),
				swiftui.Slider("Volume", volume.Binding(), 0, 100).
					AccessibilityLabel("Volume control").
					AccessibilityHint("Adjust the playback volume from 0 to 100").
					AccessibilityValue(fmt.Sprintf("%.0f%%", vol)).
					AccessibilityIdentifier("volume-slider"),
				swiftui.Label("Settings", "gear").
					AccessibilityLabel("Application settings").
					AccessibilityHint("Opens the settings panel").
					AccessibilityIdentifier("settings-label"),
			).Spacing(10).Padding(8),
		).FillWidth(),
	).Spacing(16).Padding(24)
}
