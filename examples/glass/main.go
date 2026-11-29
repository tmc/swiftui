//go:build darwin && arm64

// Command glass showcases macOS 26 Liquid Glass and Wave A-D SwiftUI APIs
// (GlassEffect, GlassEffectContainer, GlassEffectID, WhenAvailable,
// NavigationSplitView, LinearGradient, RadialGradient, GeometryReader,
// OnContinuousHover, ToggleState, and MapBinding).
//
// Run it from this directory with:
//
//	CGO_ENABLED=0 go run .
package main

import (
	"fmt"
	"log"

	ui "github.com/tmc/swiftui"
)

const (
	width  = 820
	height = 580
)

type glassTrack struct {
	title    string
	artist   string
	album    string
	duration string
	tint     ui.Color
}

var tracks = []glassTrack{
	{
		title:    "Liquid Glass",
		artist:   "Ambient Waves",
		album:    "Glass Sessions",
		duration: "3:42",
		tint:     ui.ColorRGBA(0.35, 0.65, 1.0, 0.25),
	},
	{
		title:    "Refraction",
		artist:   "Prism Collective",
		album:    "Spectrum Vol. 2",
		duration: "4:18",
		tint:     ui.ColorRGBA(0.75, 0.35, 0.95, 0.25),
	},
	{
		title:    "Specular Drift",
		artist:   "Nocturne Lab",
		album:    "Clear Light",
		duration: "3:15",
		tint:     ui.ColorRGBA(0.25, 0.85, 0.65, 0.25),
	},
}

var outputDevices = []string{"MacBook Pro Speakers", "Studio Display", "AirPods Pro"}

type player struct {
	ns           *ui.Namespace
	trackIdx     *ui.State[int]
	playing      *ui.State[bool]
	shuffle      *ui.State[bool]
	repeat       *ui.State[bool]
	showQueue    *ui.State[bool]
	glassStyle   *ui.State[int] // 0=Regular, 1=Clear, 2=Tinted
	outputIdx    *ui.State[int]
	volume       *ui.State[int]
	progress     *ui.State[float64]
	hoverActive  *ui.State[bool]
	hoverSummary *ui.State[string]
}

func newPlayer() *player {
	return &player{
		ns:           ui.NewNamespace(),
		trackIdx:     ui.NewState(0),
		playing:      ui.NewState(false),
		shuffle:      ui.NewState(false),
		repeat:       ui.NewState(false),
		showQueue:    ui.NewState(false),
		glassStyle:   ui.NewState(0),
		outputIdx:    ui.NewState(0),
		volume:       ui.NewState(65),
		progress:     ui.NewState(0.35),
		hoverActive:  ui.NewState(false),
		hoverSummary: ui.NewState("Move pointer over artwork"),
	}
}

func (p *player) close() {
	if p.ns != nil {
		_ = p.ns.Close()
	}
}

func (p *player) currentTrack() glassTrack {
	idx := p.trackIdx.Get()
	if idx < 0 || idx >= len(tracks) {
		idx = 0
	}
	return tracks[idx]
}

func (p *player) togglePlayback() { ui.ToggleState(p.playing) }
func (p *player) toggleShuffle()  { ui.ToggleState(p.shuffle) }
func (p *player) toggleRepeat()   { ui.ToggleState(p.repeat) }
func (p *player) toggleQueue()    { ui.ToggleState(p.showQueue) }

func (p *player) prevTrack() {
	p.trackIdx.Update(func(i int) int {
		return (i - 1 + len(tracks)) % len(tracks)
	})
	p.progress.Set(0.15)
}

func (p *player) nextTrack() {
	p.trackIdx.Update(func(i int) int {
		return (i + 1) % len(tracks)
	})
	p.progress.Set(0.25)
}

func (p *player) cycleGlassStyle() {
	p.glassStyle.Update(func(s int) int { return (s + 1) % 3 })
}

func (p *player) cycleOutput() {
	p.outputIdx.Update(func(i int) int { return (i + 1) % len(outputDevices) })
}

func (p *player) activeGlass(radius float64) ui.Glass {
	var g ui.Glass
	switch p.glassStyle.Get() {
	case 1:
		g = ui.GlassClear()
	case 2:
		g = ui.GlassRegular().Tint(p.currentTrack().tint)
	default:
		g = ui.GlassRegular()
	}
	return g.Interactive(true).Shape(ui.GlassShapeRoundedRectangle, radius)
}

func (p *player) glassSurface(v ui.View, radius float64, fallback ui.BackgroundStyle, id string) ui.View {
	g := p.activeGlass(radius)
	return v.WhenAvailable(
		ui.FeatureLiquidGlass,
		func(in ui.View) ui.View {
			return in.GlassEffectWith(g).GlassEffectID(id, p.ns)
		},
		func(in ui.View) ui.View {
			return in.BackgroundStyle(fallback).CornerRadius(radius)
		},
	)
}

