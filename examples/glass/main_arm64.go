//go:build darwin && arm64

// Command glass shows SwiftUI materials over a colorful music-player
// backdrop. Run it from this directory with go run .
package main

import (
	"log"
	"runtime"

	ui "github.com/tmc/swiftui"
)

const (
	width  = 600
	height = 550
)

type player struct {
	playing  *ui.State[bool]
	volume   *ui.State[int]
	progress *ui.State[float64]
}

func newPlayer() *player {
	return &player{
		playing:  ui.NewState(false),
		volume:   ui.NewState(65),
		progress: ui.NewState(0.35),
	}
}

func (p *player) togglePlayback() {
	p.playing.Set(!p.playing.Get())
}

func main() {
	runtime.LockOSThread()
	p := newPlayer()
	if err := ui.Run(ui.App{Windows: []ui.WindowConfig{{
		Title: "Glass", Width: width, Height: height, Centered: true, Render: func() ui.Viewable { return p.view().MinFrame(width, height) },
	}}}); err != nil {
		log.Fatal(err)
	}
}

func (p *player) view() ui.View {
	return ui.ZStack(
		backdrop(),
		ui.VStack(
			topBar(),
			ui.Spacer(),
			p.trackCard(),
			ui.Spacer(),
			p.volumeBar(),
		).Spacing(16).Padding(20),
	).View
}

func topBar() ui.View {
	return ui.HStack(
		symbol("music.note", .9).ImageScale(ui.ImageScaleLarge),
		ui.VStack(
			ui.Text("Now Playing").Font(ui.FontHeadline).ForegroundStyle(white(.95)),
			ui.Text("Ambient Waves - Glass Sessions").Font(ui.FontSubheadline).ForegroundStyle(white(.6)),
		),
		ui.Spacer(),
		symbolButton("ellipsis.circle", .7, nil),
	).Padding(16).BackgroundStyle(ui.BackgroundUltraThinMaterial).CornerRadius(16)
}

func (p *player) trackCard() ui.View {
	icon := "play.fill"
	if p.playing.Get() {
		icon = "pause.fill"
	}
	return ui.VStack(
		ui.ZStack(
			ui.RoundedRectangle(16).ForegroundStyle(white(.08)).FrameSize(200, 200),
			ui.VStack(
				symbol("waveform", .4).ImageScale(ui.ImageScaleLarge),
				ui.Text("Waveform").Font(ui.FontCaption).ForegroundStyle(white(.3)),
			),
		),
		ui.Text("Liquid Glass").Font(ui.FontTitle2).FontWeight(ui.WeightBold).ForegroundStyle(white(.95)),
		ui.Text("Ambient Waves").Font(ui.FontBody).ForegroundStyle(white(.5)),
		ui.ProgressViewValue(p.progress.Get(), 1).Tint(white(.6)),
		ui.HStack(
			symbolButton("shuffle", .5, nil),
			symbolButton("backward.fill", .8, nil).ImageScale(ui.ImageScaleLarge),
			symbolButton(icon, 1, p.togglePlayback).ImageScale(ui.ImageScaleLarge),
			symbolButton("forward.fill", .8, nil).ImageScale(ui.ImageScaleLarge),
			symbolButton("repeat", .5, nil),
		).Spacing(24),
	).Spacing(16).Padding(24).BackgroundStyle(ui.BackgroundRegularMaterial).CornerRadius(20)
}

func (p *player) volumeBar() ui.View {
	value := ui.NewBinding(
		func() float64 { return float64(p.volume.Get()) },
		func(v float64) { p.volume.Set(int(v)) },
	)
	return ui.HStack(
		symbol("speaker.fill", .5).ImageScale(ui.ImageScaleSmall),
		ui.Slider("", value, 0, 100),
		symbol("speaker.wave.3.fill", .5).ImageScale(ui.ImageScaleSmall),
		ui.Divider().FrameSize(1, 20),
		symbolButton("airplayaudio", .5, nil),
		symbolButton("list.bullet", .5, nil),
	).Spacing(12).Padding(12).BackgroundStyle(ui.BackgroundThinMaterial).CornerRadius(14)
}

func backdrop() ui.ZStackView {
	return ui.ZStack(
		ui.ColorRGB(.05, .02, .15).View(),
		ui.Circle().ForegroundStyle(ui.ColorRGBA(.4, .1, .7, .6)).FrameSize(300, 300).Offset(-100, -120).Blur(60),
		ui.Circle().ForegroundStyle(ui.ColorRGBA(.1, .3, .8, .5)).FrameSize(250, 250).Offset(120, 80).Blur(50),
		ui.Circle().ForegroundStyle(ui.ColorRGBA(.8, .2, .5, .4)).FrameSize(200, 200).Offset(-50, 150).Blur(40),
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
