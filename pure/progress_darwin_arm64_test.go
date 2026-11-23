//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
)

func TestDeterminateProgressTint(t *testing.T) {
	runOnMain(t, func() error {
		for _, pair := range [][2]float64{{0, 1}, {.35, 1}, {1, 1}, {7, 20}} {
			if err := checkProgress(pair[0], pair[1]); err != nil {
				return err
			}
		}
		return nil
	})
}

func checkProgress(value, total float64) error {
	host, err := ui.NewHost(nil, func() ui.Viewable {
		return ui.ProgressViewValue(value, total).Tint(ui.ColorRGB(.85, .15, .15)).FrameSize(200, 20)
	})
	if err != nil {
		return err
	}
	defer host.Close()
	if _, err := host.FittingSize(); err != nil {
		return err
	}
	sel := objc.RegisterName
	root, err := host.Controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return objc.Send[objc.ID](objc.ID(*(*uintptr)(ptr)), sel("view")), nil
	})
	if err != nil {
		return err
	}
	root.Send(sel("layoutSubtreeIfNeeded"))
	indicator := findProgress(root, objc.GetClass("NSProgressIndicator"))
	if indicator == 0 {
		return fmt.Errorf("matched native NSProgressIndicator did not mount")
	}
	if objc.Send[bool](indicator, sel("isIndeterminate")) {
		return fmt.Errorf("progress indicator is indeterminate")
	}
	min := objc.Send[float64](indicator, sel("minValue"))
	max := objc.Send[float64](indicator, sel("maxValue"))
	pos := objc.Send[float64](indicator, sel("doubleValue"))
	got := (pos - min) / (max - min)
	if !(math.Abs(got-value/total) <= 1e-9) {
		return fmt.Errorf("progress %g/%g displays fraction %g", value, total, got)
	}
	return nil
}

func findProgress(view objc.ID, class objc.Class) objc.ID {
	sel := objc.RegisterName
	if view == 0 || class == 0 {
		return 0
	}
	if objc.Send[bool](view, sel("isKindOfClass:"), class) {
		return view
	}
	children := objc.Send[objc.ID](view, sel("subviews"))
	for i, n := uint64(0), objc.Send[uint64](children, sel("count")); i < n; i++ {
		child := objc.Send[objc.ID](children, sel("objectAtIndex:"), i)
		if id := findProgress(child, class); id != 0 {
			return id
		}
	}
	return 0
}
