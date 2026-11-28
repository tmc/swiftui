//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestLayoutExtrasFitting(t *testing.T) {
	redBox := ui.Rectangle().ForegroundStyle(ui.ColorRed)
	blueBox := ui.Rectangle().ForegroundStyle(ui.ColorBlue)

	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		cases := []struct {
			name string
			view ui.View
			prop ui.Size
			want ui.Size
		}{
			{
				name: "aspect-ratio-fit-2to1",
				view: redBox.AspectRatio(2, ui.ContentModeFit),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 100, Height: 50},
			},
			{
				name: "aspect-ratio-fill-2to1",
				view: redBox.AspectRatio(2, ui.ContentModeFill),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 200, Height: 100},
			},
			{
				name: "aspect-ratio-intrinsic",
				view: redBox.FrameSize(40, 20).AspectRatio(0, ui.ContentModeFit),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 40, Height: 20},
			},
			{
				name: "layout-priority",
				view: ui.Text("Priority").FrameSize(50, 20).LayoutPriority(2),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 50, Height: 20},
			},
			{
				name: "content-shape-rectangle",
				view: ui.Text("Hit").FrameSize(48, 22).ContentShapeRectangle(),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 48, Height: 22},
			},
			{
				name: "scale-effect-at",
				view: blueBox.FrameSize(40, 20).ScaleEffectAt(1.5, ui.UnitPoint{X: 0, Y: 0}),
				prop: ui.Size{Width: 100, Height: 100},
				want: ui.Size{Width: 40, Height: 20},
			},
		}

		for _, tc := range cases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return tc.view })
			if err != nil {
				return fmt.Errorf("%s: NewHostWithLib: %w", tc.name, err)
			}
			got, err := host.SizeThatFits(tc.prop)
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: SizeThatFits: %w", tc.name, err)
			}
			if closeErr != nil {
				return fmt.Errorf("%s: Close: %w", tc.name, closeErr)
			}
			if got != tc.want {
				return fmt.Errorf("%s: SizeThatFits = %v, want %v", tc.name, got, tc.want)
			}
		}

		badCases := []struct {
			name string
			view ui.View
		}{
			{"aspect-neg", redBox.AspectRatio(-1, ui.ContentModeFit)},
			{"aspect-nan", redBox.AspectRatio(math.NaN(), ui.ContentModeFit)},
			{"aspect-inf", redBox.AspectRatio(math.Inf(1), ui.ContentModeFit)},
			{"priority-nan", redBox.LayoutPriority(math.NaN())},
			{"priority-pos-inf", redBox.LayoutPriority(math.Inf(1))},
			{"priority-neg-inf", redBox.LayoutPriority(math.Inf(-1))},
			{"clip-neg", redBox.ClipRoundedRect(-4)},
			{"clip-nan", redBox.ClipRoundedRect(math.NaN())},
			{"scale-nan", redBox.ScaleEffectAt(math.NaN(), ui.UnitPoint{X: 0.5, Y: 0.5})},
			{"scale-inf", redBox.ScaleEffectAt(math.Inf(1), ui.UnitPoint{X: 0.5, Y: 0.5})},
			{"scale-bad-anchor", redBox.ScaleEffectAt(1.5, ui.UnitPoint{X: math.NaN(), Y: 0.5})},
		}
		for _, bc := range badCases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return bc.view })
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("%s: expected error", bc.name)
			}
		}
		return nil
	})
}

func TestMaskAndClipRoundedRectRender(t *testing.T) {
	dir := t.TempDir()
	redBox := ui.Rectangle().ForegroundStyle(ui.ColorRed)
	blueBox := ui.Rectangle().ForegroundStyle(ui.ColorBlue)
	greenBox := ui.Rectangle().ForegroundStyle(ui.ColorGreen)

	runOnMain(t, func() error {
		clipPath := filepath.Join(dir, "clip.png")
		if err := ui.RenderPNG(clipPath, redBox.ClipRoundedRect(12), 40, 40, 1); err != nil {
			return fmt.Errorf("ClipRoundedRect render: %w", err)
		}
		data, err := os.ReadFile(clipPath)
		if err != nil {
			return err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		r, g, b, centerA := img.At(20, 20).RGBA()
		_, _, _, cornerA := img.At(0, 0).RGBA()
		if centerA == 0 || r <= g || r <= b {
			return fmt.Errorf("ClipRoundedRect: expected red center pixel, got rgba=(%d,%d,%d,%d)", r, g, b, centerA)
		}
		if cornerA != 0 {
			return fmt.Errorf("ClipRoundedRect: expected transparent corner pixel, got alpha=%d", cornerA)
		}

		maskPath := filepath.Join(dir, "mask.png")
		if err := ui.RenderPNG(maskPath, blueBox.Mask(ui.Circle()), 40, 40, 1); err != nil {
			return fmt.Errorf("Mask render: %w", err)
		}
		maskData, err := os.ReadFile(maskPath)
		if err != nil {
			return err
		}
		maskImg, err := png.Decode(bytes.NewReader(maskData))
		if err != nil {
			return err
		}
		mr, mg, mb, mCenterA := maskImg.At(20, 20).RGBA()
		_, _, _, mCornerA := maskImg.At(0, 0).RGBA()
		if mCenterA == 0 || mb <= mr || mb <= mg {
			return fmt.Errorf("Mask: expected blue center pixel, got rgba=(%d,%d,%d,%d)", mr, mg, mb, mCenterA)
		}
		if mCornerA != 0 {
			return fmt.Errorf("Mask: expected transparent corner pixel, got alpha=%d", mCornerA)
		}

		scalePath := filepath.Join(dir, "scale.png")
		if err := ui.RenderPNG(scalePath, greenBox.FrameSize(20, 20).ScaleEffectAt(0.5, ui.UnitPoint{X: 0, Y: 0}), 40, 40, 1); err != nil {
			return fmt.Errorf("ScaleEffectAt render: %w", err)
		}
		return nil
	})
}
