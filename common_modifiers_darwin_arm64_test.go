//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestCommonModifierFitting(t *testing.T) {
	cases := []struct {
		name string
		view ui.View
	}{
		{"frame-unspecified", ui.Text("frame").FrameSize(40, 20).MaxFrame(0, 0)},
		{"frame-positive", ui.Text("frame").FrameSize(40, 20).MaxFrame(90, 45)},
		{"frame-unlimited", ui.Text("frame").FrameSize(40, 20).MaxFrame(math.Inf(1), math.Inf(1))},
		{"frame-narrow", ui.Text("frame").FrameSize(40, 20).MaxFrame(25, 12)},
		{"frame-nan", ui.Text("frame").FrameSize(40, 20).MaxFrame(math.NaN(), math.NaN())},
		{"frame-options-fixed", ui.Text("frame").Frame(ui.FrameOptions{Width: 64, Height: 28})},
		{"frame-options-expand", ui.Text("frame").FrameSize(40, 20).Frame(ui.FrameOptions{MaxWidth: math.Inf(1), MaxHeight: math.Inf(1)})},
		{"frame-width", ui.Text("frame").FrameHeight(20).FrameWidth(72)},
		{"frame-height", ui.Text("frame").FrameWidth(40).FrameHeight(34)},
		{"fill-width", ui.Text("frame").FrameSize(40, 20).FillWidth()},
		{"fill-width-leading", ui.Text("frame").FrameSize(40, 20).FillWidthAligned(ui.AlignLeading)},
		{"fill-height", ui.Text("frame").FrameSize(40, 20).FillHeight()},
		{"fill-size", ui.Text("frame").FrameSize(40, 20).FillSize()},
		{"image-small", ui.ImageSystem("star.fill").ImageScale(ui.ImageScaleSmall)},
		{"image-medium", ui.ImageSystem("star.fill").ImageScale(ui.ImageScaleMedium)},
		{"image-large", ui.ImageSystem("star.fill").ImageScale(ui.ImageScaleLarge)},
		{"image-invalid", ui.ImageSystem("star.fill").ImageScale(ui.ImageScale(255))},
		{"control-mini", ui.Button("Go", nil).ControlSize(ui.ControlSizeMini)},
		{"control-small", ui.Button("Go", nil).ControlSize(ui.ControlSizeSmall)},
		{"control-regular", ui.Button("Go", nil).ControlSize(ui.ControlSizeRegular)},
		{"control-large", ui.Button("Go", nil).ControlSize(ui.ControlSizeLarge)},
		{"control-extra-large", ui.Button("Go", nil).ControlSize(ui.ControlSizeExtraLarge)},
		{"control-invalid", ui.Button("Go", nil).ControlSize(ui.ControlSize(-1))},
	}
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		results := make(map[string]ui.Size)
		for _, c := range cases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return c.view })
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			size, err := host.SizeThatFits(ui.Size{Width: 154, Height: 100})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			results[c.name] = size
			t.Logf("%s %.3fx%.3f", c.name, size.Width, size.Height)
		}
		if s := results["frame-unspecified"]; s != (ui.Size{Width: 40, Height: 20}) {
			return fmt.Errorf("unspecified frame = %v", s)
		}
		if s := results["frame-unlimited"]; s != (ui.Size{Width: 154, Height: 100}) {
			return fmt.Errorf("unlimited frame = %v", s)
		}
		if s := results["frame-narrow"]; s != (ui.Size{Width: 25, Height: 12}) {
			return fmt.Errorf("narrow maximum = %v", s)
		}
		if s := results["frame-options-fixed"]; s != (ui.Size{Width: 64, Height: 28}) {
			return fmt.Errorf("FrameOptions fixed = %v", s)
		}
		if s := results["frame-options-expand"]; s != (ui.Size{Width: 154, Height: 100}) {
			return fmt.Errorf("FrameOptions expand = %v", s)
		}
		if s := results["frame-width"]; s != (ui.Size{Width: 72, Height: 20}) {
			return fmt.Errorf("FrameWidth = %v", s)
		}
		if s := results["frame-height"]; s != (ui.Size{Width: 40, Height: 34}) {
			return fmt.Errorf("FrameHeight = %v", s)
		}
		if s := results["fill-width"]; s != (ui.Size{Width: 154, Height: 20}) {
			return fmt.Errorf("FillWidth = %v", s)
		}
		if s := results["fill-width-leading"]; s != (ui.Size{Width: 154, Height: 20}) {
			return fmt.Errorf("FillWidthAligned = %v", s)
		}
		if s := results["fill-height"]; s != (ui.Size{Width: 40, Height: 100}) {
			return fmt.Errorf("FillHeight = %v", s)
		}
		if s := results["fill-size"]; s != (ui.Size{Width: 154, Height: 100}) {
			return fmt.Errorf("FillSize = %v", s)
		}
		for _, bad := range []struct {
			name string
			view ui.View
		}{
			{"maxframe-neg-w", ui.Text("frame").MaxFrame(-1, 0)},
			{"maxframe-neg-h", ui.Text("frame").MaxFrame(0, -1)},
			{"maxframe-neg-inf", ui.Text("frame").MaxFrame(math.Inf(-1), 0)},
			{"frame-neg-w", ui.Text("frame").Frame(ui.FrameOptions{Width: -10})},
			{"frame-neg-maxw", ui.Text("frame").Frame(ui.FrameOptions{MaxWidth: -1})},
		} {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return bad.view })
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("%s: expected error for negative dimension", bad.name)
			}
		}
		if results["frame-nan"] != results["frame-unspecified"] || results["image-invalid"] != results["image-medium"] || results["control-invalid"] != results["control-regular"] {
			return fmt.Errorf("default alias did not preserve native layout")
		}
		if results["image-large"].Width <= results["image-small"].Width || results["control-extra-large"].Height <= results["control-mini"].Height {
			return fmt.Errorf("native controls did not grow with scale")
		}
		return nil
	})
}
