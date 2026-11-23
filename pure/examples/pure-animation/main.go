//go:build darwin && arm64

// Command pure-animation shows SwiftUI transitions and animated state.
package main

import (
	"fmt"
	"log"
	"math"

	"github.com/tmc/swiftui/pure"
)

const windowID = "animations"

type showcase struct {
	move, opacity, scale, push                                                *pure.State[int]
	curve, transform, stack, banner, cycle                                    *pure.State[int]
	progress                                                                  *pure.State[float64]
	movePreview, opacityPreview, scalePreview, pushPreview                    pure.View
	curvePreview, transformPreview, stackPreview, bannerPreview, cyclePreview pure.View
	animate                                                                   func(pure.Animation, func()) error
}

func newShowcase(animate func(pure.Animation, func()) error) *showcase {
	s := &showcase{
		move: pure.NewState(0), opacity: pure.NewState(0), scale: pure.NewState(0), push: pure.NewState(0),
		curve: pure.NewState(0), transform: pure.NewState(0), stack: pure.NewState(0),
		banner: pure.NewState(0), cycle: pure.NewState(0), progress: pure.NewState(0.0), animate: animate,
	}
	s.curvePreview = pure.AnimatedDynamicView(s.curve, pure.TransitionScale, curveView)
	s.transformPreview = pure.AnimatedDynamicView(s.transform, pure.TransitionScale, transformView)
	s.stackPreview = pure.AnimatedDynamicView(s.stack, pure.TransitionPush, stackView)
	s.bannerPreview = pure.AnimatedDynamicView(s.banner, pure.TransitionPush, bannerView)
	s.cyclePreview = pure.AnimatedDynamicView(s.cycle, pure.TransitionMove, sceneView)
	s.movePreview = s.transitionDemo("Move", pure.TransitionMove, s.move)
	s.opacityPreview = s.transitionDemo("Opacity", pure.TransitionOpacity, s.opacity)
	s.scalePreview = s.transitionDemo("Scale", pure.TransitionScale, s.scale)
	s.pushPreview = s.transitionDemo("Push", pure.TransitionPush, s.push)
	return s
}

func main() {
	scenes := newShowcase(func(animation pure.Animation, update func()) error {
		return pure.WithWindowAnimation(windowID, animation, update)
	})
	pure.Main(func() {
		err := pure.Run(pure.App{Windows: []pure.WindowConfig{{
			ID: windowID, Title: "Animations", Width: 600, Height: 860, Render: scenes.render,
		}}})
		if err != nil {
			log.Fatal(err)
		}
	})
}

func (s *showcase) change(animation pure.Animation, update func()) {
	if err := s.animate(animation, update); err != nil {
		log.Print(err)
	}
}

