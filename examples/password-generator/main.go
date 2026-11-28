//go:build darwin && arm64

// Command password-generator demonstrates a password generator and strength
// analyzer built with pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strings"
	"sync"

	"github.com/tmc/swiftui"
)

const (
	sepNone  = 0
	sepDash  = 1
	sepSpace = 2
	sepDot   = 3
)

type historyEntry struct {
	password string
	entropy  float64
}

var (
	historyMu      sync.Mutex
	historyEntries []historyEntry
)

func addHistory(pw string, ent float64) {
	historyMu.Lock()
	defer historyMu.Unlock()
	historyEntries = append(historyEntries, historyEntry{pw, ent})
	if len(historyEntries) > 5 {
		historyEntries = historyEntries[len(historyEntries)-5:]
	}
}

func getHistory() []historyEntry {
	historyMu.Lock()
	defer historyMu.Unlock()
	out := make([]historyEntry, len(historyEntries))
	copy(out, historyEntries)
	return out
}

func generate(length int, upper, lower, digits, symbols bool, exclude string, sepType, sepN int) string {
	var pool []rune
	if upper {
		pool = append(pool, []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")...)
	}
	if lower {
		pool = append(pool, []rune("abcdefghijklmnopqrstuvwxyz")...)
	}
	if digits {
		pool = append(pool, []rune("0123456789")...)
	}
	if symbols {
		pool = append(pool, []rune("!@#$%^&*()-_=+[]{}|;:',.<>?/`~")...)
	}
	if exclude != "" {
		excl := map[rune]bool{}
		for _, r := range exclude {
			excl[r] = true
		}
		var filtered []rune
		for _, r := range pool {
			if !excl[r] {
				filtered = append(filtered, r)
			}
		}
		pool = filtered
	}
	if len(pool) == 0 {
		return "(no characters available)"
	}
	var b strings.Builder
	sep := ""
	switch sepType {
	case sepDash:
		sep = "-"
	case sepSpace:
		sep = " "
	case sepDot:
		sep = "."
	}
	charCount := 0
	for range length {
		if sep != "" && charCount > 0 && charCount%sepN == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(pool[rand.IntN(len(pool))])
		charCount++
	}
	return b.String()
}

func poolSize(upper, lower, digits, symbols bool, exclude string) int {
	n := 0
	if upper {
		n += 26
	}
	if lower {
		n += 26
	}
	if digits {
		n += 10
	}
	if symbols {
		n += 29
	}
	for range exclude {
		n--
	}
	if n < 1 {
		n = 1
	}
	return n
}

func entropy(length, pool int) float64 {
	if pool <= 1 {
		return 0
	}
	return float64(length) * math.Log2(float64(pool))
}

func strengthLevel(bits float64) int {
	switch {
	case bits >= 80:
		return 3
	case bits >= 60:
		return 2
	case bits >= 40:
		return 1
	default:
		return 0
	}
}

func strengthLabel(level int) string {
	switch level {
	case 3:
		return "Excellent"
	case 2:
		return "Strong"
	case 1:
		return "Fair"
	default:
		return "Weak"
	}
}

func strengthColor(level int) (r, g, b float64) {
	switch level {
	case 3:
		return 0.2, 0.8, 0.3
	case 2:
		return 0.9, 0.85, 0.1
	case 1:
		return 1.0, 0.6, 0.1
	default:
		return 0.9, 0.2, 0.2
	}
}

func crackTime(bits float64) string {
	if bits <= 0 {
		return "instant"
	}
	secs := math.Pow(2, bits) / 1e10
	switch {
	case secs < 1:
		return "instant"
	case secs < 60:
		return fmt.Sprintf("~%.0f seconds", secs)
	case secs < 3600:
		return fmt.Sprintf("~%.0f minutes", secs/60)
	case secs < 86400:
		return fmt.Sprintf("~%.0f hours", secs/3600)
	case secs < 86400*365:
		return fmt.Sprintf("~%.0f days", secs/86400)
	case secs < 86400*365*1e3:
		return fmt.Sprintf("~%.0f years", secs/(86400*365))
	case secs < 86400*365*1e6:
		return fmt.Sprintf("~%.0fK years", secs/(86400*365*1e3))
	case secs < 86400*365*1e9:
		return fmt.Sprintf("~%.0fM years", secs/(86400*365*1e6))
	default:
		return fmt.Sprintf("~%.0fB years", secs/(86400*365*1e9))
	}
}

func main() {
	password := swiftui.NewState("")
	copyLabel := swiftui.NewState("")
	length := swiftui.NewState(16.0)
	upper := swiftui.NewState(true)
	lower := swiftui.NewState(true)
	digits := swiftui.NewState(true)
	symbols := swiftui.NewState(true)
	exclude := swiftui.NewState("")
	sepType := swiftui.NewState(sepNone)
	sepN := swiftui.NewState(4)

	regen := func() {
		l := int(math.Round(length.Get()))
		pw := generate(l, upper.Get(), lower.Get(), digits.Get(), symbols.Get(), exclude.Get(), sepType.Get(), sepN.Get())
		password.Set(pw)
		ps := poolSize(upper.Get(), lower.Get(), digits.Get(), symbols.Get(), exclude.Get())
		addHistory(pw, entropy(l, ps))
		copyLabel.Set("")
	}
	regen()

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Password Generator",
			Width:  560,
			Height: 700,
			Render: func() swiftui.Viewable {
				l := int(math.Round(length.Get()))
				ps := poolSize(upper.Get(), lower.Get(), digits.Get(), symbols.Get(), exclude.Get())
				bits := entropy(l, ps)
				level := strengthLevel(bits)
				cr, cg, cb := strengthColor(level)

				bars := make([]swiftui.Viewable, 4)
				for i := range 4 {
					c := swiftui.ColorRGBA(0.7, 0.7, 0.7, 0.3)
					if i <= level {
						c = swiftui.ColorRGBA(cr, cg, cb, 1.0)
					}
					bars[i] = swiftui.RoundedRectangle(3).
						ForegroundStyle(c).
						FrameSize(112, 8).
						FillWidth()
				}

				entries := getHistory()
				var histView swiftui.View
				if len(entries) == 0 {
					histView = swiftui.Text("No passwords generated yet.").
						ForegroundStyleNamed("secondary").
						Font(swiftui.FontCaption)
				} else {
					rows := make([]swiftui.Viewable, len(entries))
					for i, e := range entries {
						display := e.password
						if len(display) > 24 {
							display = display[:24] + "..."
						}
						dr, dg, db := strengthColor(strengthLevel(e.entropy))
						rows[i] = swiftui.HStack(
							swiftui.Text(display).Font(swiftui.SystemFont(12)).Monospaced(true),
							swiftui.Spacer(),
							swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(dr, dg, db, 1.0)).FrameSize(8, 8),
						)
					}
					histView = swiftui.List(rows...)
				}

				return swiftui.ScrollView(
					swiftui.VStack(
						swiftui.GroupBox("Generated Password",
							swiftui.VStack(
								swiftui.Text(password.Get()).
									Font(swiftui.SystemFont(18)).
									FontWeight(swiftui.WeightMedium).
									Monospaced(true).
									FillWidth().
									Padding(8),
								swiftui.SecureField("Password", password.Binding()),
								swiftui.HStack(
									swiftui.Button("Regenerate", regen).
										ButtonStyle(swiftui.ButtonStyleBorderedProminent).
										ControlSize(swiftui.ControlSizeLarge),
									swiftui.Button("Copy", func() {
										copyLabel.Set("Copied!")
									}).ButtonStyle(swiftui.ButtonStyleBordered).
										ControlSize(swiftui.ControlSizeLarge),
									swiftui.Text(copyLabel.Get()).
										ForegroundStyle(swiftui.ColorRGBA(0.2, 0.8, 0.3, 1.0)).
										Font(swiftui.FontCaption),
									swiftui.Spacer(),
								).Spacing(12),
							).Spacing(10).Padding(8),
						).FillWidth(),

						swiftui.Form(
							swiftui.Section("Length",
								swiftui.HStack(
									swiftui.Slider("", length.Binding(), 8, 64),
									swiftui.Textf("%d", l).
										Font(swiftui.FontBody).
										FontWeight(swiftui.WeightSemibold).
										MonospacedDigit().
										Frame(swiftui.FrameOptions{Width: 30, Alignment: swiftui.AlignTrailing}),
								),
							),
							swiftui.Section("Character Types",
								swiftui.VStack(
									swiftui.Toggle("Uppercase (A-Z)", upper.Binding()),
									swiftui.Toggle("Lowercase (a-z)", lower.Binding()),
									swiftui.Toggle("Digits (0-9)", digits.Binding()),
									swiftui.Toggle("Symbols (!@#...)", symbols.Binding()),
								),
							),
							swiftui.Section("Exclusions",
								swiftui.TextField("Characters to exclude", exclude.Binding()),
							),
							swiftui.Section("Separator",
								swiftui.VStack(
									swiftui.Picker("Style", sepType.Binding(),
										swiftui.Text("None").Tag(sepNone),
										swiftui.Text("Dash").Tag(sepDash),
										swiftui.Text("Space").Tag(sepSpace),
										swiftui.Text("Dot").Tag(sepDot),
									).PickerStyle(swiftui.PickerStyleSegmented),
									swiftui.Stepper("Every N chars", sepN.Binding(), 3, 6),
								),
							),
						).FrameSize(500, 300),

						swiftui.GroupBox("Strength",
							swiftui.VStack(
								swiftui.HStack(bars...).Spacing(4),
								swiftui.HStack(
									swiftui.Text(strengthLabel(level)).
										Font(swiftui.FontBody).
										FontWeight(swiftui.WeightSemibold).
										ForegroundStyle(swiftui.ColorRGBA(cr, cg, cb, 1.0)),
									swiftui.Spacer(),
									swiftui.Textf("%.0f bits", bits).
										Font(swiftui.FontCaption).
										ForegroundStyleNamed("secondary"),
								),
								swiftui.HStack(
									swiftui.Text("Time to crack:").
										Font(swiftui.FontCaption).
										ForegroundStyleNamed("secondary"),
									swiftui.Spacer(),
									swiftui.Text(crackTime(bits)).
										Font(swiftui.FontCaption).
										FontWeight(swiftui.WeightMedium),
								),
							).Spacing(8).Padding(8),
						).FillWidth(),

						swiftui.GroupBox("History", histView.FrameSize(500, 150)).FillWidth(),
					).Spacing(16).Padding(20),
				)
			},
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}
