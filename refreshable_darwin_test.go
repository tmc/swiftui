//go:build darwin && arm64 && !portableui

package swiftui_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestRefreshableMaterialize(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("Feed").FrameSize(120, 44).Refreshable(func() {})
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 100})
		closeErr := host.Close()
		if err != nil {
			return fmt.Errorf("SizeThatFits: %w", err)
		}
		if closeErr != nil {
			return fmt.Errorf("Close: %w", closeErr)
		}
		if math.Abs(size.Width-120) > 1 || math.Abs(size.Height-44) > 1 {
			return fmt.Errorf("SizeThatFits = %v, want ~120x44", size)
		}

		path := filepath.Join(t.TempDir(), "refreshable.png")
		if err := ui.RenderPNG(path, view, 120, 44, 1); err != nil {
			return fmt.Errorf("RenderPNG: %w", err)
		}
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("stat png: %w", err)
		}
		if info.Size() == 0 {
			return fmt.Errorf("rendered PNG is empty")
		}
		return nil
	})
}

func TestRefreshableClosureLifetime(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()

		txt := lib.Text().NewVerbatim("Feed")
		if txt == nil {
			return fmt.Errorf("Text.NewVerbatim returned nil")
		}
		defer txt.Close()

		before := swiftclosure.EscapingContextsLive()
		if _, err := lib.Refreshable(txt, nil); err == nil {
			return fmt.Errorf("Refreshable(txt, nil) succeeded, want error")
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("EscapingContextsLive after nil error = %d, want %d", got, before)
		}

		out, err := lib.Refreshable(txt, func() {})
		if err != nil {
			return fmt.Errorf("Refreshable: %w", err)
		}
		if err := out.Close(); err != nil {
			return fmt.Errorf("out.Close: %w", err)
		}
		if got := swiftclosure.EscapingContextsLive(); got != before {
			return fmt.Errorf("EscapingContextsLive after out.Close = %d, want %d", got, before)
		}
		return nil
	})
}

func TestRefreshableNilAction(t *testing.T) {
	runOnMain(t, func() error {
		view := ui.Text("Static feed").FrameSize(100, 32).Refreshable(nil)
		host, err := ui.NewHost(func() ui.Viewable { return view })
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer host.Close()
		size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 100})
		if err != nil {
			return fmt.Errorf("SizeThatFits: %w", err)
		}
		if math.Abs(size.Width-100) > 1 || math.Abs(size.Height-32) > 1 {
			return fmt.Errorf("SizeThatFits = %v, want ~100x32", size)
		}
		return nil
	})
}

func ExampleView_Refreshable() {
	view := ui.Text("Feed").Refreshable(func() {})
	fmt.Println(view.IsEmpty())
	// Output: false
}
