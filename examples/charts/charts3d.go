//go:build darwin && arm64

package main

import (
	"math"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

const (
	charts3DTitle   = "3D Charts"
	charts3DSummary = "Native Charts 3D surface and mixed-mark plots on macOS 26+ with interactive camera pose presets and projection controls."
	chart3DHeight   = 320
)

type chart3DPosePreset struct {
	label   string
	caption string
	pose    charts3d.Pose
}

var chart3DPosePresets = []chart3DPosePreset{
	{label: "Isometric", caption: "Isometric 3/4 view (38°, -24°)", pose: charts3d.NewPose(38, -24)},
	{label: "Top-Down", caption: "Top-down plan view (PoseTop)", pose: charts3d.PoseTop},
	{label: "Side", caption: "Front elevation view (PoseFront)", pose: charts3d.PoseFront},
	{label: "Orbit", caption: "Elevated orbit view (135°, -30°)", pose: charts3d.NewPose(135, -30)},
}

func charts3DScreen() ui.View {
	badges := []string{"Chart3D", "SurfacePlot", "MixedChart", "WithPose", "CameraProjection", "macOS 26+"}
	if !ui.Available(ui.FeatureChart3D) {
		return showcaseScreen(charts3DTitle, charts3DSummary, badges,
			highlightsSection("Availability", "Charts 3D requires macOS 26.0 or later.", charts3DUnavailableCard()))
	}
	poseIdx := ui.NewState(0)
	projIdx := ui.NewState(0)

	poseTabs := make([]ui.Viewable, len(chart3DPosePresets))
	for i, preset := range chart3DPosePresets {
		poseTabs[i] = ui.Text(preset.label).Tag(i)
	}

	controls := ui.VStack(
		ui.HStack(
			ui.Text("Camera").Font(ui.FontCaption).FontWeight(ui.WeightSemibold).ForegroundStyleNamed("secondary"),
			ui.Picker("", poseIdx.Binding(), poseTabs...).PickerStyle(ui.PickerStyleSegmented).MaxFrame(320, 0),
			ui.Spacer(),
			ui.Text("Projection").Font(ui.FontCaption).FontWeight(ui.WeightSemibold).ForegroundStyleNamed("secondary"),
			ui.Picker("", projIdx.Binding(),
				ui.Text("Perspective").Tag(0),
				ui.Text("Orthographic").Tag(1),
			).PickerStyle(ui.PickerStyleSegmented).MaxFrame(210, 0),
		).Spacing(10),
		ui.DynamicView(poseIdx, func(p int) ui.View {
			return ui.DynamicView(projIdx, func(pr int) ui.View {
				preset := chart3DPosePresetForIndex(p)
				projLabel := "Perspective"
				if pr == 1 {
					projLabel = "Orthographic"
				}
				return ui.HStack(
					ui.Text(preset.caption+" · "+projLabel).Font(ui.FontCaption2).ForegroundStyleNamed("secondary"),
					ui.Spacer(),
				).View
			})
		}),
	).Spacing(8).Padding(10).
		BackgroundStyle(ui.BackgroundThinMaterial).
		ClipRoundedRect(10).
		Overlay(ui.RoundedRectangle(10).Stroke(ui.ColorRGBA(0.50, 0.54, 0.62, 0.22), 1))

	surfaceView := ui.DynamicView(poseIdx, func(p int) ui.View {
		return ui.DynamicView(projIdx, func(pr int) ui.View {
			return lossSurface3DChart(chart3DPoseForIndex(p), chart3DProjectionForIndex(pr))
		})
	})
	surfaceCard := showcaseCard{
		title:    "Loss Landscape Surface",
		summary:  "Evaluates a smooth Go callback concurrently from Swift Charts to render a continuous 3D surface.",
		features: "charts3d.SurfaceChart, WithPose, WithCameraProjection, XScale/YScale/ZScale.",
		chart:    surfaceView,
		width:    chartWidth,
		height:   chart3DHeight,
	}
	return showcaseScreen(charts3DTitle, charts3DSummary, badges,
		highlightsSection("Surface Plot", "Switch camera pose presets and projection to inspect the loss bowl in live Metal.",
			surfaceCard.contents(true, controls)),
		highlightsSection("Mixed 3D Marks", "Combines point, rectangle, rule, and surface marks in a single 3D coordinate space.",
			mixed3DCard().contents(false)),
		showcaseCoverageBand(screenCoverageTitle,
			"Availability gating: ui.Available(ui.FeatureChart3D) guards macOS 26+ 3D views.",
			"Camera controls: Isometric, Top-Down, Side, and Orbit poses plus Perspective/Orthographic projection.",
			"Marks: SurfaceChart plus MixedChart with PointMark, RectangleMark, RuleMark, and Surface.",
			"Rendering note: Chart3D renders live via Metal in a window; offscreen ImageRenderer emits a placeholder glyph."))
}

func chart3DPosePresetForIndex(index int) chart3DPosePreset {
	if index >= 0 && index < len(chart3DPosePresets) {
		return chart3DPosePresets[index]
	}
	return chart3DPosePresets[0]
}

func chart3DPoseForIndex(index int) charts3d.Pose {
	return chart3DPosePresetForIndex(index).pose
}

func chart3DProjectionForIndex(index int) charts3d.CameraProjection {
	if index == 1 {
		return charts3d.CameraProjectionOrthographic
	}
	return charts3d.CameraProjectionPerspective
}

func lossSurface3DCard() showcaseCard {
	if !ui.Available(ui.FeatureChart3D) {
		return showcaseCard{
			title:    "Loss Landscape Surface",
			summary:  "Charts 3D requires macOS 26.0 or later.",
			features: "ui.Available(ui.FeatureChart3D)",
			chart:    charts3DUnavailableCard(),
			width:    chartWidth,
			height:   chart3DHeight,
		}
	}
	return showcaseCard{
		title:    "Loss Landscape Surface",
		summary:  "Evaluates a smooth Go callback concurrently from Swift Charts to render a continuous 3D surface.",
		features: "charts3d.SurfaceChart, WithPose, WithCameraProjection, XScale/YScale/ZScale.",
		chart:    lossSurface3DChart(chart3DPoseForIndex(0), charts3d.CameraProjectionPerspective),
		width:    chartWidth,
		height:   chart3DHeight,
	}
}

func lossSurface3DChart(pose charts3d.Pose, projection charts3d.CameraProjection) ui.View {
	domain := &charts3d.NumericDomain{Lower: -2, Upper: 2}
	return charts3d.SurfaceChart("LR", "Loss", "Decay", func(x, z float64) float64 {
		return 0.35*(x*x+z*z) + 0.25*math.Sin(x*2.2)*math.Cos(z*2.2)
	}).View().
		Apply(charts3d.XScale(domain, charts3d.ScaleLinear)).
		Apply(charts3d.ZScale(domain, charts3d.ScaleLinear)).
		Apply(charts3d.WithPose(pose)).
		Apply(charts3d.WithCameraProjection(projection))
}

func mixed3DCard() showcaseCard {
	if !ui.Available(ui.FeatureChart3D) {
		return showcaseCard{
			title:    "Hyperparameter Sweep (Mixed 3D)",
			summary:  "Charts 3D requires macOS 26.0 or later.",
			features: "ui.Available(ui.FeatureChart3D)",
			chart:    charts3DUnavailableCard(),
			width:    chartWidth,
			height:   chart3DHeight,
		}
	}
	return showcaseCard{
		title:    "Hyperparameter Sweep (Mixed 3D)",
		summary:  "Overlays candidate checkpoints, a target band, and a reference rule onto a 3D response surface.",
		features: "charts3d.MixedChart, PointMark, RectangleMark, RuleMark, Surface, WithPose, WithCameraProjection.",
		chart:    mixed3DChart(),
		width:    chartWidth,
		height:   chart3DHeight,
	}
}

func mixed3DChart() ui.View {
	val := func(label string, v float64) charts3d.Value {
		return charts3d.Value{Label: label, Value: v}
	}
	marks := []charts3d.Mark{
		charts3d.PointMark(val("X", 0.25), val("Y", 0.55), val("Z", 0.85)),
		charts3d.PointMark(val("X", 0.65), val("Y", 0.80), val("Z", 0.45)),
		charts3d.RectangleMark(charts3d.Range("X", 0.15, 0.45), charts3d.Range("Y", 0.35, 0.85), val("Z", 0.20)),
		charts3d.RuleMark(charts3d.Range("X", 0.10, 0.90), val("Y", 0.30), val("Z", 0.70)),
	}
	surface := &charts3d.Surface{
		XLabel: "X",
		YLabel: "Y",
		ZLabel: "Z",
		Function: func(x, z float64) float64 {
			return 0.2 + 0.6*x*z
		},
	}
	return charts3d.MixedChart(marks, surface).View().
		Apply(charts3d.WithPose(charts3d.NewPose(32, -20))).
		Apply(charts3d.WithCameraProjection(charts3d.CameraProjectionPerspective))
}

func charts3DUnavailableCard() ui.View {
	return ui.GroupBox("Charts 3D Unavailable", ui.VStack(
		ui.Text("Charts 3D requires macOS 26.0 or later.").Font(ui.FontHeadline),
		ui.Text("ui.Available(ui.FeatureChart3D) returned false on this host.").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
	).Spacing(6).Padding(14)).FillWidth()
}
