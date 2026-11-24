//go:build darwin && arm64

// Command pure-controls shows native SwiftUI controls bound to Go state.
package main

import (
	"log"
	"runtime"
	"unicode/utf8"

	pure "github.com/tmc/swiftui"
)

const (
	formWidth  = 520
	formHeight = 460
)

type form struct {
	name          *pure.State[string]
	password      *pure.State[string]
	notifications *pure.State[bool]
	volume        *pure.State[float64]
	frequency     *pure.State[int]
}

var frequencies = [...]string{"Daily", "Weekly", "Monthly"}

func newForm() *form {
	return &form{
		name:          pure.NewState("Taylor"),
		password:      pure.NewState(""),
		notifications: pure.NewState(true),
		volume:        pure.NewState(0.5),
		frequency:     pure.NewState(0),
	}
}

func (f *form) reset() {
	f.name.Set("Taylor")
	f.password.Set("")
	f.notifications.Set(true)
	f.volume.Set(0.5)
	f.frequency.Set(0)
}

func (f *form) view() pure.Viewable {
	frequency := f.frequency.Get()
	frequencyName := "None"
	if frequency >= 0 && frequency < len(frequencies) {
		frequencyName = frequencies[frequency]
	}
	return pure.List(
		pure.Section("Account",
			pure.TextField("Name", f.name.Binding()),
			pure.SecureField("Password", f.password.Binding()),
		),
		pure.Section("Notifications",
			pure.Toggle("Enable notifications", f.notifications.Binding()),
			pure.Slider("Volume", f.volume.Binding(), 0, 1),
			pure.Picker("Frequency", f.frequency.Binding(),
				pure.Text(frequencies[0]).Tag(0),
				pure.Text(frequencies[1]).Tag(1),
				pure.Text(frequencies[2]).Tag(2),
			),
		),
		pure.Section("Summary",
			pure.Textf("%s · Notifications: %t · Volume: %.0f%%", f.name.Get(), f.notifications.Get(), 100*f.volume.Get()),
			pure.Textf("Password: %d characters · Frequency: %s", utf8.RuneCountInString(f.password.Get()), frequencyName),
			pure.Button("Reset", f.reset),
		),
	).FrameSize(formWidth, formHeight)
}

func main() {
	runtime.LockOSThread()
	f := newForm()
	if err := pure.RunWindow("Profile Controls", formWidth, formHeight, f.view); err != nil {
		log.Fatal(err)
	}
}
