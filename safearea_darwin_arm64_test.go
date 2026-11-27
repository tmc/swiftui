//go:build darwin && arm64

package swiftui_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestToolbarRole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "toolbar_role.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name string
			role ui.ToolbarRole
		}{
			{"automatic", ui.ToolbarRoleAutomatic},
			{"editor", ui.ToolbarRoleEditor},
			{"fallback", ui.ToolbarRole(99)},
		} {
			if err := ui.RenderPNG(path, ui.Text("Doc").ToolbarRole(tc.role), 120, 40, 1); err != nil {
				return fmt.Errorf("ToolbarRole(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}

func TestPointerStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pointer_style.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name  string
			style ui.PointerStyle
		}{
			{"default", ui.PointerStyleDefault},
			{"link", ui.PointerStyleLink},
			{"grab-idle", ui.PointerStyleGrabIdle},
			{"grab-active", ui.PointerStyleGrabActive},
			{"horizontal-text", ui.PointerStyleHorizontalText},
			{"vertical-text", ui.PointerStyleVerticalText},
			{"zoom-in", ui.PointerStyleZoomIn},
			{"zoom-out", ui.PointerStyleZoomOut},
			{"fallback", ui.PointerStyle(99)},
		} {
			if err := ui.RenderPNG(path, ui.Text("Hover").PointerStyle(tc.style), 100, 40, 1); err != nil {
				return fmt.Errorf("PointerStyle(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}

func TestSubmitLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "submit_label.png")
	runOnMain(t, func() error {
		text := ui.NewState("")
		field := ui.TextField("Input", text.Binding())
		for _, tc := range []struct {
			name  string
			label ui.SubmitLabel
		}{
			{"done", ui.SubmitLabelDone},
			{"go", ui.SubmitLabelGo},
			{"send", ui.SubmitLabelSend},
			{"join", ui.SubmitLabelJoin},
			{"route", ui.SubmitLabelRoute},
			{"search", ui.SubmitLabelSearch},
			{"return", ui.SubmitLabelReturn},
			{"next", ui.SubmitLabelNext},
			{"continue", ui.SubmitLabelContinue},
			{"fallback", ui.SubmitLabel(99)},
		} {
			if err := ui.RenderPNG(path, field.SubmitLabel(tc.label), 140, 40, 1); err != nil {
				return fmt.Errorf("SubmitLabel(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}

func TestSafeAreaInset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "safearea.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name    string
			edge    ui.VerticalEdge
			align   ui.HorizontalAlignment
			spacing float64
		}{
			{"top-default", ui.VerticalEdgeTop, ui.HorizontalCenter, 0},
			{"bottom-spaced", ui.VerticalEdgeBottom, ui.HorizontalLeading, 8},
		} {
			view := ui.Text("Body").FrameSize(140, 80).
				SafeAreaInset(tc.edge, tc.align, tc.spacing, ui.Text("Bar"))
			if err := ui.RenderPNG(path, view, 160, 120, 1); err != nil {
				return fmt.Errorf("SafeAreaInset(%s): %w", tc.name, err)
			}
		}
		for _, tc := range []struct {
			name    string
			edge    ui.HorizontalEdge
			align   ui.VerticalAlignment
			spacing float64
		}{
			{"leading-default", ui.HorizontalEdgeLeading, ui.VerticalCenter, 0},
			{"trailing-spaced", ui.HorizontalEdgeTrailing, ui.VerticalTop, 6},
		} {
			view := ui.Text("Body").FrameSize(140, 80).
				SafeAreaInsetHorizontal(tc.edge, tc.align, tc.spacing, ui.Text("Rail"))
			if err := ui.RenderPNG(path, view, 200, 100, 1); err != nil {
				return fmt.Errorf("SafeAreaInsetHorizontal(%s): %w", tc.name, err)
			}
		}
		if err := ui.RenderPNG(path, ui.Text("Body").SafeAreaInset(ui.VerticalEdgeTop, ui.HorizontalCenter, -1, ui.Text("Bar")), 100, 60, 1); err == nil {
			return fmt.Errorf("expected error for negative SafeAreaInset spacing")
		}
		if err := ui.RenderPNG(path, ui.Text("Body").SafeAreaInsetHorizontal(ui.HorizontalEdgeLeading, ui.VerticalCenter, math.NaN(), ui.Text("Rail")), 100, 60, 1); err == nil {
			return fmt.Errorf("expected error for NaN SafeAreaInsetHorizontal spacing")
		}
		return nil
	})
}

func TestScrollBounceBehavior(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scroll_bounce.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name     string
			behavior ui.ScrollBounceBehavior
			axes     ui.AxisSet
		}{
			{"automatic-default-axes", ui.ScrollBounceAutomatic, 0},
			{"always-vertical", ui.ScrollBounceAlways, ui.AxisVertical},
			{"based-on-size-both", ui.ScrollBounceBasedOnSize, ui.AxisHorizontal | ui.AxisVertical},
			{"fallback", ui.ScrollBounceBehavior(99), ui.AxisHorizontal},
		} {
			view := ui.ScrollView(ui.Text("Scrollable")).ScrollBounceBehavior(tc.behavior, tc.axes)
			if err := ui.RenderPNG(path, view, 140, 80, 1); err != nil {
				return fmt.Errorf("ScrollBounceBehavior(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}

func TestMultilineTextAlignment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multiline.png")
	runOnMain(t, func() error {
		digests := make(map[string][32]byte)
		sample := ui.Text("Line one\nA much longer second line").FrameSize(200, 60)
		for _, tc := range []struct {
			name  string
			align ui.TextAlignment
		}{
			{"leading", ui.TextAlignmentLeading},
			{"center", ui.TextAlignmentCenter},
			{"trailing", ui.TextAlignmentTrailing},
			{"fallback", ui.TextAlignment(99)},
		} {
			if err := ui.RenderPNG(path, sample.MultilineTextAlignment(tc.align), 220, 70, 1); err != nil {
				return fmt.Errorf("MultilineTextAlignment(%s): %w", tc.name, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			digests[tc.name] = sha256.Sum256(data)
		}
		if digests["leading"] != digests["fallback"] {
			return fmt.Errorf("MultilineTextAlignment fallback did not match leading")
		}
		if digests["leading"] == digests["trailing"] {
			return fmt.Errorf("MultilineTextAlignment leading and trailing rendered identically")
		}
		return nil
	})
}

func TestSymbolRenderingMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "symbol_mode.png")
	runOnMain(t, func() error {
		for _, tc := range []struct {
			name string
			mode ui.SymbolRenderingMode
		}{
			{"monochrome", ui.SymbolRenderingMonochrome},
			{"multicolor", ui.SymbolRenderingMulticolor},
			{"hierarchical", ui.SymbolRenderingHierarchical},
			{"palette", ui.SymbolRenderingPalette},
			{"fallback", ui.SymbolRenderingMode(99)},
		} {
			view := ui.ImageSystem("cloud.sun.rain.fill").SymbolRenderingMode(tc.mode).FrameSize(44, 44)
			if err := ui.RenderPNG(path, view, 60, 60, 1); err != nil {
				return fmt.Errorf("SymbolRenderingMode(%s): %w", tc.name, err)
			}
		}
		return nil
	})
}
