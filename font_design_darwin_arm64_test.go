//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestFontDesign(t *testing.T) {
	designs := []struct {
		design ui.FontDesign
		want   string
	}{
		{ui.FontDesignDefault, "default"},
		{ui.FontDesignSerif, "serif"},
		{ui.FontDesignRounded, "rounded"},
		{ui.FontDesignMonospaced, "monospaced"},
	}
	for _, tc := range designs {
		if got := tc.design.String(); got != tc.want {
			t.Fatalf("FontDesign(%d).String() = %q, want %q", tc.design, got, tc.want)
		}
	}

	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		measure := func(font ui.Font) (ui.Size, error) {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				return ui.Text("Typography").Font(font)
			})
			if err != nil {
				return ui.Size{}, err
			}
			size, err := host.SizeThatFits(ui.Size{Width: 400, Height: 120})
			closeErr := host.Close()
			if err != nil {
				return ui.Size{}, err
			}
			return size, closeErr
		}

		for _, tc := range designs {
			s, err := measure(ui.FontSystemDesign(16, ui.WeightMedium, tc.design))
			if err != nil {
				return fmt.Errorf("design %s: %w", tc.want, err)
			}
			if s.Width <= 0 || s.Height <= 0 {
				return fmt.Errorf("design %s: empty size %v", tc.want, s)
			}
			t.Logf("design=%s %.2fx%.2f", tc.want, s.Width, s.Height)
		}
		if _, err := measure(ui.FontSystemDesign(16, ui.WeightRegular, ui.FontDesign(99))); err != nil {
			return fmt.Errorf("fallback design: %w", err)
		}

		small, err := measure(ui.FontSystemDesign(12, ui.WeightRegular, ui.FontDesignMonospaced))
		if err != nil {
			return err
		}
		large, err := measure(ui.FontSystemDesign(32, ui.WeightBold, ui.FontDesignMonospaced))
		if err != nil {
			return err
		}
		if large.Height <= small.Height || large.Width <= small.Width {
			return fmt.Errorf("32pt (%v) did not exceed 12pt (%v)", large, small)
		}

		for _, badSize := range []float64{0, -10, math.NaN(), math.Inf(1)} {
			if _, err := measure(ui.FontSystemDesign(badSize, ui.WeightRegular, ui.FontDesignDefault)); err == nil {
				return fmt.Errorf("expected error for size %v", badSize)
			}
		}
		return nil
	})
}

func TestCustomFont(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		measure := func(font ui.Font) (ui.Size, error) {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				return ui.Text("Hello Font").Font(font)
			})
			if err != nil {
				return ui.Size{}, err
			}
			size, err := host.SizeThatFits(ui.Size{Width: 400, Height: 120})
			closeErr := host.Close()
			if err != nil {
				return ui.Size{}, err
			}
			return size, closeErr
		}

		small, err := measure(ui.CustomFont("Helvetica", 12))
		if err != nil {
			return err
		}
		large, err := measure(ui.CustomFont("Helvetica", 28))
		if err != nil {
			return err
		}
		if large.Height <= small.Height || large.Width <= small.Width {
			return fmt.Errorf("28pt (%v) did not exceed 12pt (%v)", large, small)
		}
		menlo, err := measure(ui.CustomFont("Menlo", 14))
		if err != nil {
			return err
		}
		t.Logf("helvetica-12=%.2fx%.2f helvetica-28=%.2fx%.2f menlo-14=%.2fx%.2f",
			small.Width, small.Height, large.Width, large.Height, menlo.Width, menlo.Height)

		for _, tc := range []struct {
			name string
			size float64
		}{
			{"", 14},
			{"Helvetica", 0},
			{"Helvetica", -4},
			{"Helvetica", math.NaN()},
			{"Helvetica", math.Inf(1)},
		} {
			if _, err := measure(ui.CustomFont(tc.name, tc.size)); err == nil {
				return fmt.Errorf("expected error for CustomFont(%q, %v)", tc.name, tc.size)
			}
		}
		return nil
	})
}
