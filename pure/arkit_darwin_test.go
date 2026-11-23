//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestARViewPlaceholder(t *testing.T) {
	runOnMain(t, func() error {
		fitting := func(view ui.View) (swiftui.CGSize, error) {
			host, err := ui.NewHost(nil, func() ui.Viewable { return view })
			if err != nil {
				return swiftui.CGSize{}, err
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
