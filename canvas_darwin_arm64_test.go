//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func canvasPass() *ui.CanvasOps {
	p := ui.NewPath().Move(-4.2, 2.5).Line(22, 28).
		Quad(31.25, -9, 31, 12.125).Cubic(28, 42, -4, 18, 40, 36).CloseSubpath().
		Arc(48, 30, 10, -2.4, 0.7, false).
		Rect(50, -1, 12, 19).Ellipse(55, 29, 11, 40)
	return ui.NewCanvasOps().
		Clip(ui.NewPath().Rect(-2, -3, 74.5, 63)).
		Translate(4, 6).Scale(1.06, 0.92).Rotate(-0.04).
		Opacity(0.625).
		Fill(p, ui.RGBA{Red: 0.8, Green: 0.15, Blue: 0.2, Alpha: 0.45}).
		Stroke(p, ui.RGBA{Red: 0.1, Green: 0.2, Blue: 0.9, Alpha: 0.8}, 2.25, []float64{4, 2.125, 3}).
		Text("cañón 🏔️", 38, 17, ui.RGBA{Red: 0.6, Green: 0.2, Blue: 0.1, Alpha: 1}, 17.5, ui.TextAnchorCenter)
}

func TestCanvasRendersAndPublishes(t *testing.T) {
	dir := t.TempDir()
	runOnMain(t, func() error {
		ops := canvasPass()
		state := ui.NewCanvasState(ops)
		view := ui.Canvas(state, 83, 68)
		ops.Reset()
		for i, scale := range []float64{1, 1.25, 2} {
			path := filepath.Join(dir, fmt.Sprintf("canvas-%d.png", i))
			if err := ui.RenderPNG(path, view, 83, 68, scale); err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				return err
			}
			visible := 0
			for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
				for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
					_, _, _, a := img.At(x, y).RGBA()
					if a != 0 {
						visible++
					}
				}
			}
			if visible < 500 {
				return fmt.Errorf("Canvas at scale %g rendered only %d visible pixels", scale, visible)
			}
			if oracle := os.Getenv("SWIFTUI_CANVAS_ORACLE_DIR"); oracle != "" {
				if err := matchCanvasOracle(oracle, i, data); err != nil {
					return fmt.Errorf("Canvas at scale %g: %w", scale, err)
				}
			}
		}
		state.Set(nil)
		path := filepath.Join(dir, "empty.png")
		if err := ui.RenderPNG(path, view, 83, 68, 1); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a != 0 {
					return fmt.Errorf("cleared Canvas rendered an opaque pixel at (%d,%d)", x, y)
				}
			}
		}
		return nil
	})
}

func matchCanvasOracle(dir string, index int, data []byte) error {
	want, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("canvas-%d.png", index)))
	if err != nil {
		return err
	}
	if bytes.Equal(data, want) {
		return nil
	}
	// Compare captured Swift-only variants exactly. Edge rasterization can
	// differ between otherwise identical ImageRenderer runs.
	for i := 0; ; i++ {
		want, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("canvas-%d.alt-%d.png", index, i)))
		if os.IsNotExist(err) {
			return fmt.Errorf("does not match any native Swift raster")
		}
		if err != nil {
			return err
		}
		if bytes.Equal(data, want) {
			return nil
		}
	}
}

func TestCanvasStateMarksHostDirty(t *testing.T) {
	runOnMain(t, func() error {
		state := ui.NewCanvasState(canvasPass())
		view := ui.Canvas(state, 83, 68)
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		if err := host.Render(); err != nil {
			return err
		}
		if _, err := host.FittingSize(); err != nil {
			return err
		}
		set := make(chan struct{})
		go func() {
			state.Set(nil)
			close(set)
		}()
		<-set
		if !host.Dirty() {
			return fmt.Errorf("Canvas Set did not invalidate the host")
		}
		if updated, err := host.RenderIfDirty(); err != nil {
			return err
		} else if !updated {
			return fmt.Errorf("invalidated Canvas did not render")
		}
		return nil
	})
}
