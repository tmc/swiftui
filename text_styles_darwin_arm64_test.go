//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestNativeStylesAndCircle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "case.png")
	runOnMain(t, func() error {
		digests := make(map[string][32]byte)
		render := func(label string, view ui.View) error {
			if err := ui.RenderPNG(path, view, 110, 44, 1); err != nil {
				return fmt.Errorf("%s: %w", label, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digests[label] = sha256.Sum256(data)
			t.Logf("%s %x", label, digests[label])
			return nil
		}
		text := ui.Text("Weight").Font(ui.FontTitle)
		for _, c := range []struct {
			name   string
			weight ui.Weight
		}{
			{"ultralight", ui.WeightUltraLight}, {"thin", ui.WeightThin},
			{"light", ui.WeightLight}, {"regular", ui.WeightRegular}, {"medium", ui.WeightMedium},
			{"semibold", ui.WeightSemibold}, {"bold", ui.WeightBold}, {"heavy", ui.WeightHeavy},
			{"black", ui.WeightBlack}, {"fallback", ui.Weight(-1)},
		} {
			if err := render("weight-"+c.name, text.FontWeight(c.weight)); err != nil {
				return err
			}
		}
		for _, c := range []struct {
			name string
			size float64
		}{{"system-24", 24}, {"system-36", 36}} {
			if err := render(c.name, ui.Text("101").Font(ui.SystemFont(c.size)).MonospacedDigit()); err != nil {
				return err
			}
		}
		if digests["system-24"] == digests["system-36"] {
			return fmt.Errorf("size did not affect the system font")
		}
		button := ui.Button("Action", nil)
		for _, c := range []struct {
			name  string
			style ui.ButtonStyleKind
		}{
			{"automatic", ui.ButtonStyleAutomatic}, {"bordered", ui.ButtonStyleBordered},
			{"prominent", ui.ButtonStyleBorderedProminent}, {"borderless", ui.ButtonStyleBorderless},
			{"plain", ui.ButtonStylePlain}, {"fallback", ui.ButtonStyleKind(99)},
		} {
			if err := render("button-"+c.name, button.ButtonStyle(c.style)); err != nil {
				return err
			}
		}
		label := ui.Text("Background").FrameSize(84, 34)
		for _, c := range []struct {
			name  string
			style ui.BackgroundStyle
		}{
			{"system", ui.BackgroundSystem},
			{"regularMaterial", ui.BackgroundRegularMaterial},
			{"thinMaterial", ui.BackgroundThinMaterial},
			{"ultraThinMaterial", ui.BackgroundUltraThinMaterial},
			{"thickMaterial", ui.BackgroundThickMaterial},
			{"bar", ui.BackgroundBar},
			{"separator", ui.BackgroundSeparator},
			{"windowBackground", ui.BackgroundWindow},
			{"controlBackground", ui.BackgroundControl},
			{"textBackground", ui.BackgroundText},
			{"fallback", ui.BackgroundStyle(99)},
		} {
			if err := render("background-"+c.name, label.BackgroundStyle(c.style)); err != nil {
				return err
			}
		}
		if digests["weight-regular"] != digests["weight-fallback"] || digests["weight-thin"] == digests["weight-black"] {
			return fmt.Errorf("font weights failed default or visual distinction")
		}
		if digests["button-automatic"] != digests["button-fallback"] || digests["button-prominent"] == digests["button-plain"] {
			return fmt.Errorf("button styles failed default or visual distinction")
		}
		if digests["background-system"] != digests["background-fallback"] ||
			digests["background-separator"] == digests["background-textBackground"] {
			return fmt.Errorf("native AppKit background styles did not resolve as expected")
		}
		if err := render("circle", ui.Circle().ForegroundStyle(ui.ColorRed).FrameSize(30, 30)); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		image, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		red, green, blue, center := image.At(15, 15).RGBA()
		_, _, _, corner := image.At(0, 0).RGBA()
		if center == 0 || red <= green || red <= blue || corner != 0 {
			return fmt.Errorf("native circle lacks its center fill or has a painted corner")
		}
		return nil
	})
}
