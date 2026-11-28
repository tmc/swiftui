//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestGlassHosted(t *testing.T) {
	text := ui.Text("Liquid Glass").Padding(8)
	tint := ui.ColorRGBA(0.2, 0.55, 0.85, 0.8)
	styled := ui.GlassClear().Tint(tint).Interactive(true)
	button := ui.Button("Liquid Glass", nil)
	for _, tc := range []struct {
		name string
		view ui.View
	}{
		{"regular", text.GlassEffect()},
		{"rounded rectangle", text.GlassEffectShape(ui.GlassShapeRoundedRectangle, 13)},
		{"capsule", text.GlassEffectIn(styled, ui.GlassShapeCapsule, 0)},
		{"circle", text.GlassEffectIn(styled, ui.GlassShapeCircle, 0)},
		{"clear tint interactive", text.GlassEffectWith(styled)},
		{"fluent shape", text.GlassEffectWith(styled.Shape(ui.GlassShapeCapsule, 0))},
		{"identity inactive", text.GlassEffectWith(ui.GlassIdentity().Interactive(false))},
		{"identity transition", text.GlassEffect().GlassEffectTransition(ui.GlassEffectTransitionIdentity)},
		{"matched transition", text.GlassEffect().GlassEffectTransition(ui.GlassEffectTransitionMatchedGeometry)},
		{"materialize transition", text.GlassEffect().GlassEffectTransition(ui.GlassEffectTransitionMaterialize)},
		{"default container", ui.GlassEffectContainer(text.GlassEffectWith(styled))},
		{"spaced container", ui.GlassEffectContainerSpaced(24, text.GlassEffectWith(styled))},
		{"glass button", button.GlassButtonStyle(styled)},
		{"prominent button", button.GlassProminentButtonStyle()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runOnMain(t, func() error {
				host, err := ui.NewHost(func() ui.Viewable { return tc.view })
				if err != nil {
					return err
				}
				defer host.Close()
				size, err := host.FittingSize()
				if err != nil || size.Width <= 0 || size.Height <= 0 {
					return fmt.Errorf("Glass fitting size = %+v, %v", size, err)
				}
				if err := host.Render(); err != nil {
					return err
				}
				next, err := host.FittingSize()
				if err != nil || size != next {
					return fmt.Errorf("after render fitting size = %+v, %v, want %+v", next, err, size)
				}
				return host.Close()
			})
		})
	}
}
