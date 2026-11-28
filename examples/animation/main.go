//go:build darwin && arm64

// Command animation demonstrates SwiftUI animations and transitions from Go.
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

const animWindowID = "animations"

func main() {
	moveScene := swiftui.NewState(0)
	opacityScene := swiftui.NewState(0)
	scaleScene := swiftui.NewState(0)
	pushScene := swiftui.NewState(0)
	curveScene := swiftui.NewState(0)
	transformScene := swiftui.NewState(0)
	stackScene := swiftui.NewState(0)
	bannerScene := swiftui.NewState(0)
	sceneCycle := swiftui.NewState(0)
	progress := swiftui.NewState(0.0)

	animate := func(curve swiftui.Animation, update func()) {
		if err := swiftui.WithWindowAnimation(animWindowID, curve, update); err != nil {
			update()
		}
	}

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			ID:     animWindowID,
			Title:  "Animations",
			Width:  600,
			Height: 860,
			Root: swiftui.ScrollView(
				swiftui.VStack(
					swiftui.Text("Animation Showcase").
						Font(swiftui.FontLargeTitle).
						FontWeight(swiftui.WeightBold),

					swiftui.GroupBox("Transitions",
						swiftui.VStack(
							transitionDemo("Move", swiftui.TransitionMove, moveScene, animate),
							transitionDemo("Opacity", swiftui.TransitionOpacity, opacityScene, animate),
							transitionDemo("Scale", swiftui.TransitionScale, scaleScene, animate),
							transitionDemo("Push", swiftui.TransitionPush, pushScene, animate),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Animated Progress",
						swiftui.VStack(
							swiftui.DynamicView(progress, func(v float64) swiftui.View {
								return swiftui.ProgressViewValue(v, 1.0).
									Tint(swiftui.ColorRGBA(0.35, 0.65, 1.0, 1.0))
							}),
							swiftui.HStack(
								swiftui.Button("0%", func() { animate(swiftui.AnimationEaseInOut, func() { progress.Set(0.0) }) }).ButtonStyle(swiftui.ButtonStyleBordered),
								swiftui.Button("25%", func() { animate(swiftui.AnimationEaseInOut, func() { progress.Set(0.25) }) }).ButtonStyle(swiftui.ButtonStyleBordered),
								swiftui.Button("50%", func() { animate(swiftui.AnimationEaseInOut, func() { progress.Set(0.5) }) }).ButtonStyle(swiftui.ButtonStyleBordered),
								swiftui.Button("75%", func() { animate(swiftui.AnimationEaseInOut, func() { progress.Set(0.75) }) }).ButtonStyle(swiftui.ButtonStyleBordered),
								swiftui.Button("100%", func() { animate(swiftui.AnimationEaseInOut, func() { progress.Set(1.0) }) }).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
							).Spacing(8),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Animation Curves",
						swiftui.VStack(
							swiftui.Text("Each button drives the same scene change with a different animation curve.").
								Font(swiftui.FontCaption).
								ForegroundStyleNamed("secondary"),
							swiftui.AnimatedDynamicViewByValue(curveScene, swiftui.TransitionScale, curveView),
							swiftui.HStack(
								curveButton("Ease In-Out", curveScene, swiftui.AnimationEaseInOut, animate),
								curveButton("Ease In", curveScene, swiftui.AnimationEaseIn, animate),
								curveButton("Ease Out", curveScene, swiftui.AnimationEaseOut, animate),
								curveButton("Spring", curveScene, swiftui.AnimationSpring, animate),
								curveButton("Bouncy", curveScene, swiftui.AnimationBouncy, animate),
							).Spacing(6),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Transform Presets",
						swiftui.VStack(
							swiftui.Text("Scale, rotation, offset, opacity, and shadow combined into scene presets.").
								Font(swiftui.FontCaption).
								ForegroundStyleNamed("secondary"),
							swiftui.AnimatedDynamicViewByValue(transformScene, swiftui.TransitionScale, transformView),
							swiftui.HStack(
								sceneButton("Docked", transformScene, 0, animate),
								sceneButton("Lifted", transformScene, 1, animate),
								sceneButton("Tilted", transformScene, 2, animate),
								sceneButton("Orbit", transformScene, 3, animate),
								sceneButton("Burst", transformScene, 4, animate),
							).Spacing(6),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Layered Cards",
						swiftui.VStack(
							swiftui.Text("Complex stacks stay readable when motion also carries hierarchy.").
								Font(swiftui.FontCaption).
								ForegroundStyleNamed("secondary"),
							swiftui.AnimatedDynamicViewByValue(stackScene, swiftui.TransitionPush, stackView),
							swiftui.HStack(
								sceneButton("Stack", stackScene, 0, animate),
								sceneButton("Fan", stackScene, 1, animate),
								sceneButton("Spread", stackScene, 2, animate),
								sceneButton("Spotlight", stackScene, 3, animate),
							).Spacing(6),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Live Banners",
						swiftui.VStack(
							swiftui.Text("Push-style transitions work well for transient status and build feedback.").
								Font(swiftui.FontCaption).
								ForegroundStyleNamed("secondary"),
							swiftui.AnimatedDynamicViewByValue(bannerScene, swiftui.TransitionPush, bannerView),
							swiftui.HStack(
								sceneButton("Preview", bannerScene, 0, animate),
								sceneButton("Success", bannerScene, 1, animate),
								sceneButton("Review", bannerScene, 2, animate),
								sceneButton("Offline", bannerScene, 3, animate),
							).Spacing(6),
						).Spacing(12).Padding(8),
					).FillWidth(),

					swiftui.GroupBox("Scene Cycling",
						swiftui.VStack(
							swiftui.AnimatedDynamicViewByValue(sceneCycle, swiftui.TransitionMove, sceneView),
							swiftui.HStack(
								swiftui.Button("Previous", func() {
									animate(swiftui.AnimationEaseInOut, func() { sceneCycle.Update(func(v int) int { return v - 1 }) })
								}).ButtonStyle(swiftui.ButtonStyleBordered),
								swiftui.Spacer(),
								swiftui.DynamicView(sceneCycle, func(v int) swiftui.View {
									return swiftui.Textf("%d", v).Font(swiftui.FontBody).MonospacedDigit()
								}),
								swiftui.Spacer(),
								swiftui.Button("Next", func() {
									animate(swiftui.AnimationEaseInOut, func() { sceneCycle.Update(func(v int) int { return v + 1 }) })
								}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
							),
						).Spacing(12).Padding(8),
					).FillWidth(),
				).Spacing(20).Padding(24),
			).View,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func transitionDemo(label string, transition swiftui.Transition, state *swiftui.State[int], animate func(swiftui.Animation, func())) swiftui.View {
	preview := swiftui.ZStack(
		swiftui.RoundedRectangle(8).
			ForegroundStyle(swiftui.ColorRGBA(1.0, 1.0, 1.0, 0.08)).
			FrameSize(180, 36),
		swiftui.AnimatedDynamicViewByValue(state, transition, func(v int) swiftui.View {
			colors := [][3]float64{
				{0.35, 0.65, 1.0},
				{0.9, 0.5, 0.2},
				{0.3, 0.8, 0.4},
				{0.8, 0.3, 0.7},
			}
			c := colors[abs(v)%len(colors)]
			return swiftui.RoundedRectangle(8).
				ForegroundStyle(swiftui.ColorRGBA(c[0], c[1], c[2], 0.85)).
				FrameSize(180, 36)
		}),
	).FrameSize(180, 36)

	return swiftui.HStack(
		swiftui.Text(label).
			Font(swiftui.FontBody).
			FontWeight(swiftui.WeightMedium).
			Frame(swiftui.FrameOptions{Width: 70, Alignment: swiftui.AlignLeading}),
		preview,
		swiftui.Button("Cycle", func() {
			animate(swiftui.AnimationEaseInOut, func() { state.Update(func(v int) int { return v + 1 }) })
		}).ButtonStyle(swiftui.ButtonStyleBordered),
	).View
}

func sceneButton(label string, state *swiftui.State[int], idx int, animate func(swiftui.Animation, func())) swiftui.View {
	return swiftui.Button(label, func() {
		animate(swiftui.AnimationEaseInOut, func() { state.Set(idx) })
	}).ButtonStyle(swiftui.ButtonStyleBordered)
}

func curveButton(label string, state *swiftui.State[int], curve swiftui.Animation, animate func(swiftui.Animation, func())) swiftui.View {
	return swiftui.Button(label, func() {
		animate(curve, func() { state.Update(func(v int) int { return v + 1 }) })
	}).ButtonStyle(swiftui.ButtonStyleBordered)
}

func curveView(v int) swiftui.View {
	presets := []struct {
		title   string
		icon    string
		r, g, b float64
	}{
		{"Glide", "wind", 0.35, 0.65, 1.0},
		{"Snap", "bolt.fill", 0.95, 0.62, 0.22},
		{"Bloom", "sparkles", 0.90, 0.42, 0.78},
		{"Launch", "paperplane.fill", 0.32, 0.78, 0.45},
		{"Land", "checkmark.circle.fill", 0.42, 0.72, 1.0},
	}
	p := presets[abs(v)%len(presets)]
	return swiftui.HStack(
		swiftui.ZStack(
			swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 0.18)).FrameSize(52, 52),
			swiftui.ImageSystem(p.icon).ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 1.0)).ImageScale(swiftui.ImageScaleLarge),
		).FrameSize(52, 52),
		swiftui.VStack(
			swiftui.Text(p.title).Font(swiftui.FontTitle3).FontWeight(swiftui.WeightBold),
			swiftui.Textf("Scene %d", abs(v)%len(presets)+1).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
		).Spacing(4),
		swiftui.Spacer(),
	).Spacing(14).
		Padding(16).
		BackgroundColor(swiftui.ColorRGBA(0.12, 0.15, 0.20, 0.96)).
		CornerRadius(18).
		Overlay(swiftui.RoundedRectangle(18).Stroke(swiftui.ColorRGBA(p.r, p.g, p.b, 0.30), 1.2)).
		FillWidth()
}

func transformView(v int) swiftui.View {
	presets := []struct {
		title    string
		subtitle string
		icon     string
		r, g, b  float64
		scale    float64
		rotation float64
		x, y     float64
		opacity  float64
		shadow   float64
	}{
		{"Docked", "Balanced and ready for input", "bolt.fill", 0.35, 0.65, 1.0, 1.00, 0, 0, 0, 1.00, 8},
		{"Lifted", "Extra depth for emphasis", "paperplane.fill", 0.48, 0.74, 1.0, 1.05, -0.07, 0, -10, 1.00, 18},
		{"Tilted", "Directional motion and urgency", "triangle.fill", 0.98, 0.62, 0.22, 1.08, 0.21, 14, -6, 1.00, 20},
		{"Orbit", "Offset and rotation suggest travel", "sparkles", 0.90, 0.42, 0.78, 0.96, -0.31, 24, -16, 0.94, 18},
		{"Burst", "Scaled up with softer opacity", "wand.and.stars", 1.00, 0.74, 0.28, 1.14, 0.10, 0, -12, 0.90, 24},
	}
	p := presets[abs(v)%len(presets)]
	return swiftui.ZStack(
		swiftui.RoundedRectangle(24).
			ForegroundStyle(swiftui.ColorRGBA(0.12, 0.15, 0.20, 0.96)).
			FrameSize(360, 190).
			Overlay(swiftui.RoundedRectangle(24).Stroke(swiftui.ColorRGBA(p.r, p.g, p.b, 0.35), 1.5)),
		swiftui.VStack(
			swiftui.ZStack(
				swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 0.18)).FrameSize(108, 108),
				swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 0.32)).FrameSize(78, 78),
				swiftui.ImageSystem(p.icon).ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 1.0)).ImageScale(swiftui.ImageScaleLarge).ScaleEffect(2.1),
			).FrameSize(120, 120),
			swiftui.Text(p.title).Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold),
			swiftui.Text(p.subtitle).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
		).Spacing(10),
	).FrameSize(360, 190).
		ScaleEffect(p.scale).
		RotationEffect(p.rotation).
		Offset(p.x, p.y).
		Opacity(p.opacity).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.24), p.shadow, 0, 10).
		FillWidth()
}

