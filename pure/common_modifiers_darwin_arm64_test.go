//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestCommonModifierFitting(t *testing.T) {
	cases := []struct {
		name string
		view ui.View
	}{
		{"frame-unspecified", ui.Text("frame").FrameSize(40, 20).MaxFrame(0, 0)},
		{"frame-positive", ui.Text("frame").FrameSize(40, 20).MaxFrame(90, 45)},
		{"frame-unlimited", ui.Text("frame").FrameSize(40, 20).MaxFrame(-1, -1)},
		{"frame-narrow", ui.Text("frame").FrameSize(40, 20).MaxFrame(25, 12)},
		{"frame-nan", ui.Text("frame").FrameSize(40, 20).MaxFrame(math.NaN(), math.NaN())},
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
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		results := make(map[string]swiftui.CGSize)
		for _, c := range cases {
			host, err := ui.NewHost(lib, func() ui.Viewable { return c.view })
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			size, err := host.SizeThatFits(swiftui.CGSize{Width: 154, Height: 100})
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
		if s := results["frame-unspecified"]; s != (swiftui.CGSize{Width: 40, Height: 20}) {
			return fmt.Errorf("unspecified frame = %v", s)
		}
		if s := results["frame-unlimited"]; s != (swiftui.CGSize{Width: 154, Height: 100}) {
			return fmt.Errorf("unlimited frame = %v", s)
		}
		if s := results["frame-narrow"]; s != (swiftui.CGSize{Width: 25, Height: 12}) {
			return fmt.Errorf("narrow maximum = %v", s)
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
