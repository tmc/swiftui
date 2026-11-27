//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestOpenURLMaterialize(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("Deep link target").FrameSize(140, 40).OnOpenURL(func(string) {})
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width < 140 || size.Height < 40 {
			return fmt.Errorf("fitting size = %v, want at least 140x40", size)
		}
		return nil
	})
}

func TestOpenURLNilAction(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("No-op URL").OnOpenURL(nil)
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		defer host.Close()
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width <= 0 || size.Height <= 0 {
			return fmt.Errorf("fitting size = %v, want positive dimensions", size)
		}
		return nil
	})
}

func ExampleView_OnOpenURL() {
	view := ui.Text("Links").OnOpenURL(func(address string) {
		_ = address
	})
	fmt.Println(view.IsEmpty())
	// Output: false
}