func stackView(v int) swiftui.View {
	type pose struct {
		title    string
		subtitle string
		r, g, b  float64
		x, y     float64
		rotation float64
		scale    float64
		z        float64
	}
	layouts := [][]pose{
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, 0, 0, 0, 1.00, 3},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, 0, 0, 0.94, 2},
			{"Ship", "Output", 0.32, 0.78, 0.45, 0, 0, 0, 0.88, 1},
		},
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, -62, 8, -0.21, 0.96, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, -8, 0, 1.00, 3},
			{"Ship", "Output", 0.32, 0.78, 0.45, 62, 8, 0.21, 0.96, 2},
		},
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, -78, -4, -0.14, 0.92, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, 0, 0, 1.00, 3},
			{"Ship", "Output", 0.32, 0.78, 0.45, 78, 10, 0.14, 0.92, 2},
		},
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, -36, 20, -0.10, 0.88, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, -12, 0, 1.05, 4},
			{"Ship", "Output", 0.32, 0.78, 0.45, 42, 24, 0.12, 0.86, 2},
		},
	}
	layout := layouts[abs(v)%len(layouts)]
	layers := make([]swiftui.Viewable, 0, len(layout))
	for _, p := range layout {
		card := swiftui.ZStack(
			swiftui.RoundedRectangle(20).ForegroundStyle(swiftui.ColorRGBA(p.r, p.g, p.b, 0.95)).FrameSize(240, 132),
			swiftui.VStack(
				swiftui.Text(p.title).Font(swiftui.FontTitle3).FontWeight(swiftui.WeightBold).ForegroundStyle(swiftui.ColorRGBA(1, 1, 1, 1)),
				swiftui.Text(p.subtitle).Font(swiftui.FontCaption).ForegroundStyle(swiftui.ColorRGBA(1, 1, 1, 0.82)),
			).Spacing(6),
		).FrameSize(240, 132).
			ScaleEffect(p.scale).
			RotationEffect(p.rotation).
			Offset(p.x, p.y).
			Shadow(swiftui.ColorRGBA(0, 0, 0, 0.18), 18, 0, 10).
			ZIndex(p.z)
		layers = append(layers, card)
	}
	return swiftui.ZStack(layers...).FrameSize(360, 190).FillWidth()
}

