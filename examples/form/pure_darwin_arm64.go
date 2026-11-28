//go:build darwin && arm64

// Command form demonstrates native SwiftUI form controls bound to Go state.
package main

import (
	"fmt"
	"log"
	"time"

	pure "github.com/tmc/swiftui"
)

const (
	formWidth  = 660
	formHeight = 600
)

type profile struct {
	name, password, bio *pure.State[string]
	notifications       *pure.State[bool]
	volume              *pure.State[int]
	color               *pure.State[pure.RGBA]
	date                *pure.State[float64]
}

func newProfile(now time.Time) *profile {
	return &profile{
		name:          pure.NewState("Taylor"),
		password:      pure.NewState(""),
		bio:           pure.NewState("Building native macOS UIs from Go."),
		notifications: pure.NewState(true),
		volume:        pure.NewState(50),
		color:         pure.NewState(pure.RGBA{Red: 0.2, Green: 0.5, Blue: 1.0, Alpha: 1.0}),
		date:          pure.NewState(float64(now.Add(2 * time.Hour).Unix())),
	}
}

func main() {
	p := newProfile(time.Now())
	pure.Main(func() {
		if err := pure.Run(pure.App{StandardMenus: true, Windows: []pure.WindowConfig{{
			Title: "Profile Form", Width: formWidth, Height: formHeight,
			Centered: true, Render: p.render,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func (p *profile) volumeBinding() pure.Binding[float64] {
	return pure.NewBinding(
		func() float64 { return float64(p.volume.Get()) },
		func(volume float64) { p.volume.Set(int(volume)) },
	)
}

func (p *profile) render() pure.Viewable {
	return pure.Form(
		pure.HStack(
			vStack(4,
				pure.HStack(
					pure.Text("Profile Form").
						Font(pure.FontTitle2).
						FontWeight(pure.WeightBold),
					pure.Spacer(),
				),
				pure.HStack(
					pure.Text("A compact settings-style surface that shows common SwiftUI form controls working together.").
						Font(pure.FontCallout).
						ForegroundStyleNamed("secondary"),
					pure.Spacer(),
				),
			).FillWidth(),
			pure.Label("Draft", "square.and.pencil").
				Font(pure.FontCaption).
				ForegroundStyle(pure.ColorRGBA(0.95, 0.7, 0.2, 1.0)),
		),

		pure.Section("Account",
			vStack(12,
				pure.TextField("Name", p.name.Binding()),
				pure.SecureField("Password", p.password.Binding()),
				infoLine("Access", "Member workspace"),
			),
		),

		pure.Section("Summary",
			vStack(10,
				infoLine("Notifications", onOffLabel(p.notifications.Get(), "Enabled", "Muted")),
				infoLine("Volume", fmt.Sprintf("%d%%", p.volume.Get())),
				infoLine("Reminder", "Today"),
				infoLine("Accent", "Linked to picker below"),
			),
		),

		pure.Section("Profile",
			pure.TextEditor(p.bio.Binding()).FrameSize(600, 110),
		),

		pure.Section("Preferences",
			vStack(12,
				pure.Toggle("Notifications", p.notifications.Binding()),
				pure.Slider("Volume", p.volumeBinding(), 0, 100),
				pure.ColorPicker("Accent Color", p.color.Binding(), true),
				pure.DatePicker("Reminder", p.date.Binding()),
			),
		),
	).Padding(24).MinFrame(formWidth, formHeight)
}

func infoLine(label, value string) pure.View {
	return pure.HStack(
		pure.Text(label).
			ForegroundStyleNamed("secondary"),
		pure.Spacer(),
		pure.Text(value).
			Font(pure.FontCaption).
			FontWeight(pure.WeightMedium),
	).View
}

func onOffLabel(v bool, on, off string) string {
	if v {
		return on
	}
	return off
}

func vStack(spacing float64, children ...pure.Viewable) pure.View {
	return pure.VStack(children...).Spacing(spacing).View
}