func (p *player) glassButton(v ui.View) ui.View {
	g := ui.GlassRegular().Interactive(true).Shape(ui.GlassShapeCircle, 0)
	return v.WhenAvailable(
		ui.FeatureLiquidGlass,
		func(in ui.View) ui.View { return in.GlassButtonStyle(g) },
		func(in ui.View) ui.View { return in.ButtonStyle(ui.ButtonStyleBorderless) },
	)
}

func main() {
	ui.Main(func() {
		p := newPlayer()
		defer p.close()
		if err := ui.Run(ui.App{
			StandardMenus: true,
			Windows: []ui.WindowConfig{{
				Title:    "Liquid Glass",
				Width:    width,
				Height:   height,
				Centered: true,
				Render:   func() ui.Viewable { return p.view() },
			}},
		}); err != nil {
			log.Fatal(err)
		}
	})
}

func (p *player) view() ui.View {
	return ui.NavigationSplitView(p.sidebar(), p.detail()).
		MinFrame(width, height)
}

func (p *player) sidebar() ui.View {
	styleNames := []string{"Regular", "Clear", "Tinted"}
	trackButtons := make([]ui.Viewable, len(tracks))
	cur := p.trackIdx.Get()
	for i, tr := range tracks {
		idx := i
		label := tr.title
		if idx == cur {
			label = "▶ " + label
		}
		style := ui.ButtonStyleBorderless
		if idx == cur {
			style = ui.ButtonStyleBorderedProminent
		}
		trackButtons[i] = ui.Button(label, func() {
			p.trackIdx.Set(idx)
			p.progress.Set(0.2)
		}).ButtonStyle(style).FillWidthAligned(ui.AlignLeading)
	}

	return ui.VStack(
		ui.Text("Tracks").Font(ui.FontHeadline).FillWidthAligned(ui.AlignLeading),
		ui.VStack(trackButtons...).Spacing(6),
		ui.Divider(),
		ui.Text("Glass Surface").Font(ui.FontHeadline).FillWidthAligned(ui.AlignLeading),
		ui.Picker("Style", p.glassStyle.Binding(),
			ui.Text(styleNames[0]).Tag(0),
			ui.Text(styleNames[1]).Tag(1),
			ui.Text(styleNames[2]).Tag(2),
		).PickerStyle(ui.PickerStyleSegmented),
		ui.Textf("Mode: %s", styleNames[p.glassStyle.Get()]).
			Font(ui.FontCaption).
			ForegroundStyleNamed("secondary").
			FillWidthAligned(ui.AlignLeading),
		ui.Divider(),
		ui.Text("Output").Font(ui.FontHeadline).FillWidthAligned(ui.AlignLeading),
		ui.Text(outputDevices[p.outputIdx.Get()]).
			Font(ui.FontCaption).
			ForegroundStyleNamed("secondary").
			FillWidthAligned(ui.AlignLeading),
		ui.Spacer(),
	).Spacing(10).Padding(16).FrameWidth(220)
}

func (p *player) detail() ui.View {
	return ui.ZStack(
		backdrop(),
		ui.GeometryReader(func(geo ui.GeometryProxy) ui.Viewable {
			sz := geo.Size()
			return ui.GlassEffectContainerSpaced(16,
				ui.VStack(
					p.topBar(sz),
					ui.Spacer(),
					p.trackCard(),
					p.queueDrawer(),
					ui.Spacer(),
					p.volumeBar(),
				).Spacing(14).Padding(20),
			)
		}),
	).View
}

func (p *player) topBar(sz ui.Size) ui.View {
	tr := p.currentTrack()
	content := ui.HStack(
		symbol("music.note", .9).ImageScale(ui.ImageScaleLarge),
		ui.VStack(
			ui.Text("Now Playing").Font(ui.FontHeadline).ForegroundStyle(white(.95)),
			ui.Textf("%s — %s (%.0f×%.0f)", tr.artist, tr.album, sz.Width, sz.Height).
				Font(ui.FontSubheadline).
				ForegroundStyle(white(.65)),
		),
		ui.Spacer(),
		p.glassButton(symbolButton("ellipsis.circle", .85, p.cycleGlassStyle)).Help("Cycle glass style"),
	).Padding(14)
	return p.glassSurface(content, 16, ui.BackgroundUltraThinMaterial, "glass-topbar")
}

