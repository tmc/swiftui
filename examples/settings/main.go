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

const (
	settingsWidth  = 660
	settingsHeight = 620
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

type settingsModel struct {
	username         *swiftui.State[string]
	apiKey           *swiftui.State[string]
	bio              *swiftui.State[string]
	emailNotif       *swiftui.State[bool]
	pushNotif        *swiftui.State[bool]
	soundNotif       *swiftui.State[bool]
	startTime        *swiftui.State[float64]
	endTime          *swiftui.State[float64]
	reminderInterval *swiftui.State[int]

	theme        *swiftui.State[int]
	accentColor  *swiftui.State[swiftui.RGBA]
	opacity      *swiftui.State[float64]
	fontFamily   *swiftui.State[int]
	fontSize     *swiftui.State[float64]
	sidebarWidth *swiftui.State[float64]
	compactMode  *swiftui.State[bool]
	gridColumns  *swiftui.State[int]

	hwAccel           *swiftui.State[bool]
	cacheSize         *swiftui.State[float64]
	analytics         *swiftui.State[bool]
	proxyURL          *swiftui.State[string]
	timeout           *swiftui.State[int]
	protocol          *swiftui.State[int]
	verboseLog        *swiftui.State[bool]
	devTools          *swiftui.State[bool]
	showResetConfirm  *swiftui.State[bool]
	showClearAlert    *swiftui.State[bool]
	showDeleteConfirm *swiftui.State[bool]
	accountNotice     *swiftui.State[string]

	saved    *swiftui.State[settingsSnapshot]
	defaults settingsSnapshot
}

func newSettingsModel(now time.Time) *settingsModel {
	m := &settingsModel{
		username:          swiftui.NewState("taylor"),
		apiKey:            swiftui.NewState("sk-live-demo-4821"),
		bio:               swiftui.NewState("Designing a native control surface with SwiftUI and Go."),
		emailNotif:        swiftui.NewState(true),
		pushNotif:         swiftui.NewState(true),
		soundNotif:        swiftui.NewState(false),
		startTime:         swiftui.NewState(float64(now.Unix())),
		endTime:           swiftui.NewState(float64(now.Add(8 * time.Hour).Unix())),
		reminderInterval:  swiftui.NewState(15),
		theme:             swiftui.NewState(2),
		accentColor:       swiftui.NewState(swiftui.RGBA{Red: 0.2, Green: 0.5, Blue: 1.0, Alpha: 1.0}),
		opacity:           swiftui.NewState(1.0),
		fontFamily:        swiftui.NewState(0),
		fontSize:          swiftui.NewState(14.0),
		sidebarWidth:      swiftui.NewState(250.0),
		compactMode:       swiftui.NewState(false),
		gridColumns:       swiftui.NewState(3),
		hwAccel:           swiftui.NewState(true),
		cacheSize:         swiftui.NewState(512.0),
		analytics:         swiftui.NewState(false),
		proxyURL:          swiftui.NewState("https://proxy.example.internal"),
		timeout:           swiftui.NewState(30),
		protocol:          swiftui.NewState(1),
		verboseLog:        swiftui.NewState(false),
		devTools:          swiftui.NewState(false),
		showResetConfirm:  swiftui.NewState(false),
		showClearAlert:    swiftui.NewState(false),
		showDeleteConfirm: swiftui.NewState(false),
		accountNotice:     swiftui.NewState(""),
	}
	m.defaults = m.capture()
	m.saved = swiftui.NewState(m.defaults)
	return m
}

func (m *settingsModel) capture() settingsSnapshot {
	return settingsSnapshot{
		Username:         m.username.Get(),
		APIKey:           m.apiKey.Get(),
		Bio:              m.bio.Get(),
		EmailNotif:       m.emailNotif.Get(),
		PushNotif:        m.pushNotif.Get(),
		SoundNotif:       m.soundNotif.Get(),
		StartTime:        m.startTime.Get(),
		EndTime:          m.endTime.Get(),
		ReminderInterval: m.reminderInterval.Get(),
		Theme:            m.theme.Get(),
		AccentColor:      m.accentColor.Get(),
		Opacity:          m.opacity.Get(),
		FontFamily:       m.fontFamily.Get(),
		FontSize:         math.Round(m.fontSize.Get()),
		SidebarWidth:     math.Round(m.sidebarWidth.Get()),
		CompactMode:      m.compactMode.Get(),
		GridColumns:      m.gridColumns.Get(),
		HWAccel:          m.hwAccel.Get(),
		CacheSize:        math.Round(m.cacheSize.Get()),
		Analytics:        m.analytics.Get(),
		ProxyURL:         m.proxyURL.Get(),
		Timeout:          m.timeout.Get(),
		Protocol:         m.protocol.Get(),
		VerboseLog:       m.verboseLog.Get(),
		DevTools:         m.devTools.Get(),
	}
}

func (m *settingsModel) apply(s settingsSnapshot) {
	m.username.Set(s.Username)
	m.apiKey.Set(s.APIKey)
	m.bio.Set(s.Bio)
	m.emailNotif.Set(s.EmailNotif)
	m.pushNotif.Set(s.PushNotif)
	m.soundNotif.Set(s.SoundNotif)
	m.startTime.Set(s.StartTime)
	m.endTime.Set(s.EndTime)
	m.reminderInterval.Set(s.ReminderInterval)
	m.theme.Set(s.Theme)
	m.accentColor.Set(s.AccentColor)
	m.opacity.Set(s.Opacity)
	m.fontFamily.Set(s.FontFamily)
	m.fontSize.Set(s.FontSize)
	m.sidebarWidth.Set(s.SidebarWidth)
	m.compactMode.Set(s.CompactMode)
	m.gridColumns.Set(s.GridColumns)
	m.hwAccel.Set(s.HWAccel)
	m.cacheSize.Set(s.CacheSize)
	m.analytics.Set(s.Analytics)
	m.proxyURL.Set(s.ProxyURL)
	m.timeout.Set(s.Timeout)
	m.protocol.Set(s.Protocol)
	m.verboseLog.Set(s.VerboseLog)
	m.devTools.Set(s.DevTools)
}

func (m *settingsModel) deleteAccount() {
	m.apply(m.defaults)
	m.username.Set("")
	m.apiKey.Set("")
	m.bio.Set("")
	m.saved.Set(m.capture())
	m.accountNotice.Set("Account deleted — profile cleared.")
}

func diffCount(a, b settingsSnapshot) int {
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

func (m *settingsModel) view() swiftui.View {
	generalTab := swiftui.Form(
		swiftui.Section("Profile",
			swiftui.VStack(
				swiftui.TextField("Username", m.username.Binding()),
				swiftui.SecureField("API Key", m.apiKey.Binding()),
				swiftui.TextEditor(m.bio.Binding()).FillWidth().FrameHeight(80),
			),
		),
		swiftui.Section("Notifications",
			swiftui.VStack(
				swiftui.Toggle("Email notifications", m.emailNotif.Binding()),
				swiftui.Toggle("Push notifications", m.pushNotif.Binding()),
				swiftui.Toggle("Sound alerts", m.soundNotif.Binding()),
			),
		),
		swiftui.Section("Schedule",
			swiftui.VStack(
				swiftui.DatePicker("Start time", m.startTime.Binding()),
				swiftui.DatePicker("End time", m.endTime.Binding()),
				swiftui.Stepper("Reminder interval (min)", m.reminderInterval.Binding(), 1, 60),
			),
		),
	).TabItem("General", "gearshape")

	size := m.fontSize.Get()
	previewText := swiftui.Text("The quick brown fox jumps over the lazy dog")
	switch m.fontFamily.Get() {
	case 1:
		previewText = previewText.Font(swiftui.FontSystemDesign(size, swiftui.WeightRegular, swiftui.FontDesignMonospaced))
	case 2:
		previewText = previewText.Font(swiftui.FontSystemDesign(size, swiftui.WeightRegular, swiftui.FontDesignSerif))
	case 3:
		previewText = previewText.Font(swiftui.FontSystemDesign(size, swiftui.WeightRegular, swiftui.FontDesignRounded))
	default:
		previewText = previewText.Font(swiftui.SystemFont(size))
	}
	previewText = previewText.Opacity(max(m.opacity.Get(), 0.2))

	appearanceTab := swiftui.Form(
		swiftui.Section("Theme",
			swiftui.VStack(
				swiftui.Picker("Appearance", m.theme.Binding(),
					swiftui.Text("Light").Tag(0),
					swiftui.Text("Dark").Tag(1),
					swiftui.Text("Auto").Tag(2),
				).PickerStyle(swiftui.PickerStyleSegmented),
				swiftui.ColorPicker("Accent color", m.accentColor.Binding(), true),
				swiftui.Slider("Opacity", m.opacity.Binding(), 0.0, 1.0),
			),
		),
		swiftui.Section("Typography",
			swiftui.VStack(
				swiftui.Picker("Font family", m.fontFamily.Binding(),
					swiftui.Text("System").Tag(0),
					swiftui.Text("Monospaced").Tag(1),
					swiftui.Text("Serif").Tag(2),
					swiftui.Text("Rounded").Tag(3),
				),
				swiftui.Slider("Font size", m.fontSize.Binding(), 10, 32),
				previewText,
			),
		),
		swiftui.Section("Layout",
			swiftui.VStack(
				swiftui.Slider("Sidebar width", m.sidebarWidth.Binding(), 150, 400),
				swiftui.Toggle("Compact mode", m.compactMode.Binding()),
				swiftui.Stepper("Grid columns", m.gridColumns.Binding(), 1, 6),
			),
		),
	).TabItem("Appearance", "paintbrush")

	advancedTab := swiftui.Form(
		swiftui.Section("Performance",
			swiftui.VStack(
				swiftui.Toggle("Hardware acceleration", m.hwAccel.Binding()),
				swiftui.Slider("Cache size (MB)", m.cacheSize.Binding(), 64, 2048),
				swiftui.Toggle("Analytics", m.analytics.Binding()),
			),
		),
		swiftui.Section("Network",
			swiftui.VStack(
				swiftui.TextField("Proxy URL", m.proxyURL.Binding()),
				swiftui.Stepper("Timeout (seconds)", m.timeout.Binding(), 5, 120),
				swiftui.Picker("Protocol", m.protocol.Binding(),
					swiftui.Text("HTTP").Tag(0),
					swiftui.Text("HTTPS").Tag(1),
					swiftui.Text("SOCKS5").Tag(2),
				).PickerStyle(swiftui.PickerStyleSegmented),
			),
		),
		swiftui.Section("Debug",
			swiftui.VStack(
				swiftui.Toggle("Verbose logging", m.verboseLog.Binding()),
				swiftui.Toggle("Developer tools", m.devTools.Binding()),
				swiftui.Button("Reset All Settings", func() {
					m.showResetConfirm.Set(true)
				}).ConfirmationDialog("Are you sure you want to reset all settings?", m.showResetConfirm.Binding(),
					swiftui.VStack(
						swiftui.Button("Reset", func() {
							m.apply(m.defaults)
							m.accountNotice.Set("All settings reset to defaults.")
						}),
					),
				),
			),
		),
		swiftui.Section("Danger Zone",
			swiftui.VStack(
				swiftui.Button("Clear Cache", func() {
					m.showClearAlert.Set(true)
				}).Alert("Clear Cache", "This will remove all cached data.", m.showClearAlert.Binding()),
				swiftui.Button("Delete Account", func() {
					m.showDeleteConfirm.Set(true)
				}).ForegroundStyle(swiftui.ColorRGBA(1.0, 0.3, 0.3, 1.0)).
					ConfirmationDialog("This action cannot be undone. Delete your account?", m.showDeleteConfirm.Binding(),
						swiftui.VStack(
							swiftui.Button("Delete Account", m.deleteAccount),
						),
					),
			),
		),
	).TabItem("Advanced", "wrench.and.screwdriver")

	n := diffCount(m.capture(), m.saved.Get())
	statusText := swiftui.Textf("Settings modified: %d changes", n)
	if notice := m.accountNotice.Get(); notice != "" && n == 0 {
		statusText = swiftui.Text(notice)
	}
	statusBar := swiftui.HStack(
		statusText.
			Font(swiftui.FontCaption).
			ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Button("Revert", func() {
			m.apply(m.saved.Get())
			m.accountNotice.Set("")
		}).ButtonStyle(swiftui.ButtonStyleBordered).Disabled(n == 0),
		swiftui.Button("Save", func() {
			m.saved.Set(m.capture())
			m.accountNotice.Set("Settings saved.")
		}).ButtonStyle(swiftui.ButtonStyleBorderedProminent).Disabled(n == 0),
	).Padding(12)

	accent := m.accentColor.Get()
	root := swiftui.VStack(
		swiftui.TabView(generalTab, appearanceTab, advancedTab).FillSize(),
		swiftui.Divider(),
		statusBar,
	).Tint(swiftui.ColorRGBA(accent.Red, accent.Green, accent.Blue, accent.Alpha))

	switch m.theme.Get() {
	case 0:
		root = root.ColorScheme(swiftui.ColorSchemeLight)
	case 1:
		root = root.ColorScheme(swiftui.ColorSchemeDark)
	}
	return root
}

func main() {
	m := newSettingsModel(time.Now())
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Settings",
			Width:  settingsWidth,
			Height: settingsHeight,
			Render: func() swiftui.Viewable {
				return m.view()
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}