func bannerView(v int) swiftui.View {
	banners := []struct {
		title    string
		message  string
		tag      string
		icon     string
		r, g, b  float64
		tagAlpha float64
	}{
		{"Preview Ready", "Choose a status below to animate the banner between states.", "LIVE", "sparkles", 0.35, 0.65, 1.0, 0.22},
		{"Build Succeeded", "Pure-Go SwiftUI build finished with zero bridge dylibs.", "DONE", "checkmark.circle.fill", 0.32, 0.78, 0.45, 0.28},
		{"Needs Review", "The example gallery still needs screenshots before shipping.", "TODO", "exclamationmark.triangle.fill", 0.98, 0.68, 0.24, 0.28},
		{"Offline Mode", "Queued network work will resume automatically when the link returns.", "PAUSED", "wifi.slash", 0.90, 0.38, 0.32, 0.26},
	}
	b := banners[abs(v)%len(banners)]
	return swiftui.HStack(
		swiftui.ZStack(
			swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(b.r, b.g, b.b, 0.18)).FrameSize(42, 42),
			swiftui.ImageSystem(b.icon).ForegroundStyle(swiftui.ColorRGBA(b.r, b.g, b.b, 1.0)).ImageScale(swiftui.ImageScaleLarge),
		).FrameSize(42, 42),
		swiftui.VStack(
			swiftui.Text(b.title).Font(swiftui.FontHeadline).FontWeight(swiftui.WeightBold),
			swiftui.Text(b.message).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
		).Spacing(4),
		swiftui.Spacer(),
		swiftui.Text(b.tag).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightSemibold).
			Padding(8).
			BackgroundColor(swiftui.ColorRGBA(b.r, b.g, b.b, b.tagAlpha)).
			CornerRadius(10),
	).Spacing(12).
		Padding(14).
		BackgroundColor(swiftui.ColorRGBA(0.12, 0.15, 0.20, 0.96)).
		CornerRadius(18).
		Overlay(swiftui.RoundedRectangle(18).Stroke(swiftui.ColorRGBA(b.r, b.g, b.b, 0.30), 1.2)).
		Shadow(swiftui.ColorRGBA(0, 0, 0, 0.14), 12, 0, 6).
		FillWidth()
}

func sceneView(v int) swiftui.View {
	scenes := []struct {
		title   string
		icon    string
		r, g, b float64
	}{
		{"Welcome", "hand.wave.fill", 0.35, 0.65, 1.0},
		{"Settings", "gearshape.fill", 0.9, 0.5, 0.2},
		{"Profile", "person.fill", 0.3, 0.8, 0.4},
		{"Complete", "checkmark.circle.fill", 0.8, 0.3, 0.7},
	}
	idx := abs(v) % len(scenes)
	s := scenes[idx]
	return swiftui.VStack(
		swiftui.ImageSystem(s.icon).ForegroundStyle(swiftui.ColorRGBA(s.r, s.g, s.b, 1.0)).ImageScale(swiftui.ImageScaleLarge),
		swiftui.Text(s.title).Font(swiftui.FontTitle).FontWeight(swiftui.WeightBold).ForegroundStyle(swiftui.ColorRGBA(s.r, s.g, s.b, 1.0)),
		swiftui.Text(fmt.Sprintf("Scene %d", idx+1)).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
	).Padding(20).
		FrameSize(220, 120).
		FillWidth()
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
