//go:build darwin && arm64

package swiftui_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestToggleStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "toggle.png")
	runOnMain(t, func() error {
		on := ui.NewState(true)
		digests := make(map[string][32]byte)
		for _, tc := range []struct {
			name  string
			style ui.ToggleStyleKind
		}{
			{"automatic", ui.ToggleStyleAutomatic},
			{"switch", ui.ToggleStyleSwitch},
			{"checkbox", ui.ToggleStyleCheckbox},
			{"button", ui.ToggleStyleButton},
			{"fallback", ui.ToggleStyleKind(99)},
		} {
			view := ui.Toggle("Enabled", on.Binding()).ToggleStyle(tc.style)
			if err := ui.RenderPNG(path, view, 140, 44, 1); err != nil {
				return fmt.Errorf("ToggleStyle(%s): %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digests[tc.name] = sha256.Sum256(data)
		}
		if digests["automatic"] != digests["fallback"] {
			return fmt.Errorf("ToggleStyle fallback did not match automatic")
		}
		if digests["switch"] == digests["checkbox"] {
			return fmt.Errorf("ToggleStyle switch and checkbox rendered identically")
		}
		return nil
	})
}

func TestTextFieldStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "textfield.png")
	runOnMain(t, func() error {
		text := ui.NewState("hello")
		digests := make(map[string][32]byte)
		for _, tc := range []struct {
			name  string
			style ui.TextFieldStyleKind
		}{
			{"automatic", ui.TextFieldStyleAutomatic},
			{"plain", ui.TextFieldStylePlain},
			{"rounded", ui.TextFieldStyleRoundedBorder},
			{"square", ui.TextFieldStyleSquareBorder},
			{"fallback", ui.TextFieldStyleKind(99)},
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
			style ui.MenuButtonStyleKind
		}{
			{"automatic", ui.MenuButtonStyleAutomatic},
			{"borderless", ui.MenuButtonStyleBorderless},
			{"pulldown", ui.MenuButtonStyleBorderlessPullDown},
			{"fallback", ui.MenuButtonStyleKind(99)},
		} {
			view := ui.Text("Menu").MenuButtonStyle(tc.style)
			if err := ui.RenderPNG(path, view, 120, 40, 1); err != nil {
				return fmt.Errorf("MenuButtonStyle(%s): %w", tc.name, err)
			}
		}

		for _, tc := range []struct {
			name  string
			style ui.ProgressViewStyleKind
		}{
			{"automatic", ui.ProgressViewStyleAutomatic},
			{"circular", ui.ProgressViewStyleCircular},
			{"linear", ui.ProgressViewStyleLinear},
			{"fallback", ui.ProgressViewStyleKind(99)},
		} {
			view := ui.ProgressViewValue(0.5, 1.0).ProgressViewStyle(tc.style).FrameSize(100, 32)
			if err := ui.RenderPNG(path, view, 120, 44, 1); err != nil {
				return fmt.Errorf("ProgressViewStyle(%s): %w", tc.name, err)
			}
		}
		if err := ui.RenderPNG(path, ui.ProgressView().ProgressCircular().FrameSize(32, 32), 60, 44, 1); err != nil {
			return fmt.Errorf("ProgressCircular: %w", err)
		}

		sel := ui.NewState(0)
		picker := ui.Picker("Choice", sel.Binding(),
			ui.Text("One").Tag(0),
			ui.Text("Two").Tag(1),
		)
		for _, tc := range []struct {
			name  string
			style ui.PickerStyleKind
		}{
			{"automatic", ui.PickerStyleAutomatic},
			{"menu", ui.PickerStyleMenu},
			{"inline", ui.PickerStyleInline},
			{"radio", ui.PickerStyleRadioGroup},
			{"segmented", ui.PickerStyleSegmented},
			{"fallback", ui.PickerStyleKind(99)},
		} {
			if err := ui.RenderPNG(path, picker.PickerStyle(tc.style), 200, 60, 1); err != nil {
				return fmt.Errorf("PickerStyle(%s): %w", tc.name, err)
			}
		}
		if err := ui.RenderPNG(path, picker.PickerMenu(), 200, 44, 1); err != nil {
			return fmt.Errorf("PickerMenu: %w", err)
		}
		return nil
	})
}