func (p *player) trackCard() ui.View {
	tr := p.currentTrack()
	icon := "play.fill"
	if p.playing.Get() {
		icon = "pause.fill"
	}
	shuffleOpacity := 0.5
	if p.shuffle.Get() {
		shuffleOpacity = 1.0
	}
	repeatOpacity := 0.5
	if p.repeat.Get() {
		repeatOpacity = 1.0
	}
	artOpacity := 0.10
	if p.hoverActive.Get() {
		artOpacity = 0.22
	}

	artwork := ui.ZStack(
		ui.RoundedRectangle(16).ForegroundStyle(white(artOpacity)).FrameSize(180, 180),
		ui.VStack(
			symbol("waveform", .6).ImageScale(ui.ImageScaleLarge),
			ui.Text(p.hoverSummary.Get()).Font(ui.FontCaption2).ForegroundStyle(white(.7)),
		).Spacing(6),
	).OnContinuousHover(ui.CoordinateSpaceLocal, func(phase ui.HoverPhase) {
		if phase.Ended() {
			p.hoverActive.Set(false)
			p.hoverSummary.Set("Move pointer over artwork")
			return
		}
		p.hoverActive.Set(true)
		p.hoverSummary.Set(fmt.Sprintf("Hover %.0f, %.0f", phase.Location.X, phase.Location.Y))
	})

	card := ui.VStack(
		artwork,
		ui.Text(tr.title).Font(ui.FontTitle2).FontWeight(ui.WeightBold).ForegroundStyle(white(.95)),
		ui.Textf("%s · %s", tr.artist, tr.duration).Font(ui.FontBody).ForegroundStyle(white(.65)),
		ui.ProgressViewValue(p.progress.Get(), 1).Tint(white(.75)),
		ui.HStack(
			p.glassButton(symbolButton("shuffle", shuffleOpacity, p.toggleShuffle)).Help("Toggle shuffle"),
			p.glassButton(symbolButton("backward.fill", .85, p.prevTrack).ImageScale(ui.ImageScaleLarge)).Help("Previous track"),
			p.glassButton(symbolButton(icon, 1, p.togglePlayback).ImageScale(ui.ImageScaleLarge)).Help("Play or pause"),
			p.glassButton(symbolButton("forward.fill", .85, p.nextTrack).ImageScale(ui.ImageScaleLarge)).Help("Next track"),
			p.glassButton(symbolButton("repeat", repeatOpacity, p.toggleRepeat)).Help("Toggle repeat"),
		).Spacing(18),
	).Spacing(14).Padding(22)
	return p.glassSurface(card, 20, ui.BackgroundRegularMaterial, "glass-card")
}

func (p *player) queueDrawer() ui.View {
	if !p.showQueue.Get() {
		return ui.Empty()
	}
	next := tracks[(p.trackIdx.Get()+1)%len(tracks)]
	drawer := ui.HStack(
		symbol("text.line.first.and.arrowtriangle.forward", .7),
		ui.Textf("Up Next: %s — %s", next.title, next.artist).
			Font(ui.FontCaption).
			ForegroundStyle(white(.85)),
		ui.Spacer(),
		ui.Text(outputDevices[p.outputIdx.Get()]).
			Font(ui.FontCaption2).
			ForegroundStyle(white(.6)),
	).Spacing(8).Padding(12)
	return p.glassSurface(drawer, 14, ui.BackgroundThinMaterial, "glass-queue")
}

func (p *player) volumeBar() ui.View {
	value := ui.MapBinding(
		p.volume.Binding(),
		func(v int) float64 { return float64(v) },
		func(v float64) int { return int(v) },
	)
	queueOpacity := 0.55
	if p.showQueue.Get() {
		queueOpacity = 1.0
	}
	bar := ui.HStack(
		symbol("speaker.fill", .6).ImageScale(ui.ImageScaleSmall),
		ui.Slider("", value, 0, 100),
		symbol("speaker.wave.3.fill", .6).ImageScale(ui.ImageScaleSmall),
		ui.Divider().FrameSize(1, 20),
		p.glassButton(symbolButton("airplayaudio", .75, p.cycleOutput)).Help("Cycle output device"),
		p.glassButton(symbolButton("list.bullet", queueOpacity, p.toggleQueue)).Help("Toggle up-next drawer"),
	).Spacing(12).Padding(12)
	return p.glassSurface(bar, 14, ui.BackgroundThinMaterial, "glass-volume")
}

func backdrop() ui.ZStackView {
	return ui.ZStack(
		ui.LinearGradient(
			[]ui.Color{
				ui.ColorRGB(0.06, 0.03, 0.18),
				ui.ColorRGB(0.09, 0.12, 0.34),
				ui.ColorRGB(0.22, 0.06, 0.24),
			},
			ui.UnitPoint{X: 0, Y: 0},
			ui.UnitPoint{X: 1, Y: 1},
		),
		ui.RadialGradient(
			[]ui.Color{
				ui.ColorRGBA(0.45, 0.15, 0.85, 0.55),
				ui.ColorRGBA(0.45, 0.15, 0.85, 0),
			},
			ui.UnitPoint{X: 0.2, Y: 0.25},
			10,
			260,
		),
		ui.RadialGradient(
			[]ui.Color{
				ui.ColorRGBA(0.15, 0.55, 0.95, 0.45),
				ui.ColorRGBA(0.15, 0.55, 0.95, 0),
			},
			ui.UnitPoint{X: 0.8, Y: 0.75},
			10,
			240,
		),
	)
}

func white(opacity float64) ui.Color {
	return ui.ColorRGBA(1, 1, 1, opacity)
}

func symbol(name string, opacity float64) ui.View {
	return ui.ImageSystem(name).ForegroundStyle(white(opacity))
}

func symbolButton(name string, opacity float64, action func()) ui.View {
	return ui.ButtonView(ui.ImageSystem(name), action).ForegroundStyle(white(opacity))
}
