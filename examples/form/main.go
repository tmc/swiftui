//go:build darwin && arm64

// Command form demonstrates native SwiftUI form controls bound to Go state.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/tmc/swiftui"
)

const (
	formWidth  = 660
	formHeight = 600
)

type profile struct {
	name, password, bio *swiftui.State[string]
	notifications       *swiftui.State[bool]
	volume              *swiftui.State[int]
	color               *swiftui.State[swiftui.RGBA]
	date                *swiftui.State[float64]
}

func newProfile(now time.Time) *profile {
	return &profile{
		name:          swiftui.NewState("Taylor"),
		password:      swiftui.NewState(""),
		bio:           swiftui.NewState("Building native macOS UIs from Go."),
		notifications: swiftui.NewState(true),
		volume:        swiftui.NewState(50),
		color:         swiftui.NewState(swiftui.RGBA{Red: 0.2, Green: 0.5, Blue: 1.0, Alpha: 1.0}),
		date:          swiftui.NewState(float64(now.Add(2 * time.Hour).Unix())),
	}
}

func main() {
	p := newProfile(time.Now())
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title: "Profile Form", Width: formWidth, Height: formHeight,
			Centered: true, Render: p.render,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func (p *profile) volumeBinding() swiftui.Binding[float64] {
	return swiftui.MapBinding(
		p.volume.Binding(),
		func(v int) float64 { return float64(v) },
		func(v float64) int { return int(v) },
	)
}

func (p *profile) render() swiftui.Viewable {
	reminder := time.Unix(int64(p.date.Get()), 0).Format("Jan 2, 3:04 PM")
	return swiftui.Form(
		swiftui.HStack(
			vStack(4,
				swiftui.HStack(
					swiftui.Text("Profile Form").
						Font(swiftui.FontTitle2).
						FontWeight(swiftui.WeightBold),
					swiftui.Spacer(),
				),
				swiftui.HStack(
					swiftui.Text("A compact settings-style surface that shows common SwiftUI form controls working together.").
						Font(swiftui.FontCallout).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
				),
			).FillWidth(),
			swiftui.Label("Draft", "square.and.pencil").
				Font(swiftui.FontCaption).
				ForegroundStyle(swiftui.ColorRGBA(0.95, 0.7, 0.2, 1.0)),
		),

		swiftui.Section("Account",
			vStack(12,
				swiftui.TextField("Name", p.name.Binding()),
				swiftui.SecureField("Password", p.password.Binding()),
				infoLine("Access", "Member workspace"),
			),
		),

		swiftui.Section("Summary",
			vStack(10,
				infoLine("Notifications", onOffLabel(p.notifications.Get(), "Enabled", "Muted")),
				infoLine("Volume", fmt.Sprintf("%d%%", p.volume.Get())),
				infoLine("Reminder", reminder),
				infoLine("Accent", "Linked to picker below"),
			),
		),

		swiftui.Section("Profile",
			swiftui.TextEditor(p.bio.Binding()).FillWidth().FrameHeight(110),
		),

		swiftui.Section("Preferences",
			vStack(12,
				swiftui.HStack(
					swiftui.Toggle("Notifications", p.notifications.Binding()),
					swiftui.Spacer(),
					swiftui.Button(onOffLabel(p.notifications.Get(), "Mute", "Unmute"), func() {
						swiftui.ToggleState(p.notifications)
					}).ButtonStyle(swiftui.ButtonStyleBordered),
				),
				swiftui.Slider("Volume", p.volumeBinding(), 0, 100),
				swiftui.ColorPicker("Accent Color", p.color.Binding(), true),
				swiftui.DatePicker("Reminder", p.date.Binding()),
			),
		),
	).Padding(24).MinFrame(formWidth, formHeight)
}

func infoLine(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).
			ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightMedium),
	).View
}

func onOffLabel(v bool, on, off string) string {
	if v {
		return on
	}
	return off
}

func vStack(spacing float64, children ...swiftui.Viewable) swiftui.View {
	return swiftui.VStack(children...).Spacing(spacing).View
}
