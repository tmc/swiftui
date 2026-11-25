//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestARViewPlaceholder(t *testing.T) {
	runOnMain(t, func() error {
		fitting := func(view ui.View) (ui.Size, error) {
			host, err := ui.NewHost(func() ui.Viewable { return view })
			if err != nil {
				return ui.Size{}, err
			}
			defer host.Close()
			return host.FittingSize()
		}
		got, err := fitting(ui.ARView())
		if err != nil {
			return err
		}
		want, err := fitting(ui.Empty())
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("ARView fitting size = %v; Empty fitting size = %v", got, want)
		}
		return nil
	})
}
