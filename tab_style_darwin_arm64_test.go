//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestTabNativeStyles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "style.png")
	runOnMain(t, func() error {
		render := func(view ui.View) (image.Image, error) {
			if err := ui.RenderPNG(path, view, 128, 64, 1); err != nil {
				return nil, err
			}
			f, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			return png.Decode(f)
		}
		circle := ui.Circle().FrameSize(24, 24)
		secondary, err := render(circle.ForegroundStyleNamed("secondary").ForegroundStyle(ui.ColorRed))
		if err != nil {
			return fmt.Errorf("secondary style: %w", err)
		}
		tertiary, err := render(circle.ForegroundStyleNamed("tertiary").ForegroundStyle(ui.ColorRed))
		if err != nil {
			return fmt.Errorf("tertiary style: %w", err)
		}
		sr, sg, sb, sa := secondary.At(12, 12).RGBA()
		tr, tg, tb, ta := tertiary.At(12, 12).RGBA()
		if sr <= sg || sr <= sb || tr <= tg || tr <= tb || sa <= ta || ta == 0 {
			return fmt.Errorf("hierarchical red styles secondary=%d,%d,%d,%d tertiary=%d,%d,%d,%d", sr, sg, sb, sa, tr, tg, tb, ta)
		}

		outline, err := render(ui.Circle().Stroke(ui.ColorRed, 4).FrameSize(24, 24))
		if err != nil {
			return fmt.Errorf("circle outline: %w", err)
		}
		_, _, _, center := outline.At(12, 12).RGBA()
		_, _, _, corner := outline.At(0, 0).RGBA()
		r, g, blue, edge := outline.At(12, 1).RGBA()
		if center != 0 || corner != 0 || edge < 0x8000 || r <= g || r <= blue {
			return fmt.Errorf("circle stroke center=%d corner=%d edge=%d,%d,%d,%d", center, corner, r, g, blue, edge)
		}

		centered, err := render(ui.Text("WWWWWW\ni").Font(ui.FontTitle).MultilineTextAlignment(ui.TextAlignmentCenter))
		if err != nil {
			return fmt.Errorf("centered text: %w", err)
		}
		ink := func(top, bottom int) (int, int) {
			left, right := centered.Bounds().Dx(), -1
			for y := top; y < bottom; y++ {
				for x := 0; x < centered.Bounds().Dx(); x++ {
					_, _, _, a := centered.At(x, y).RGBA()
					if a != 0 {
						left = min(left, x)
						right = max(right, x)
					}
				}
			}
			return left, right
		}
		firstRow, split := -1, -1
		for y := 0; y < centered.Bounds().Dy(); y++ {
			l, r := ink(y, y+1)
			if r >= l && firstRow < 0 {
				firstRow = y
			}
			if r < l && firstRow >= 0 {
				split = y
				break
			}
		}
		if split < 0 {
			return fmt.Errorf("centered text has no line break")
		}
		a, b := ink(0, split)
		c, d := ink(split, centered.Bounds().Dy())
		if c <= a+10 || d >= b-10 || c > d || a+b-c-d > 6 || c+d-a-b > 6 {
			return fmt.Errorf("text extents [%d,%d] and [%d,%d] are not centered", a, b, c, d)
		}
		return nil
	})
}
