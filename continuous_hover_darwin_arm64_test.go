//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"
	"unsafe"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestContinuousHoverMaterialize(t *testing.T) {
	for _, tc := range []struct {
		name  string
		space ui.CoordinateSpace
	}{
		{name: "local", space: ui.CoordinateSpaceLocal},
		{name: "global", space: ui.CoordinateSpaceGlobal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runOnMain(t, func() error {
				view := ui.Text("Hover target").FrameSize(120, 44).OnContinuousHover(tc.space, func(ui.HoverPhase) {})
				host, err := ui.NewHost(func() ui.Viewable { return view })
				if err != nil {
					return err
				}
				defer host.Close()
				size, err := host.FittingSize()
				if err != nil {
					return err
				}
				if size.Width < 120 || size.Height < 44 {
					return fmt.Errorf("fitting size = %v, want at least 120x44", size)
				}
				return nil
			})
		})
	}
}

func TestContinuousHoverNilAction(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("No-op hover").OnContinuousHover(ui.CoordinateSpaceLocal, nil)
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

func TestContinuousHoverRejectsUnknownSpace(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("Bad space").OnContinuousHover(ui.CoordinateSpace(99), func(ui.HoverPhase) {})
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err == nil {
			_ = host.Close()
			return fmt.Errorf("expected error for unknown coordinate space")
		}
		return nil
	})
}

func TestContinuousHoverPhaseLayout(t *testing.T) {
	activePhase := ui.HoverPhase{Active: true, Location: ui.Point{X: 12.5, Y: 34.25}}
	if activePhase.Ended() {
		t.Fatalf("active phase reported Ended() = true")
	}
	if endedPhase := (ui.HoverPhase{}); !endedPhase.Ended() {
		t.Fatalf("zero HoverPhase reported Ended() = false")
	}

	runOnMain(t, func() error {
		lib := swiftuibind.Default()
		if err := lib.Err(); err != nil {
			return err
		}
		typ, err := lib.HoverPhase().SwiftType()
		if err != nil {
			return err
		}
		if layout := typ.Layout(); layout.Size < 17 {
			return fmt.Errorf("HoverPhase layout size = %d, want >= 17", layout.Size)
		}

		makePhase := func(x, y float64, tag uint8) (*swiftuibind.HoverPhase, error) {
			val, err := lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
				*(*float64)(dst) = x
				*(*float64)(unsafe.Add(dst, 8)) = y
				*(*uint8)(unsafe.Add(dst, 16)) = tag
				return nil
			})
			if err != nil {
				return nil, err
			}
			adopted, err := lib.HoverPhase().AdoptSwiftValue(val)
			if err != nil {
				_ = val.Close()
				return nil, err
			}
			return adopted, nil
		}

		// Verify Swift's @frozen HoverPhase layout via SwiftUI's own == operator:
		// offset 0: X (float64), offset 8: Y (float64), offset 16: tag (0=active, 1=ended).
		activeA, err := makePhase(12.5, 34.25, 0)
		if err != nil {
			return err
		}
		defer activeA.Close()
		activeSame, err := makePhase(12.5, 34.25, 0)
		if err != nil {
			return err
		}
		defer activeSame.Close()
		activeDiffX, err := makePhase(99.0, 34.25, 0)
		if err != nil {
			return err
		}
		defer activeDiffX.Close()
		activeDiffY, err := makePhase(12.5, 99.0, 0)
		if err != nil {
			return err
		}
		defer activeDiffY.Close()
		endedZero, err := makePhase(0, 0, 1)
		if err != nil {
			return err
		}
		defer endedZero.Close()
		endedOther, err := makePhase(12.5, 34.25, 1)
		if err != nil {
			return err
		}
		defer endedOther.Close()

		for _, check := range []struct {
			name string
			a, b *swiftuibind.HoverPhase
			want bool
		}{
			{"active == active (same)", activeA, activeSame, true},
			{"active != active (diff X)", activeA, activeDiffX, false},
			{"active != active (diff Y)", activeA, activeDiffY, false},
			{"active != ended", activeA, endedZero, false},
			{"ended == ended (ignores payload)", endedZero, endedOther, true},
		} {
			got, err := check.a.Equal(check.b)
			if err != nil {
				return fmt.Errorf("%s: %w", check.name, err)
			}
			if got != check.want {
				return fmt.Errorf("%s: Equal = %v, want %v", check.name, got, check.want)
			}
		}
		return nil
	})
}

func ExampleView_OnContinuousHover() {
	view := ui.Text("Hover").OnContinuousHover(ui.CoordinateSpaceLocal, func(phase ui.HoverPhase) {
		_ = phase.Active
		_ = phase.Location
	})
	fmt.Println(view.IsEmpty())
	// Output: false
}
