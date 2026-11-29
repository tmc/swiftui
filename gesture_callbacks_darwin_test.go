//go:build darwin && arm64 && !portableui

package swiftui_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestDragGestureCallbacks(t *testing.T) {
	cases := []struct {
		name    string
		gesture ui.DragGesture
	}{
		{
			name:    "default",
			gesture: ui.NewDragGesture(),
		},
		{
			name:    "zero-value",
			gesture: ui.DragGesture{},
		},
		{
			name: "on-changed",
			gesture: ui.NewDragGesture().
				MinimumDistance(5).
				CoordinateSpace(ui.CoordinateSpaceLocal).
				OnChanged(func(ui.DragGestureValue) {}),
		},
		{
			name: "on-ended",
			gesture: ui.NewDragGesture().
				CoordinateSpace(ui.CoordinateSpaceGlobal).
				OnEnded(func(ui.DragGestureValue) {}),
		},
		{
			name: "on-changed-and-on-ended",
			gesture: ui.NewDragGesture().
				MinimumDistance(0).
				OnChanged(func(ui.DragGestureValue) {}).
				OnEnded(func(ui.DragGestureValue) {}),
		},
		{
			name: "cleared-callbacks",
			gesture: ui.NewDragGesture().
				OnChanged(func(ui.DragGestureValue) {}).
				OnChanged(nil).
				OnEnded(func(ui.DragGestureValue) {}).
				OnEnded(nil),
		},
	}

	runOnMain(t, func() error {
		want := ui.Size{Width: 100, Height: 40}
		for _, tc := range cases {
			view := ui.Text("Drag").FrameSize(want.Width, want.Height).Gesture(tc.gesture)
			host, err := ui.NewHost(func() ui.Viewable { return view })
			if err != nil {
				return fmt.Errorf("%s: NewHost: %w", tc.name, err)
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

		// Render smoke check with both callbacks attached.
		path := filepath.Join(t.TempDir(), "drag.png")
		view := ui.Text("Drag").
			FrameSize(100, 40).
			Gesture(ui.NewDragGesture().
				OnChanged(func(ui.DragGestureValue) {}).
				OnEnded(func(ui.DragGestureValue) {}))
		if err := ui.RenderPNG(path, view, 100, 40, 1); err != nil {
			return fmt.Errorf("RenderPNG: %w", err)
		}
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			return fmt.Errorf("rendered drag PNG invalid: err=%v", err)
		}

		// Validation errors.
		for _, bad := range []ui.DragGesture{
			ui.NewDragGesture().MinimumDistance(-1),
			ui.NewDragGesture().MinimumDistance(math.NaN()),
			ui.NewDragGesture().CoordinateSpace(ui.CoordinateSpace(99)),
		} {
			host, err := ui.NewHost(func() ui.Viewable {
				return ui.Text("Bad").Gesture(bad)
			})
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("expected error for invalid DragGesture %+v", bad)
			}
		}
		return nil
	})
}

func TestMagnifyGestureCallbacks(t *testing.T) {
	cases := []struct {
		name    string
		gesture ui.MagnifyGesture
	}{
		{
			name:    "default",
			gesture: ui.NewMagnifyGesture(),
		},
		{
			name:    "zero-value",
			gesture: ui.MagnifyGesture{},
		},
		{
			name: "on-changed",
			gesture: ui.NewMagnifyGesture().
				MinimumScaleDelta(0.05).
				OnChanged(func(ui.MagnifyGestureValue) {}),
		},
		{
			name: "on-ended",
			gesture: ui.NewMagnifyGesture().
				OnEnded(func(ui.MagnifyGestureValue) {}),
		},
		{
			name: "on-changed-and-on-ended",
			gesture: ui.NewMagnifyGesture().
				MinimumScaleDelta(0).
				OnChanged(func(ui.MagnifyGestureValue) {}).
				OnEnded(func(ui.MagnifyGestureValue) {}),
		},
		{
			name: "cleared-callbacks",
			gesture: ui.NewMagnifyGesture().
				OnChanged(func(ui.MagnifyGestureValue) {}).
				OnChanged(nil).
				OnEnded(func(ui.MagnifyGestureValue) {}).
				OnEnded(nil),
		},
	}

	runOnMain(t, func() error {
		want := ui.Size{Width: 100, Height: 40}
		for _, tc := range cases {
			view := ui.Text("Pinch").FrameSize(want.Width, want.Height).Gesture(tc.gesture)
			host, err := ui.NewHost(func() ui.Viewable { return view })
			if err != nil {
				return fmt.Errorf("%s: NewHost: %w", tc.name, err)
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

		// Render smoke check with both callbacks attached.
		path := filepath.Join(t.TempDir(), "magnify.png")
		view := ui.Text("Pinch").
			FrameSize(100, 40).
			Gesture(ui.NewMagnifyGesture().
				OnChanged(func(ui.MagnifyGestureValue) {}).
				OnEnded(func(ui.MagnifyGestureValue) {}))
		if err := ui.RenderPNG(path, view, 100, 40, 1); err != nil {
			return fmt.Errorf("RenderPNG: %w", err)
		}
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			return fmt.Errorf("rendered magnify PNG invalid: err=%v", err)
		}

		// Validation errors.
		for _, bad := range []ui.MagnifyGesture{
			ui.NewMagnifyGesture().MinimumScaleDelta(-0.1),
			ui.NewMagnifyGesture().MinimumScaleDelta(math.NaN()),
		} {
			host, err := ui.NewHost(func() ui.Viewable {
				return ui.Text("Bad").Gesture(bad)
			})
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("expected error for invalid MagnifyGesture %+v", bad)
			}
		}
		return nil
	})
}

func TestGestureNil(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("No gesture").FrameSize(80, 30).Gesture(nil)
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()
		size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 100})
		if err != nil {
			return fmt.Errorf("SizeThatFits: %w", err)
		}
		if size != (ui.Size{Width: 80, Height: 30}) {
			return fmt.Errorf("SizeThatFits = %v, want 80x30", size)
		}
		return nil
	})
}

func ExampleDragGesture() {
	view := ui.Text("Card").Gesture(
		ui.NewDragGesture().
			OnChanged(func(v ui.DragGestureValue) { _ = v.Translation }).
			OnEnded(func(v ui.DragGestureValue) { _ = v.PredictedEndLocation }),
	)
	fmt.Println(view.IsEmpty())
	// Output: false
}

func ExampleMagnifyGesture() {
	view := ui.Text("Photo").Gesture(
		ui.NewMagnifyGesture().
			OnChanged(func(v ui.MagnifyGestureValue) { _ = v.Magnification }).
			OnEnded(func(v ui.MagnifyGestureValue) { _ = v.Velocity }),
	)
	fmt.Println(view.IsEmpty())
	// Output: false
}
