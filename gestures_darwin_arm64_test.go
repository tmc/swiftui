//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestGestureModifiers(t *testing.T) {
	cases := []struct {
		name string
		view ui.View
	}{
		{"tap-default", ui.Text("Tap").FrameSize(60, 24).OnTapGesture(func() {})},
		{"tap-default-nil", ui.Text("Tap").FrameSize(60, 24).OnTapGesture(nil)},
		{"tap-double", ui.Text("Double").FrameSize(60, 24).OnTapGestureCount(2, func() {})},
		{"tap-double-nil", ui.Text("Double").FrameSize(60, 24).OnTapGestureCount(2, nil)},
		{"hover", ui.Text("Hover").FrameSize(60, 24).OnHover(func(bool) {})},
		{"hover-nil", ui.Text("Hover").FrameSize(60, 24).OnHover(nil)},
		{"disappear", ui.Text("Bye").FrameSize(60, 24).OnDisappear(func() {})},
		{"disappear-nil", ui.Text("Bye").FrameSize(60, 24).OnDisappear(nil)},
		{
			"chained",
			ui.Text("All").
				FrameSize(60, 24).
				OnTapGesture(func() {}).
				OnTapGestureCount(2, func() {}).
				OnHover(func(bool) {}).
				OnDisappear(func() {}),
		},
	}

	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		want := ui.Size{Width: 60, Height: 24}
		for _, tc := range cases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return tc.view })
			if err != nil {
				return fmt.Errorf("%s: NewHostWithLib: %w", tc.name, err)
			}
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 100})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: SizeThatFits: %w", tc.name, err)
			}
			if closeErr != nil {
				return fmt.Errorf("%s: Close: %w", tc.name, closeErr)
			}
			if size != want {
				return fmt.Errorf("%s: SizeThatFits = %v, want %v", tc.name, size, want)
			}
		}

		for _, badCount := range []int{0, -1} {
			for _, action := range []func(){func() {}, nil} {
				host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
					return ui.Text("Bad").OnTapGestureCount(badCount, action)
				})
				if err == nil {
					_ = host.Close()
					return fmt.Errorf("OnTapGestureCount(%d, nil=%v): expected error", badCount, action == nil)
				}
			}
		}
		return nil
	})
}