func (s *showcase) render() pure.Viewable {
	return pure.ScrollView(
		vStack(20,
			// Header
			pure.Text("Animation Showcase").
				Font(pure.FontLargeTitle).
				FontWeight(pure.WeightBold),

			// Transition demos
			pure.GroupBox("Transitions",
				vStack(12,
					s.movePreview,
					s.opacityPreview,
					s.scalePreview,
					s.pushPreview,
				).Padding(8),
			).MaxFrame(-1, 0),

			// Progress bar with animated state
			pure.GroupBox("Animated Progress",
				vStack(12,
					pure.ProgressViewValue(s.progress.Get(), 1.0).
						Tint(pure.ColorRGBA(0.35, 0.65, 1.0, 1.0)),
					hStack(8,
						pure.Button("0%", func() {
							s.change(pure.EaseInOut(), func() { s.progress.Set(0.0) })
						}).ButtonStyle(pure.ButtonStyleBordered),
						pure.Button("25%", func() {
							s.change(pure.EaseInOut(), func() { s.progress.Set(0.25) })
						}).ButtonStyle(pure.ButtonStyleBordered),
						pure.Button("50%", func() {
							s.change(pure.EaseInOut(), func() { s.progress.Set(0.5) })
						}).ButtonStyle(pure.ButtonStyleBordered),
						pure.Button("75%", func() {
							s.change(pure.EaseInOut(), func() { s.progress.Set(0.75) })
						}).ButtonStyle(pure.ButtonStyleBordered),
						pure.Button("100%", func() {
							s.change(pure.EaseInOut(), func() { s.progress.Set(1.0) })
						}).ButtonStyle(pure.ButtonStyleBorderedProminent),
					),
				).Padding(8),
			).MaxFrame(-1, 0),

			// Curve-controlled state changes
			pure.GroupBox("Animation Curves",
				vStack(12,
					pure.Text("Each button drives the same scene change with a different animation curve.").
						Font(pure.FontCaption).
						SecondaryForeground(),
					s.curvePreview,
					hStack(6,
						s.curveButton("Ease In-Out", s.curve, pure.EaseInOut()),
						s.curveButton("Ease In", s.curve, pure.EaseIn()),
						s.curveButton("Ease Out", s.curve, pure.EaseOut()),
						s.curveButton("Spring", s.curve, pure.SpringAnimation()),
						s.curveButton("Bouncy", s.curve, pure.BouncyAnimation()),
					),
				).Padding(8),
			).MaxFrame(-1, 0),

			// Transform-driven scenes
			pure.GroupBox("Transform Presets",
				vStack(12,
					pure.Text("Scale, rotation, offset, opacity, and shadow combined into scene presets.").
						Font(pure.FontCaption).
						SecondaryForeground(),
					s.transformPreview,
					hStack(6,
						s.sceneButton("Docked", s.transform, 0),
						s.sceneButton("Lifted", s.transform, 1),
						s.sceneButton("Tilted", s.transform, 2),
						s.sceneButton("Orbit", s.transform, 3),
						s.sceneButton("Burst", s.transform, 4),
					),
				).Padding(8),
			).MaxFrame(-1, 0),

			// Layered cards
			pure.GroupBox("Layered Cards",
				vStack(12,
					pure.Text("Complex stacks stay readable when motion also carries hierarchy.").
						Font(pure.FontCaption).
						SecondaryForeground(),
					s.stackPreview,
					hStack(6,
						s.sceneButton("Stack", s.stack, 0),
						s.sceneButton("Fan", s.stack, 1),
						s.sceneButton("Spread", s.stack, 2),
						s.sceneButton("Spotlight", s.stack, 3),
					),
				).Padding(8),
			).MaxFrame(-1, 0),

			// Banners
			pure.GroupBox("Live Banners",
				vStack(12,
					pure.Text("Push-style transitions work well for transient status and build feedback.").
						Font(pure.FontCaption).
						SecondaryForeground(),
					s.bannerPreview,
					hStack(6,
						s.sceneButton("Preview", s.banner, 0),
						s.sceneButton("Success", s.banner, 1),
						s.sceneButton("Review", s.banner, 2),
						s.sceneButton("Offline", s.banner, 3),
					),
				).Padding(8),
			).MaxFrame(-1, 0),

			// Scene cycling demo
			pure.GroupBox("Scene Cycling",
				vStack(12,
					s.cyclePreview,
					pure.HStack(
						pure.Button("Previous", func() {
							s.change(pure.EaseInOut(), func() { s.cycle.Set(s.cycle.Get() - 1) })
						}).ButtonStyle(pure.ButtonStyleBordered),
						pure.Spacer(),
						pure.Textf("%d", s.cycle.Get()).
							Font(pure.FontBody).
							MonospacedDigit(),
						pure.Spacer(),
						pure.Button("Next", func() {
							s.change(pure.EaseInOut(), func() { s.cycle.Set(s.cycle.Get() + 1) })
						}).ButtonStyle(pure.ButtonStyleBorderedProminent),
					),
				).Padding(8),
			).MaxFrame(-1, 0),
		).Padding(24),
	)
}

func (s *showcase) transitionDemo(label string, transition pure.Transition, state *pure.State[int]) pure.View {
	preview := pure.ZStack(
		pure.RoundedRectangle(8).ForegroundStyle(pure.ColorRGBA(1.0, 1.0, 1.0, 0.08)).
			FrameSize(180, 36),
		pure.AnimatedDynamicView(state, transition, func(v int) pure.View {
			val := v % 4
			colors := [][3]float64{
				{0.35, 0.65, 1.0},
				{0.9, 0.5, 0.2},
				{0.3, 0.8, 0.4},
				{0.8, 0.3, 0.7},
			}
			c := colors[abs(val)%len(colors)]
			return pure.RoundedRectangle(8).ForegroundStyle(pure.ColorRGBA(c[0], c[1], c[2], 0.85)).
				FrameSize(180, 36)
		}),
	).FrameSize(180, 36)

	return pure.HStack(
		pure.Text(label).
			Font(pure.FontBody).
			FontWeight(pure.WeightMedium).
			FrameSize(70, 0),
		preview,
		pure.Button("Cycle", func() {
			s.change(pure.EaseInOut(), func() { state.Set(state.Get() + 1) })
		}).ButtonStyle(pure.ButtonStyleBordered),
	).View
}

