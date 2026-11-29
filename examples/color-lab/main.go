//go:build darwin && arm64

// Command color-lab is an interactive color mixing and exploration tool.
package main

import (
	"fmt"
	"log"
	"math"

	"github.com/tmc/swiftui"
)

type savedColor struct {
	r, g, b float64
}

type colorLabApp struct {
	colorState *swiftui.State[swiftui.RGBA]
	palette    *swiftui.State[[]savedColor]
}

func newColorLabApp() *colorLabApp {
	return &colorLabApp{
		colorState: swiftui.NewState(swiftui.RGBA{Red: 0.2, Green: 0.5, Blue: 0.8, Alpha: 1.0}),
		palette:    swiftui.NewStateFunc([]savedColor(nil), nil),
	}
}

func (a *colorLabApp) channelBinding(get func(swiftui.RGBA) float64, set func(swiftui.RGBA, float64) swiftui.RGBA) swiftui.Binding[float64] {
	return swiftui.NewBinding(
		func() float64 { return get(a.colorState.Get()) },
		func(v float64) { a.colorState.Update(func(c swiftui.RGBA) swiftui.RGBA { return set(c, v) }) },
	)
}

func (a *colorLabApp) render() swiftui.Viewable {
	rBind := a.channelBinding(func(c swiftui.RGBA) float64 { return c.Red }, func(c swiftui.RGBA, v float64) swiftui.RGBA { c.Red = v; return c })
	gBind := a.channelBinding(func(c swiftui.RGBA) float64 { return c.Green }, func(c swiftui.RGBA, v float64) swiftui.RGBA { c.Green = v; return c })
	bBind := a.channelBinding(func(c swiftui.RGBA) float64 { return c.Blue }, func(c swiftui.RGBA, v float64) swiftui.RGBA { c.Blue = v; return c })
	aBind := a.channelBinding(func(c swiftui.RGBA) float64 { return c.Alpha }, func(c swiftui.RGBA, v float64) swiftui.RGBA { c.Alpha = v; return c })

	c := a.colorState.Get()
	r, g, b, alpha := c.Red, c.Green, c.Blue, c.Alpha
	items := a.palette.Get()

	var paletteView swiftui.View
	if len(items) == 0 {
		paletteView = swiftui.Text("No saved colors").ForegroundStyleNamed("secondary").Font(swiftui.FontCaption)
	} else {
		var views []swiftui.Viewable
		for _, sc := range items {
			views = append(views,
				swiftui.VStack(
					swiftui.RoundedRectangle(6).ForegroundStyle(swiftui.ColorRGBA(sc.r, sc.g, sc.b, 1)).FrameSize(32, 32),
					swiftui.Text(hexString(sc.r, sc.g, sc.b)).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
				),
			)
		}
		paletteView = swiftui.ScrollView(swiftui.HStack(views...).Spacing(6)).
			Axes(swiftui.AxisHorizontal).View
	}

	hex := hexString(r, g, b)
	cr, cg, cb := 0.9, 0.3, 0.2
	leftColumn := swiftui.VStack(
		swiftui.GroupBox("Color Mixer",
			swiftui.VStack(
				swiftui.Slider("Red", rBind, 0, 1),
				swiftui.Slider("Green", gBind, 0, 1),
				swiftui.Slider("Blue", bBind, 0, 1),
				swiftui.Slider("Alpha", aBind, 0, 1),
				swiftui.ColorPicker("Pick Color", a.colorState.Binding(), true),
			).Spacing(8).Padding(4),
		),
		swiftui.GroupBox("Preview",
			swiftui.VStack(
				swiftui.RoundedRectangle(16).
					ForegroundStyle(swiftui.ColorRGBA(r, g, b, alpha)).
					FrameSize(200, 200).
					Overlay(swiftui.RoundedRectangle(16).Stroke(swiftui.ColorRGBA(0.5, 0.5, 0.5, 0.3), 1)),
				swiftui.HStack(
					swiftui.Text(hex).
						Font(swiftui.SystemFont(16)).
						FontWeight(swiftui.WeightMedium).
						Monospaced(true).
						ForegroundStyleNamed("secondary"),
					swiftui.CopyButton("Copy Hex", hex).ControlSize(swiftui.ControlSizeSmall),
				).Spacing(8),
			).Spacing(8).Padding(4),
		),
	).Spacing(12).FillWidth()

	rightColumn := swiftui.VStack(
		swiftui.GroupBox("Related Colors",
			swiftui.VStack(
				colorRow("Complementary", []savedColor{{1 - r, 1 - g, 1 - b}}),
				colorRow("Analogous", analogous(r, g, b)),
				colorRow("Triadic", triadic(r, g, b)),
			).Spacing(10),
		),
		swiftui.GroupBox("Palette",
			swiftui.VStack(
				swiftui.Button("Save to Palette", func() {
					cur := a.colorState.Get()
					a.palette.Update(func(prev []savedColor) []savedColor {
						next := append([]savedColor(nil), prev...)
						return append(next, savedColor{cur.Red, cur.Green, cur.Blue})
					})
				}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
				paletteView,
			).Spacing(8).Padding(4),
		),
		swiftui.GroupBox("Contrast Checker",
			swiftui.VStack(
				contrastSample("On Color", r, g, b, contrastText(r, g, b), contrastText(r, g, b), contrastText(r, g, b)),
				contrastSample("On White", 1, 1, 1, r, g, b),
				contrastSample("On Black", 0, 0, 0, r, g, b),
			).Spacing(6),
		),
		swiftui.GroupBox("Blend Modes",
			swiftui.VStack(
				swiftui.HStack(
					blendSwatch("Current", r, g, b),
					blendSwatch("Compare", cr, cg, cb),
				).Spacing(8),
				swiftui.HStack(
					blendSwatch("Multiply", r*cr, g*cg, b*cb),
					blendSwatch("Screen", screen(r, cr), screen(g, cg), screen(b, cb)),
					blendSwatch("Overlay", overlay(r, cr), overlay(g, cg), overlay(b, cb)),
				).Spacing(8),
			).Spacing(6),
		),
	).Spacing(12).FillWidth()

	return swiftui.ScrollView(
		swiftui.HStack(leftColumn, rightColumn).Spacing(16).Padding(20),
	)
}

func main() {
	app := newColorLabApp()
	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Color Laboratory",
			Width:  800,
			Height: 600,
			Render: app.render,
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func hexString(r, g, b float64) string {
	return fmt.Sprintf("#%02X%02X%02X", clampByte(r), clampByte(g), clampByte(b))
}

func clampByte(v float64) uint8 {
	n := int(math.Round(v * 255))
	if n < 0 {
		return 0
	}
	if n > 255 {
		return 255
	}
	return uint8(n)
}

func luminance(r, g, b float64) float64 { return 0.299*r + 0.587*g + 0.114*b }

func contrastRatio(l1, l2 float64) float64 {
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func contrastLabel(fg, bg [3]float64) string {
	ratio := contrastRatio(luminance(fg[0], fg[1], fg[2]), luminance(bg[0], bg[1], bg[2]))
	if ratio >= 7 {
		return "AAA"
	}
	if ratio >= 4.5 {
		return "AA"
	}
	return "Fail"
}

func contrastText(r, g, b float64) float64 {
	if luminance(r, g, b) > 0.5 {
		return 0
	}
	return 1
}

func contrastSample(label string, bgR, bgG, bgB, fgR, fgG, fgB float64) swiftui.View {
	cl := contrastLabel([3]float64{fgR, fgG, fgB}, [3]float64{bgR, bgG, bgB})
	cr, cg, cb, ca := contrastColor(cl)
	return swiftui.HStack(
		swiftui.ZStack(
			swiftui.RoundedRectangle(6).ForegroundStyle(swiftui.ColorRGBA(bgR, bgG, bgB, 1)).FrameSize(80, 30),
			swiftui.Text("Aa").
				Font(swiftui.FontBody).
				FontWeight(swiftui.WeightBold).
				ForegroundStyle(swiftui.ColorRGBA(fgR, fgG, fgB, 1)),
		),
		swiftui.Textf("%s: %s", label, cl).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightBold).
			ForegroundStyle(swiftui.ColorRGBA(cr, cg, cb, ca)),
		swiftui.Spacer(),
	).View
}

func contrastColor(label string) (float64, float64, float64, float64) {
	switch label {
	case "AAA":
		return 0.2, 0.8, 0.3, 1
	case "AA":
		return 0.9, 0.7, 0.1, 1
	default:
		return 0.9, 0.3, 0.3, 1
	}
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	maxC := math.Max(r, math.Max(g, b))
	minC := math.Min(r, math.Min(g, b))
	l = (maxC + minC) / 2
	if maxC == minC {
		return 0, 0, l
	}
	d := maxC - minC
	if l > 0.5 {
		s = d / (2 - maxC - minC)
	} else {
		s = d / (maxC + minC)
	}
	switch maxC {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	case b:
		h = (r-g)/d + 4
	}
	h *= 60
	return
}

func hslToRGB(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l, l, l
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	h /= 360
	return hueToRGB(p, q, h+1.0/3.0), hueToRGB(p, q, h), hueToRGB(p, q, h-1.0/3.0)
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6.0:
		return p + (q-p)*6*t
	case t < 1.0/2.0:
		return q
	case t < 2.0/3.0:
		return p + (q-p)*(2.0/3.0-t)*6
	default:
		return p
	}
}

func analogous(r, g, b float64) []savedColor {
	h, s, l := rgbToHSL(r, g, b)
	r1, g1, b1 := hslToRGB(math.Mod(h+30+360, 360), s, l)
	r2, g2, b2 := hslToRGB(math.Mod(h-30+360, 360), s, l)
	return []savedColor{{r1, g1, b1}, {r2, g2, b2}}
}

func triadic(r, g, b float64) []savedColor {
	h, s, l := rgbToHSL(r, g, b)
	r1, g1, b1 := hslToRGB(math.Mod(h+120, 360), s, l)
	r2, g2, b2 := hslToRGB(math.Mod(h+240, 360), s, l)
	return []savedColor{{r1, g1, b1}, {r2, g2, b2}}
}

func colorRow(label string, colors []savedColor) swiftui.View {
	views := []swiftui.Viewable{
		swiftui.Text(label).
			Font(swiftui.FontCaption).
			FontWeight(swiftui.WeightMedium).
			Frame(swiftui.FrameOptions{Width: 100, Alignment: swiftui.AlignLeading}),
	}
	for _, c := range colors {
		views = append(views,
			swiftui.VStack(
				swiftui.Circle().ForegroundStyle(swiftui.ColorRGBA(c.r, c.g, c.b, 1)).FrameSize(28, 28),
				swiftui.Text(hexString(c.r, c.g, c.b)).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
			),
		)
	}
	return swiftui.HStack(views...).Spacing(8).View
}

func screen(a, b float64) float64 { return 1 - (1-a)*(1-b) }

func overlay(a, b float64) float64 {
	if a < 0.5 {
		return 2 * a * b
	}
	return 1 - 2*(1-a)*(1-b)
}

func blendSwatch(label string, r, g, b float64) swiftui.View {
	return swiftui.VStack(
		swiftui.RoundedRectangle(6).ForegroundStyle(swiftui.ColorRGBA(r, g, b, 1)).FrameSize(48, 32),
		swiftui.Text(label).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
	).View
}
