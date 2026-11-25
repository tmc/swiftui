//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestLazyStackOrientationsNative(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		send(class("NSApplication"), "sharedApplication")
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		fitting := func(v ui.Viewable) (swiftuibind.CGSize, error) {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return v })
			if err != nil {
				return swiftuibind.CGSize{}, err
			}
			defer host.Close()
			root, err := hostingView(host)
			if err != nil {
				return swiftuibind.CGSize{}, err
			}
			return objc.Send[swiftuibind.CGSize](root, objc.RegisterName("fittingSize")), nil
		}
		cells := []ui.Viewable{
			ui.Text("One").FrameSize(70, 35),
			ui.Text("Two").FrameSize(70, 35),
			ui.Text("Three").FrameSize(70, 35),
		}
		tracks := []ui.GridItem{ui.FixedGridItem(10), ui.AdaptiveGridItem(20, 50)}
		for _, tc := range []struct {
			name          string
			view          ui.Viewable
			width, height float64
		}{
			{"vertical", ui.LazyVStack(cells...), 70, 105},
			{"horizontal", ui.LazyHStack(cells...), 210, 35},
			{"vertical grid", ui.LazyVGrid(tracks, 7, cells...), 147, 70},
			{"horizontal grid", ui.LazyHGrid(tracks, 7, cells...), 140, 77},
		} {
			size, err := fitting(tc.view)
			if err != nil {
				return fmt.Errorf("%s: %w", tc.name, err)
			}
			t.Logf("native %s fitting %+v", tc.name, size)
			if size.Width < tc.width || size.Height < tc.height {
				return fmt.Errorf("%s fitting %+v below (%g, %g)", tc.name, size, tc.width, tc.height)
			}
		}
		return nil
	})
}

func TestLazyViewportNative(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		send(class("NSApplication"), "sharedApplication")
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		const rows = 72
		var cells []ui.Viewable
		var native [rows]objc.ID
		var made [rows]int
		for i := range rows {
			view, err := ui.NewNativeView(ui.NativeViewCallbacks[objc.ID]{
				Make: func() (objc.ID, error) {
					field := send(class("NSTextField"), "new")
					native[i] = field
					made[i]++
					return field, nil
				},
			})
			if err != nil {
				return err
			}
			defer view.Close()
			cells = append(cells, ui.VStack(view).FrameSize(150, 28).ID(i+1))
		}
		content := ui.ScrollView(ui.LazyVStack(cells...)).FrameSize(260, 160)
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return content })
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		send(root, "setFrameSize:", swiftuibind.CGSize{Width: 260, Height: 160})
		send(root, "layoutSubtreeIfNeeded")
		scrolls := findViews(root, "NSScrollView")
		if len(scrolls) != 1 {
			return fmt.Errorf("found %d native scroll views, want one", len(scrolls))
		}
		if made[0] != 1 || made[rows-1] != 0 {
			return fmt.Errorf("lazy initial first/last mount counts: %d/%d", made[0], made[rows-1])
		}
		first := native[0]
		if err := host.Render(); err != nil {
			return err
		}
		if made[0] != 1 || !contains(findViews(root, "NSTextField"), first) {
			return fmt.Errorf("same-key native row replaced after render")
		}
		t.Logf("first native lazy row retained identity %x and last row stayed unmounted", first)
		return nil
	})
}

func TestScrollPositionOwnershipNative(t *testing.T) {
	runOnMain(t, ui.ExerciseScrollPositionOwnership)
}