func (s *showcase) sceneButton(label string, state *pure.State[int], idx int) pure.View {
	return pure.Button(label, func() {
		s.change(pure.EaseInOut(), func() { state.Set(idx) })
	}).ButtonStyle(pure.ButtonStyleBordered)
}

func (s *showcase) curveButton(label string, state *pure.State[int], kind pure.Animation) pure.View {
	return pure.Button(label, func() {
		s.change(kind, func() { state.Set(state.Get() + 1) })
	}).ButtonStyle(pure.ButtonStyleBordered)
}

func curveView(v int) pure.View {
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

	return hStack(14,
		pure.ZStack(
			pure.Circle().ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 0.18)).
				FrameSize(52, 52),
			pure.ImageSystem(p.icon).
				ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 1.0)).
				ImageScale(pure.ImageScaleLarge),
		).FrameSize(52, 52),
		vStack(4,
			pure.Text(p.title).
				Font(pure.FontTitle3).
				FontWeight(pure.WeightBold),
			pure.Text(fmt.Sprintf("Scene %d", abs(v)%len(presets)+1)).
				Font(pure.FontCaption).
				SecondaryForeground(),
		),
		pure.Spacer(),
	).
		Padding(16).
		Background(pure.RoundedRectangle(18).ForegroundStyle(pure.ColorRGBA(0.12, 0.15, 0.20, 0.96))).
		Overlay(
			pure.RoundedRectangleStroke(18, pure.ColorRGBA(p.r, p.g, p.b, 0.30), 1.2),
		).
		MaxFrame(-1, 0)
}

func transformView(v int) pure.View {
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
		{"Lifted", "Extra depth for emphasis", "paperplane.fill", 0.48, 0.74, 1.0, 1.05, -4, 0, -10, 1.00, 18},
		{"Tilted", "Directional motion and urgency", "triangle.fill", 0.98, 0.62, 0.22, 1.08, 12, 14, -6, 1.00, 20},
		{"Orbit", "Offset and rotation suggest travel", "sparkles", 0.90, 0.42, 0.78, 0.96, -18, 24, -16, 0.94, 18},
		{"Burst", "Scaled up with softer opacity", "wand.and.stars", 1.00, 0.74, 0.28, 1.14, 6, 0, -12, 0.90, 24},
	}
	p := presets[abs(v)%len(presets)]

	return pure.ZStack(
		pure.RoundedRectangle(24).ForegroundStyle(pure.ColorRGBA(0.12, 0.15, 0.20, 0.96)).
			FrameSize(360, 190).
			Overlay(
				pure.RoundedRectangleStroke(24, pure.ColorRGBA(p.r, p.g, p.b, 0.35), 1.5),
			),
		vStack(10,
			pure.ZStack(
				pure.Circle().ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 0.18)).
					FrameSize(108, 108),
				pure.Circle().ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 0.32)).
					FrameSize(78, 78),
				pure.ImageSystem(p.icon).
					ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 1.0)).
					ImageScale(pure.ImageScaleLarge).
					ScaleEffect(2.1),
			).FrameSize(120, 120),
			pure.Text(p.title).
				Font(pure.FontTitle2).
				FontWeight(pure.WeightBold),
			pure.Text(p.subtitle).
				Font(pure.FontCaption).
				SecondaryForeground(),
		),
	).
		FrameSize(360, 190).
		ScaleEffect(p.scale).
		RotationEffect(p.rotation*math.Pi/180).
		Offset(p.x, p.y).
		Opacity(p.opacity).
		Shadow(pure.ColorRGBA(0, 0, 0, 0.24), p.shadow, 0, 10).
		MaxFrame(-1, 0)
}

