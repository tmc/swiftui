//go:build darwin && arm64

// Command pure-controls shows native SwiftUI controls bound to Go state.
package main

import (
	"log"
	"unicode/utf8"

	"github.com/tmc/swiftui"
)

const (
	formWidth  = 520
	formHeight = 460
)

type form struct {
	name          *swiftui.State[string]
	password      *swiftui.State[string]
	notifications *swiftui.State[bool]
	volume        *swiftui.State[float64]
	frequency     *swiftui.State[int]
}

var frequencies = [...]string{"Daily", "Weekly", "Monthly"}

func newForm() *form {
	return &form{
		name:          swiftui.NewState("Taylor"),
		password:      swiftui.NewState(""),
		notifications: swiftui.NewState(true),
		volume:        swiftui.NewState(0.5),
		frequency:     swiftui.NewState(0),
	}
}

func (f *form) reset() {
	f.name.Set("Taylor")
	f.password.Set("")
	f.notifications.Set(true)
	f.volume.Set(0.5)
	f.frequency.Set(0)
}

func (f *form) view() swiftui.Viewable {
	frequency := f.frequency.Get()
	frequencyName := "None"
	if frequency >= 0 && frequency < len(frequencies) {
		frequencyName = frequencies[frequency]
	}
	return swiftui.List(
		swiftui.Section("Account",
			swiftui.TextField("Name", f.name.Binding()),
			swiftui.SecureField("Password", f.password.Binding()),
		),
		swiftui.Section("Notifications",
			swiftui.Toggle("Enable notifications", f.notifications.Binding()),
			swiftui.Slider("Volume", f.volume.Binding(), 0, 1),
			swiftui.Picker("Frequency", f.frequency.Binding(),
				swiftui.Text(frequencies[0]).Tag(0),
				swiftui.Text(frequencies[1]).Tag(1),
				swiftui.Text(frequencies[2]).Tag(2),
			),
		),
		swiftui.Section("Summary",
			swiftui.Textf("%s · Notifications: %t · Volume: %.0f%%", f.name.Get(), f.notifications.Get(), 100*f.volume.Get()),
			swiftui.Textf("Password: %d characters · Frequency: %s", utf8.RuneCountInString(f.password.Get()), frequencyName),
			swiftui.Button("Reset", f.reset),
		),
	).FrameSize(formWidth, formHeight)
}

func main() {
	swiftui.Main(func() {
		f := newForm()
		if err := swiftui.Run(swiftui.App{
			StandardMenus: true,
			Windows: []swiftui.WindowConfig{{
				Title:  "Profile Controls",
				Width:  formWidth,
				Height: formHeight,
				Render: f.view,
			}},
		}); err != nil {
			log.Fatal(err)
		}
	})
}
