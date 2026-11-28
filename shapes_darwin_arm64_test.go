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

func TestShapesRender(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		cases := []struct {
			name        string
			view        ui.View
			cornerClear bool
		}{
			{"rectangle", ui.Rectangle().ForegroundStyle(ui.ColorRed), false},
			{"capsule", ui.Capsule().ForegroundStyle(ui.ColorRed), true},
			{"ellipse", ui.Ellipse().ForegroundStyle(ui.ColorRed), true},
		}

		for _, tc := range cases {
			path := filepath.Join(dir, tc.name+".png")
			if err := ui.RenderPNG(path, tc.view, 60, 30, 1); err != nil {
				return fmt.Errorf("%s: RenderPNG: %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			w, h := img.Bounds().Dx(), img.Bounds().Dy()
			r, g, b, centerA := img.At(w/2, h/2).RGBA()
			_, _, _, cornerA := img.At(0, 0).RGBA()
			if centerA == 0 || r <= g || r <= b {
				return fmt.Errorf("%s: expected red center pixel, got rgba=(%d,%d,%d,%d)", tc.name, r, g, b, centerA)
			}
			if (cornerA == 0) != tc.cornerClear {
				return fmt.Errorf("%s: corner alpha=%d, want clear=%v", tc.name, cornerA, tc.cornerClear)
			}
		}
		return nil
	})
}

func TestShapeStrokeStyle(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		cases := []struct {
			name string
			view ui.View
		}{
			{
				name: "rect-solid",
				view: ui.Rectangle().StrokeStyle(ui.StrokeOptions{LineWidth: 4}).ForegroundStyle(ui.ColorRed),
			},
			{
				name: "capsule-dashed",
				view: ui.Capsule().StrokeStyle(ui.StrokeOptions{
					LineWidth:  3,
					LineCap:    ui.LineCapRound,
					LineJoin:   ui.LineJoinRound,
					MiterLimit: 8,
					Dash:       []float64{6, 4},
				}).ForegroundStyle(ui.ColorBlue),
			},
			{
				name: "ellipse-defaults",
				view: ui.Ellipse().StrokeStyle(ui.StrokeOptions{}).ForegroundStyle(ui.ColorGreen),
			},
			{
				name: "circle-strokestyle",
				view: ui.Circle().StrokeStyle(ui.StrokeOptions{LineWidth: 3}).ForegroundStyle(ui.ColorRed),
			},
			{
				name: "rounded-rect-strokestyle",
				view: ui.RoundedRectangle(8).StrokeStyle(ui.StrokeOptions{LineWidth: 3}).ForegroundStyle(ui.ColorBlue),
			},
		}

		for _, tc := range cases {
			path := filepath.Join(dir, tc.name+".png")
			if err := ui.RenderPNG(path, tc.view, 60, 40, 1); err != nil {
				return fmt.Errorf("%s: RenderPNG: %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			w, h := img.Bounds().Dx(), img.Bounds().Dy()
			// Interior center of a stroked shape should be transparent.
			_, _, _, centerA := img.At(w/2, h/2).RGBA()
			if centerA != 0 {
				return fmt.Errorf("%s: expected transparent center for stroked shape, got alpha=%d", tc.name, centerA)
			}
			// At least some pixels should be drawn along the border.
			nonZero := 0
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
						nonZero++
					}
				}
			}
			if nonZero == 0 {
				return fmt.Errorf("%s: rendered image has no visible stroke pixels", tc.name)
			}
		}

		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		var zeroShape ui.ShapeView
		badCases := []struct {
			name string
			view ui.View
		}{
			{"zero-shape", zeroShape.StrokeStyle(ui.StrokeOptions{LineWidth: 2})},
			{"zero-shape-stroke", zeroShape.Stroke(ui.ColorRed, 2)},
			{"zero-shape-strokeborder", zeroShape.StrokeBorder(2)},
			{"neg-width", ui.Rectangle().StrokeStyle(ui.StrokeOptions{LineWidth: -1})},
			{"nan-width", ui.Rectangle().StrokeStyle(ui.StrokeOptions{LineWidth: math.NaN()})},
			{"neg-miter", ui.Rectangle().StrokeStyle(ui.StrokeOptions{MiterLimit: -1})},
			{"bad-cap", ui.Rectangle().StrokeStyle(ui.StrokeOptions{LineCap: ui.LineCap(99)})},
			{"bad-join", ui.Rectangle().StrokeStyle(ui.StrokeOptions{LineJoin: ui.LineJoin(-1)})},
			{"neg-dash", ui.Rectangle().StrokeStyle(ui.StrokeOptions{Dash: []float64{4, -2}})},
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
