//go:build darwin && arm64

// Command settings demonstrates a comprehensive macOS settings panel built
// with pure-Go SwiftUI.
package main

import (
	"log"
	"math"
	"time"

	"github.com/tmc/swiftui"
)

type settingsSnapshot struct {
	Username         string
	APIKey           string
	Bio              string
	EmailNotif       bool
	PushNotif        bool
	SoundNotif       bool
	StartTime        float64
	EndTime          float64
	ReminderInterval int
	Theme            int
	AccentColor      swiftui.RGBA
	Opacity          float64
	FontFamily       int
	FontSize         float64
	SidebarWidth     float64
	CompactMode      bool
	GridColumns      int
	HWAccel          bool
	CacheSize        float64
	Analytics        bool
	ProxyURL         string
	Timeout          int
	Protocol         int
	VerboseLog       bool
	DevTools         bool
}

func main() {
	username := swiftui.NewState("taylor")
	apiKey := swiftui.NewState("sk-live-demo-4821")
	bio := swiftui.NewState("Designing a native control surface with SwiftUI and Go.")
	emailNotif := swiftui.NewState(true)
	pushNotif := swiftui.NewState(true)
	soundNotif := swiftui.NewState(false)
	startTime := swiftui.NewState(float64(time.Now().Unix()))
	endTime := swiftui.NewState(float64(time.Now().Add(8 * time.Hour).Unix()))
	reminderInterval := swiftui.NewState(15)

	theme := swiftui.NewState(0)
	accentColor := swiftui.NewState(swiftui.RGBA{Red: 0.2, Green: 0.5, Blue: 1.0, Alpha: 1.0})
	opacity := swiftui.NewState(1.0)
	fontFamily := swiftui.NewState(0)
	fontSize := swiftui.NewState(14.0)
	sidebarWidth := swiftui.NewState(250.0)
	compactMode := swiftui.NewState(false)
	gridColumns := swiftui.NewState(3)

	hwAccel := swiftui.NewState(true)
	cacheSize := swiftui.NewState(512.0)
	analytics := swiftui.NewState(false)
	proxyURL := swiftui.NewState("https://proxy.example.internal")
	timeout := swiftui.NewState(30)
	protocol := swiftui.NewState(1)
	verboseLog := swiftui.NewState(false)
	devTools := swiftui.NewState(false)
	showResetConfirm := swiftui.NewState(false)
	showClearAlert := swiftui.NewState(false)
	showDeleteConfirm := swiftui.NewState(false)

	capture := func() settingsSnapshot {
		return settingsSnapshot{
			Username:         username.Get(),
			APIKey:           apiKey.Get(),
			Bio:              bio.Get(),
			EmailNotif:       emailNotif.Get(),
			PushNotif:        pushNotif.Get(),
			SoundNotif:       soundNotif.Get(),
			StartTime:        startTime.Get(),
			EndTime:          endTime.Get(),
			ReminderInterval: reminderInterval.Get(),
			Theme:            theme.Get(),
			AccentColor:      accentColor.Get(),
			Opacity:          opacity.Get(),
			FontFamily:       fontFamily.Get(),
			FontSize:         math.Round(fontSize.Get()),
			SidebarWidth:     math.Round(sidebarWidth.Get()),
			CompactMode:      compactMode.Get(),
			GridColumns:      gridColumns.Get(),
			HWAccel:          hwAccel.Get(),
			CacheSize:        math.Round(cacheSize.Get()),
			Analytics:        analytics.Get(),
			ProxyURL:         proxyURL.Get(),
			Timeout:          timeout.Get(),
			Protocol:         protocol.Get(),
			VerboseLog:       verboseLog.Get(),
			DevTools:         devTools.Get(),
		}
	}

	apply := func(s settingsSnapshot) {
		username.Set(s.Username)
		apiKey.Set(s.APIKey)
		bio.Set(s.Bio)
		emailNotif.Set(s.EmailNotif)
		pushNotif.Set(s.PushNotif)
		soundNotif.Set(s.SoundNotif)
		startTime.Set(s.StartTime)
		endTime.Set(s.EndTime)
		reminderInterval.Set(s.ReminderInterval)
		theme.Set(s.Theme)
		accentColor.Set(s.AccentColor)
		opacity.Set(s.Opacity)
		fontFamily.Set(s.FontFamily)
		fontSize.Set(s.FontSize)
		sidebarWidth.Set(s.SidebarWidth)
		compactMode.Set(s.CompactMode)
		gridColumns.Set(s.GridColumns)
		hwAccel.Set(s.HWAccel)
		cacheSize.Set(s.CacheSize)
		analytics.Set(s.Analytics)
		proxyURL.Set(s.ProxyURL)
		timeout.Set(s.Timeout)
		protocol.Set(s.Protocol)
		verboseLog.Set(s.VerboseLog)
		devTools.Set(s.DevTools)
	}

	saved := swiftui.NewState(capture())
	defaults := saved.Get()

	diffCount := func(a, b settingsSnapshot) int {
		n := 0
		if a.Username != b.Username {
			n++
		}
		if a.APIKey != b.APIKey {
			n++
		}
		if a.Bio != b.Bio {
			n++
		}
		if a.EmailNotif != b.EmailNotif {
			n++
		}
		if a.PushNotif != b.PushNotif {
			n++
		}
		if a.SoundNotif != b.SoundNotif {
			n++
		}
		if a.StartTime != b.StartTime {
			n++
		}
		if a.EndTime != b.EndTime {
			n++
		}
		if a.ReminderInterval != b.ReminderInterval {
			n++
		}
		if a.Theme != b.Theme {
			n++
		}
		if a.AccentColor != b.AccentColor {
			n++
		}
		if a.Opacity != b.Opacity {
			n++
		}
		if a.FontFamily != b.FontFamily {
			n++
		}
		if a.FontSize != b.FontSize {
			n++
		}
		if a.SidebarWidth != b.SidebarWidth {
			n++
		}
		if a.CompactMode != b.CompactMode {
			n++
		}
		if a.GridColumns != b.GridColumns {
			n++
		}
		if a.HWAccel != b.HWAccel {
			n++
		}
		if a.CacheSize != b.CacheSize {
			n++
		}
		if a.Analytics != b.Analytics {
			n++
		}
		if a.ProxyURL != b.ProxyURL {
			n++
		}
		if a.Timeout != b.Timeout {
			n++
		}
		if a.Protocol != b.Protocol {
			n++
		}
		if a.VerboseLog != b.VerboseLog {
			n++
		}
		if a.DevTools != b.DevTools {
			n++
		}
		return n
	}

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Settings",
			Width:  660,
			Height: 620,
			Render: func() swiftui.Viewable {
				generalTab := swiftui.Form(
					swiftui.Section("Profile",
						swiftui.VStack(
							swiftui.TextField("Username", username.Binding()),
							swiftui.SecureField("API Key", apiKey.Binding()),
							swiftui.TextEditor(bio.Binding()).FrameSize(520, 80),
						),
					),
					swiftui.Section("Notifications",
						swiftui.VStack(
							swiftui.Toggle("Email notifications", emailNotif.Binding()),
							swiftui.Toggle("Push notifications", pushNotif.Binding()),
							swiftui.Toggle("Sound alerts", soundNotif.Binding()),
						),
					),
					swiftui.Section("Schedule",
						swiftui.VStack(
							swiftui.DatePicker("Start time", startTime.Binding()),
							swiftui.DatePicker("End time", endTime.Binding()),
							swiftui.Stepper("Reminder interval (min)", reminderInterval.Binding(), 1, 60),
						),
					),
				).TabItem("General", "gearshape")

				previewText := swiftui.Text("The quick brown fox jumps over the lazy dog").
					Font(swiftui.SystemFont(fontSize.Get()))
				switch fontFamily.Get() {
				case 1:
					previewText = previewText.Monospaced(true)
				case 3:
					previewText = swiftui.Text("The quick brown fox jumps over the lazy dog").
						Font(swiftui.FontSystemDesign(fontSize.Get(), swiftui.WeightRegular, swiftui.FontDesignRounded))
				}

				appearanceTab := swiftui.Form(
					swiftui.Section("Theme",
						swiftui.VStack(
							swiftui.Picker("Appearance", theme.Binding(),
								swiftui.Text("Light").Tag(0),
								swiftui.Text("Dark").Tag(1),
								swiftui.Text("Auto").Tag(2),
							).PickerStyle(swiftui.PickerStyleSegmented),
							swiftui.ColorPicker("Accent color", accentColor.Binding(), true),
							swiftui.Slider("Opacity", opacity.Binding(), 0.0, 1.0),
						),
					),
					swiftui.Section("Typography",
						swiftui.VStack(
							swiftui.Picker("Font family", fontFamily.Binding(),
								swiftui.Text("System").Tag(0),
								swiftui.Text("Monospaced").Tag(1),
								swiftui.Text("Serif").Tag(2),
								swiftui.Text("Rounded").Tag(3),
							),
							swiftui.Slider("Font size", fontSize.Binding(), 10, 32),
							previewText,
						),
					),
					swiftui.Section("Layout",
						swiftui.VStack(
							swiftui.Slider("Sidebar width", sidebarWidth.Binding(), 150, 400),
							swiftui.Toggle("Compact mode", compactMode.Binding()),
							swiftui.Stepper("Grid columns", gridColumns.Binding(), 1, 6),
						),
					),
				).TabItem("Appearance", "paintbrush")

				advancedTab := swiftui.Form(
					swiftui.Section("Performance",
						swiftui.VStack(
							swiftui.Toggle("Hardware acceleration", hwAccel.Binding()),
							swiftui.Slider("Cache size (MB)", cacheSize.Binding(), 64, 2048),
							swiftui.Toggle("Analytics", analytics.Binding()),
						),
					),
					swiftui.Section("Network",
						swiftui.VStack(
							swiftui.TextField("Proxy URL", proxyURL.Binding()),
							swiftui.Stepper("Timeout (seconds)", timeout.Binding(), 5, 120),
							swiftui.Picker("Protocol", protocol.Binding(),
								swiftui.Text("HTTP").Tag(0),
								swiftui.Text("HTTPS").Tag(1),
								swiftui.Text("SOCKS5").Tag(2),
							).PickerStyle(swiftui.PickerStyleSegmented),
						),
					),
					swiftui.Section("Debug",
						swiftui.VStack(
							swiftui.Toggle("Verbose logging", verboseLog.Binding()),
							swiftui.Toggle("Developer tools", devTools.Binding()),
							swiftui.Button("Reset All Settings", func() {
								showResetConfirm.Set(true)
							}).ConfirmationDialog("Are you sure you want to reset all settings?", showResetConfirm.Binding(),
								swiftui.VStack(
									swiftui.Button("Reset", func() {
										apply(defaults)
									}),
								),
							),
						),
					),
					swiftui.Section("Danger Zone",
						swiftui.VStack(
							swiftui.Button("Clear Cache", func() {
								showClearAlert.Set(true)
							}).Alert("Clear Cache", "This will remove all cached data.", showClearAlert.Binding()),
							swiftui.Button("Delete Account", func() {
								showDeleteConfirm.Set(true)
							}).ForegroundStyle(swiftui.ColorRGBA(1.0, 0.3, 0.3, 1.0)).
								ConfirmationDialog("This action cannot be undone. Delete your account?", showDeleteConfirm.Binding(),
									swiftui.VStack(
										swiftui.Button("Delete Account", func() {}),
									),
								),
						),
					),
				).TabItem("Advanced", "wrench.and.screwdriver")

				n := diffCount(capture(), saved.Get())
				statusBar := swiftui.HStack(
					swiftui.Textf("Settings modified: %d changes", n).
						Font(swiftui.FontCaption).
						ForegroundStyleNamed("secondary"),
					swiftui.Spacer(),
					swiftui.Button("Revert", func() {
						apply(saved.Get())
					}).ButtonStyle(swiftui.ButtonStyleBordered),
					swiftui.Button("Save", func() {
						saved.Set(capture())
					}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
				).Padding(12)

				return swiftui.VStack(
					swiftui.TabView(generalTab, appearanceTab, advancedTab).FillSize(),
					swiftui.Divider(),
					statusBar,
				)
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}
