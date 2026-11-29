//go:build darwin && arm64

// Command password-generator demonstrates a password generator and strength
// analyzer built with pure-Go SwiftUI.
package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"

	"github.com/tmc/swiftui"
)

const (
	sepNone  = 0
	sepDash  = 1
	sepSpace = 2
	sepDot   = 3

	upperChars  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerChars  = "abcdefghijklmnopqrstuvwxyz"
	digitChars  = "0123456789"
	symbolChars = "!@#$%^&*()-_=+[]{}|;:',.<>?/`~"
)

type historyEntry struct {
	password string
	entropy  float64
}

func buildPool(upper, lower, digits, symbols bool, exclude string) []rune {
	var pool []rune
	if upper {
		pool = append(pool, []rune(upperChars)...)
	}
	if lower {
		pool = append(pool, []rune(lowerChars)...)
	}
	if digits {
		pool = append(pool, []rune(digitChars)...)
	}
	if symbols {
		pool = append(pool, []rune(symbolChars)...)
	}
	if exclude == "" {
		return pool
	}
	excl := make(map[rune]bool, len(exclude))
	for _, r := range exclude {
		excl[r] = true
	}
	filtered := pool[:0]
	for _, r := range pool {
		if !excl[r] {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func generate(length int, upper, lower, digits, symbols bool, exclude string, sepType, sepN int) string {
	pool := buildPool(upper, lower, digits, symbols, exclude)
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
	maxIdx := big.NewInt(int64(len(pool)))
	charCount := 0
	for range length {
		if sep != "" && charCount > 0 && charCount%sepN == 0 {
			b.WriteString(sep)
		}
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			panic(fmt.Errorf("crypto/rand: %w", err))
		}
		b.WriteRune(pool[n.Int64()])
		charCount++
	}
	return b.String()
}

func poolSize(upper, lower, digits, symbols bool, exclude string) int {
	n := len(buildPool(upper, lower, digits, symbols, exclude))
	if n < 1 {
		return 1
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

type generatorApp struct {
	password *swiftui.State[string]
	length   *swiftui.State[float64]
	upper    *swiftui.State[bool]
	lower    *swiftui.State[bool]
	digits   *swiftui.State[bool]
	symbols  *swiftui.State[bool]
	exclude  *swiftui.State[string]
	sepType  *swiftui.State[int]
	sepN     *swiftui.State[int]
	history  *swiftui.State[[]historyEntry]
}

func newGeneratorApp() *generatorApp {
	app := &generatorApp{
		password: swiftui.NewState(""),
		length:   swiftui.NewState(16.0),
		upper:    swiftui.NewState(true),
		lower:    swiftui.NewState(true),
		digits:   swiftui.NewState(true),
		symbols:  swiftui.NewState(true),
		exclude:  swiftui.NewState(""),
		sepType:  swiftui.NewState(sepNone),
		sepN:     swiftui.NewState(4),
		history:  swiftui.NewStateFunc([]historyEntry(nil), nil),
	}
	app.regen()
	return app
}

func (a *generatorApp) regen() {
	l := int(math.Round(a.length.Get()))
	pw := generate(l, a.upper.Get(), a.lower.Get(), a.digits.Get(), a.symbols.Get(), a.exclude.Get(), a.sepType.Get(), a.sepN.Get())
	a.password.Set(pw)
	ps := poolSize(a.upper.Get(), a.lower.Get(), a.digits.Get(), a.symbols.Get(), a.exclude.Get())
	ent := entropy(l, ps)
	a.history.Update(func(entries []historyEntry) []historyEntry {
		next := append([]historyEntry(nil), entries...)
		next = append(next, historyEntry{password: pw, entropy: ent})
		if len(next) > 5 {
			next = next[len(next)-5:]
		}
		return next
	})
}

func (a *generatorApp) render() swiftui.Viewable {
	l := int(math.Round(a.length.Get()))
	ps := poolSize(a.upper.Get(), a.lower.Get(), a.digits.Get(), a.symbols.Get(), a.exclude.Get())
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
			FrameHeight(8).
			FillWidth()
	}

	entries := a.history.Get()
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
				swiftui.CopyButton("Copy", e.password).ControlSize(swiftui.ControlSizeSmall),
				swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(dr, dg, db, 1.0)).FrameSize(8, 8),
			).Spacing(8)
		}
		histView = swiftui.List(rows...)
	}

	pw := a.password.Get()
	return swiftui.ScrollView(
		swiftui.VStack(
			swiftui.GroupBox("Generated Password",
				swiftui.VStack(
					swiftui.Text(pw).
						Font(swiftui.SystemFont(18)).
						FontWeight(swiftui.WeightMedium).
						Monospaced(true).
						FillWidth().
						Padding(8),
					swiftui.HStack(
						swiftui.Button("Regenerate", a.regen).
							ButtonStyle(swiftui.ButtonStyleBorderedProminent).
							ControlSize(swiftui.ControlSizeLarge).
							KeyboardShortcut(swiftui.KeyChar('r'), swiftui.ModifierCommand),
						swiftui.CopyButton("Copy", pw).
							ButtonStyle(swiftui.ButtonStyleBordered).
							ControlSize(swiftui.ControlSizeLarge),
						swiftui.Spacer(),
					).Spacing(12),
				).Spacing(10).Padding(8),
			).FillWidth(),

			swiftui.Form(
				swiftui.Section("Length",
					swiftui.HStack(
						swiftui.Slider("", a.length.Binding(), 8, 64),
						swiftui.Textf("%d", l).
							Font(swiftui.FontBody).
							FontWeight(swiftui.WeightSemibold).
							MonospacedDigit().
							Frame(swiftui.FrameOptions{Width: 30, Alignment: swiftui.AlignTrailing}),
					),
				),
				swiftui.Section("Character Types",
					swiftui.VStack(
						swiftui.Toggle("Uppercase (A-Z)", a.upper.Binding()),
						swiftui.Toggle("Lowercase (a-z)", a.lower.Binding()),
						swiftui.Toggle("Digits (0-9)", a.digits.Binding()),
						swiftui.Toggle("Symbols (!@#...)", a.symbols.Binding()),
					),
				),
				swiftui.Section("Exclusions",
					swiftui.TextField("Characters to exclude", a.exclude.Binding()),
				),
				swiftui.Section("Separator",
					swiftui.VStack(
						swiftui.Picker("Style", a.sepType.Binding(),
							swiftui.Text("None").Tag(sepNone),
							swiftui.Text("Dash").Tag(sepDash),
							swiftui.Text("Space").Tag(sepSpace),
							swiftui.Text("Dot").Tag(sepDot),
						).PickerStyle(swiftui.PickerStyleSegmented),
						swiftui.Stepper("Every N chars", a.sepN.Binding(), 3, 6),
					),
				),
			).FillWidth().FrameHeight(300),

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

			swiftui.GroupBox("History", histView.FillWidth().FrameHeight(150)).FillWidth(),
		).Spacing(16).Padding(20),
	)
}

func main() {
	app := newGeneratorApp()
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Password Generator",
			Width:  560,
			Height: 700,
			Render: app.render,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}
