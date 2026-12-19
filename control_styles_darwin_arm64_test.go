//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestToggleStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "toggle.png")
	runOnMain(t, func() error {
		on := ui.NewState(true)
		// Warm up the renderer before comparing adjacent captures.
		for range 2 {
			view := ui.Toggle("Enabled", on.Binding()).ToggleStyle(ui.ToggleStyleAutomatic)
			if err := ui.RenderPNG(path, view, 140, 44, 1); err != nil {
				return err
			}
		}
		renders := make(map[string]image.Image)
		for _, tc := range []struct {
			name   string
			style  ui.ToggleStyle
			symbol string
		}{
			{"automatic", ui.ToggleStyleAutomatic, ""},
			{"fallback", ui.ToggleStyle(99), ""},
			{"switch", ui.ToggleStyleSwitch, "$s7SwiftUI17SwitchToggleStyleV"},
			{"checkbox", ui.ToggleStyleCheckbox, "$s7SwiftUI19CheckboxToggleStyleV"},
			{"button", ui.ToggleStyleButton, ""},
		} {
			// Distinct renders alone cannot detect a reversal of the styles.
			if tc.symbol != "" && ui.ToggleStyleSymbol(tc.style) != tc.symbol {
				return fmt.Errorf("ToggleStyle(%s) resolved to %s, want %s", tc.name, ui.ToggleStyleSymbol(tc.style), tc.symbol)
			}
			view := ui.Toggle("Enabled", on.Binding()).ToggleStyle(tc.style)
			if err := ui.RenderPNG(path, view, 140, 44, 1); err != nil {
				return fmt.Errorf("ToggleStyle(%s): %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			renders[tc.name] = img
		}
		if !sameToggleRender(renders["automatic"], renders["fallback"]) {
			return fmt.Errorf("ToggleStyle fallback did not match automatic")
		}
		if sameToggleRender(renders["switch"], renders["checkbox"]) {
			return fmt.Errorf("ToggleStyle switch and checkbox rendered identically")
		}
		return nil
	})
}

// On macOS 27 identical automatic draws can differ by one green level at
// (6,12). Allow a total RGB difference of one across the entire image.
func sameToggleRender(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	delta := 0
	bounds := a.Bounds()
	for row := bounds.Min.Y; row < bounds.Max.Y; row++ {
		for col := bounds.Min.X; col < bounds.Max.X; col++ {
			x := color.NRGBAModel.Convert(a.At(col, row)).(color.NRGBA)
			y := color.NRGBAModel.Convert(b.At(col, row)).(color.NRGBA)
			delta += int(max(x.R, y.R)-min(x.R, y.R)) + int(max(x.G, y.G)-min(x.G, y.G)) + int(max(x.B, y.B)-min(x.B, y.B))
			if x.A != y.A || delta > 1 {
				return false
			}
		}
	}
	return true
}

func TestTextFieldStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "textfield.png")
	runOnMain(t, func() error {
		text := ui.NewState("hello")
		digests := make(map[string][32]byte)
		for _, tc := range []struct {
			name  string
			style ui.TextFieldStyle
		}{
			{"automatic", ui.TextFieldStyleAutomatic},
			{"plain", ui.TextFieldStylePlain},
			{"rounded", ui.TextFieldStyleRoundedBorder},
			{"square", ui.TextFieldStyleSquareBorder},
			{"fallback", ui.TextFieldStyle(99)},
		} {
			view := ui.TextField("Name", text.Binding()).TextFieldStyle(tc.style).FrameSize(160, 32)
			if err := ui.RenderPNG(path, view, 180, 44, 1); err != nil {
				return fmt.Errorf("TextFieldStyle(%s): %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digests[tc.name] = sha256.Sum256(data)
		}
		if digests["automatic"] != digests["fallback"] {
			return fmt.Errorf("TextFieldStyle fallback did not match automatic")
		}
		if digests["plain"] == digests["rounded"] {
			return fmt.Errorf("TextFieldStyle plain and rounded rendered identically")
		}
		return nil
	})
}

func TestControlStyles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control_styles.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name  string
			style ui.MenuButtonStyle
		}{
			{"automatic", ui.MenuButtonStyleAutomatic},
			{"borderless", ui.MenuButtonStyleBorderless},
			{"pulldown", ui.MenuButtonStyleBorderlessPullDown},
			{"fallback", ui.MenuButtonStyle(99)},
		} {
			view := ui.Text("Menu").MenuButtonStyle(tc.style)
			if err := ui.RenderPNG(path, view, 120, 40, 1); err != nil {
				return fmt.Errorf("MenuButtonStyle(%s): %w", tc.name, err)
			}
		}

		for _, tc := range []struct {
			name  string
			style ui.ProgressViewStyle
		}{
			{"automatic", ui.ProgressViewStyleAutomatic},
			{"circular", ui.ProgressViewStyleCircular},
			{"linear", ui.ProgressViewStyleLinear},
			{"fallback", ui.ProgressViewStyle(99)},
		} {
			view := ui.ProgressViewValue(0.5, 1.0).ProgressViewStyle(tc.style).FrameSize(100, 32)
			if err := ui.RenderPNG(path, view, 120, 44, 1); err != nil {
				return fmt.Errorf("ProgressViewStyle(%s): %w", tc.name, err)
			}
		}
		if err := ui.RenderPNG(path, ui.ProgressView().ProgressViewStyle(ui.ProgressViewStyleCircular).FrameSize(32, 32), 60, 44, 1); err != nil {
			return fmt.Errorf("ProgressViewStyleCircular: %w", err)
		}

		sel := ui.NewState(0)
		picker := ui.Picker("Choice", sel.Binding(),
			ui.Text("One").Tag(0),
			ui.Text("Two").Tag(1),
		)
		for _, tc := range []struct {
			name  string
			style ui.PickerStyle
		}{
			{"automatic", ui.PickerStyleAutomatic},
			{"menu", ui.PickerStyleMenu},
			{"inline", ui.PickerStyleInline},
			{"radio", ui.PickerStyleRadioGroup},
			{"segmented", ui.PickerStyleSegmented},
			{"fallback", ui.PickerStyle(99)},
		} {
			if err := ui.RenderPNG(path, picker.PickerStyle(tc.style), 200, 60, 1); err != nil {
				return fmt.Errorf("PickerStyle(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}
