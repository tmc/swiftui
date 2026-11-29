//go:build darwin && arm64

// Command dark-light showcases semantic foreground and background styles.
package main

import (
	"log"

	"github.com/tmc/swiftui"
)

const (
	darkLightWidth  = 520
	darkLightHeight = 620
)

func main() {
	darkMode := swiftui.NewState(false)
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Dark & Light Styles",
			Width:  darkLightWidth,
			Height: darkLightHeight,
			Render: func() swiftui.Viewable {
				return darkLightView(darkMode)
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func darkLightView(darkMode *swiftui.State[bool]) swiftui.View {
	isDark := darkMode.Get()
	scheme := swiftui.ColorSchemeLight
	if isDark {
		scheme = swiftui.ColorSchemeDark
	}
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.Text("Theme Showcase").
				Font(swiftui.FontLargeTitle).
				FontWeight(swiftui.WeightBold),
			swiftui.Toggle("Dark palette", darkMode.Binding()),
			swiftui.Divider(),
			swiftui.If(isDark, darkPalette(), lightPalette()),
		).Spacing(16).Padding(24),
	).BackgroundStyle(swiftui.BackgroundWindow).ColorScheme(scheme)
}

func lightPalette() swiftui.View {
	return swiftui.VStack(
		swiftui.Text("Light Palette").
			Font(swiftui.FontTitle2).
			FontWeight(swiftui.WeightSemibold),
		styleCard("Foreground Styles",
			swiftui.VStack(
				styledRow("primary", "Primary — full contrast"),
				styledRow("secondary", "Secondary — medium emphasis"),
				styledRow("tertiary", "Tertiary — low emphasis"),
				styledRow("quaternary", "Quaternary — minimal"),
			).Spacing(8).View,
		).BackgroundStyle(swiftui.BackgroundRegularMaterial),
		materialCard("Material Backgrounds"),
		colorCard("Semantic Colors — Light"),
	).Spacing(14).View
}

func darkPalette() swiftui.View {
	return swiftui.VStack(
		swiftui.Text("Dark Palette").
			Font(swiftui.FontTitle2).
			FontWeight(swiftui.WeightSemibold),
		styleCard("Foreground Styles",
			swiftui.VStack(
				styledRow("primary", "Primary — full contrast"),
				styledRow("secondary", "Secondary — medium emphasis"),
				styledRow("tertiary", "Tertiary — low emphasis"),
				styledRow("quaternary", "Quaternary — minimal"),
			).Spacing(8).View,
		).BackgroundStyle(swiftui.BackgroundThinMaterial),
		materialCard("Material Backgrounds"),
		colorCard("Semantic Colors — Dark"),
	).Spacing(14).View
}

func applyNamedForeground(v swiftui.View, style string) swiftui.View {
	switch style {
	case "secondary", "tertiary", "quaternary":
		return v.ForegroundStyleNamed(style)
	default:
		return v
	}
}

func styledRow(style, description string) swiftui.Viewable {
	return swiftui.HStack(
		applyNamedForeground(swiftui.ImageSystem("circle.fill").ImageScale(swiftui.ImageScaleSmall), style),
		applyNamedForeground(swiftui.Text(description).Font(swiftui.FontBody), style),
		swiftui.Spacer(),
	)
}

func styleCard(title string, content swiftui.View) swiftui.View {
	return swiftui.GroupBox(title, content).FillWidth()
}

func materialCard(title string) swiftui.View {
	materials := []struct {
		style swiftui.BackgroundStyle
		label string
	}{
		{swiftui.BackgroundRegularMaterial, "Regular Material"},
		{swiftui.BackgroundThinMaterial, "Thin Material"},
		{swiftui.BackgroundUltraThinMaterial, "Ultra Thin Material"},
		{swiftui.BackgroundThickMaterial, "Thick Material"},
		{swiftui.BackgroundWindow, "Window Background"},
	}
	var rows []swiftui.Viewable
	for _, m := range materials {
		rows = append(rows,
			swiftui.Text(m.label).
				Font(swiftui.FontCallout).
				Padding(10).
				FillWidth().
				BackgroundStyle(m.style).
				CornerRadius(8),
		)
	}
	return swiftui.GroupBox(title,
		swiftui.VStack(rows...).Spacing(6).Padding(4),
	).FillWidth().
		BackgroundStyle(swiftui.BackgroundRegularMaterial).
		CornerRadius(12)
}

func colorCard(title string) swiftui.View {
	styles := []struct {
		name  string
		label string
	}{
		{"primary", "Primary"},
		{"secondary", "Secondary"},
		{"tertiary", "Tertiary"},
		{"quaternary", "Quaternary"},
	}
	var rows []swiftui.Viewable
	for _, s := range styles {
		rows = append(rows,
			swiftui.HStack(
				applyNamedForeground(swiftui.RoundedRectangle(4).FrameSize(28, 28), s.name),
				applyNamedForeground(swiftui.Text(s.label).Font(swiftui.FontCallout), s.name),
				swiftui.Spacer(),
			),
		)
	}
	return swiftui.GroupBox(title,
		swiftui.VStack(rows...).Spacing(6).Padding(4),
	).FillWidth().
		BackgroundStyle(swiftui.BackgroundRegularMaterial).
		CornerRadius(12)
}