func stackView(v int) pure.View {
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
			{"Discover", "Input", 0.35, 0.65, 1.0, -62, 8, -12, 0.96, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, -8, 0, 1.00, 3},
			{"Ship", "Output", 0.32, 0.78, 0.45, 62, 8, 12, 0.96, 2},
		},
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, -78, -4, -8, 0.92, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, 0, 0, 1.00, 3},
			{"Ship", "Output", 0.32, 0.78, 0.45, 78, 10, 8, 0.92, 2},
		},
		{
			{"Discover", "Input", 0.35, 0.65, 1.0, -36, 20, -6, 0.88, 1},
			{"Compose", "Transform", 0.90, 0.55, 0.22, 0, -12, 0, 1.05, 4},
			{"Ship", "Output", 0.32, 0.78, 0.45, 42, 24, 7, 0.86, 2},
		},
	}

	layout := layouts[abs(v)%len(layouts)]
	layers := make([]pure.Viewable, 0, len(layout))
	for _, p := range layout {
		card := pure.ZStack(
			pure.RoundedRectangle(20).ForegroundStyle(pure.ColorRGBA(p.r, p.g, p.b, 0.95)).
				FrameSize(240, 132),
			vStack(6,
				pure.Text(p.title).
					Font(pure.FontTitle3).
					FontWeight(pure.WeightBold).
					ForegroundStyle(pure.ColorRGBA(1.0, 1.0, 1.0, 1.0)),
				pure.Text(p.subtitle).
					Font(pure.FontCaption).
					ForegroundStyle(pure.ColorRGBA(1.0, 1.0, 1.0, 0.82)),
			),
		).
			FrameSize(240, 132).
			ScaleEffect(p.scale).
			RotationEffect(p.rotation*math.Pi/180).
			Offset(p.x, p.y).
			Shadow(pure.ColorRGBA(0, 0, 0, 0.18), 18, 0, 10).
			ZIndex(p.z)
		layers = append(layers, card)
	}

	return pure.ZStack(layers...).FrameSize(360, 190).MaxFrame(-1, 0)
}

func bannerView(v int) pure.View {
	banners := []struct {
		title    string
		message  string
		tag      string
		icon     string
		r, g, b  float64
		tagAlpha float64
	}{
		{"Preview Ready", "Choose a status below to animate the banner between states.", "LIVE", "sparkles", 0.35, 0.65, 1.0, 0.22},
		{"Build Succeeded", "Universal dylibs finished and the release bundle is ready.", "DONE", "checkmark.circle.fill", 0.32, 0.78, 0.45, 0.28},
		{"Needs Review", "The example gallery still needs screenshots before shipping.", "TODO", "exclamationmark.triangle.fill", 0.98, 0.68, 0.24, 0.28},
		{"Offline Mode", "Queued network work will resume automatically when the link returns.", "PAUSED", "wifi.slash", 0.90, 0.38, 0.32, 0.26},
	}
	b := banners[abs(v)%len(banners)]

	return hStack(12,
		pure.ZStack(
			pure.Circle().ForegroundStyle(pure.ColorRGBA(b.r, b.g, b.b, 0.18)).
				FrameSize(42, 42),
			pure.ImageSystem(b.icon).
				ForegroundStyle(pure.ColorRGBA(b.r, b.g, b.b, 1.0)).
				ImageScale(pure.ImageScaleLarge),
		).FrameSize(42, 42),
		vStack(4,
			pure.Text(b.title).
				Font(pure.FontHeadline).
				FontWeight(pure.WeightBold),
			pure.Text(b.message).
				Font(pure.FontCaption).
				SecondaryForeground(),
		),
		pure.Spacer(),
		pure.Text(b.tag).
			Font(pure.FontCaption).
			FontWeight(pure.WeightSemibold).
			Padding(8).
			Background(pure.RoundedRectangle(10).ForegroundStyle(pure.ColorRGBA(b.r, b.g, b.b, b.tagAlpha))),
	).
		Padding(14).
		Background(pure.RoundedRectangle(18).ForegroundStyle(pure.ColorRGBA(0.12, 0.15, 0.20, 0.96))).
		Overlay(
			pure.RoundedRectangleStroke(18, pure.ColorRGBA(b.r, b.g, b.b, 0.30), 1.2),
		).
		Shadow(pure.ColorRGBA(0, 0, 0, 0.14), 12, 0, 6).
		MaxFrame(-1, 0)
}

func sceneView(v int) pure.View {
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
	return pure.VStack(
		pure.ImageSystem(s.icon).
			ForegroundStyle(pure.ColorRGBA(s.r, s.g, s.b, 1.0)).
			ImageScale(pure.ImageScaleLarge),
		pure.Text(s.title).
			Font(pure.FontTitle).
			FontWeight(pure.WeightBold).
			ForegroundStyle(pure.ColorRGBA(s.r, s.g, s.b, 1.0)),
		pure.Text(fmt.Sprintf("Scene %d", idx+1)).
			Font(pure.FontCaption).
			SecondaryForeground(),
	).Padding(20).
		FrameSize(220, 120).
		MaxFrame(-1, 0)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func vStack(spacing float64, children ...pure.Viewable) pure.View {
	return pure.VStack(children...).Spacing(spacing).View
}

func hStack(spacing float64, children ...pure.Viewable) pure.View {
	return pure.HStack(children...).Spacing(spacing).View
}
