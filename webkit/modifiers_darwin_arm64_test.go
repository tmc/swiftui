package webkit_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/webkit"
)

func TestWebPageModifiers(t *testing.T) {
	tests := []struct {
		name string
		mod  ui.Modifier
	}{
		{"back and forward navigation", webkit.BackForwardNavigationGestures(webkit.BehaviorEnabled)},
		{"magnification", webkit.MagnificationGestures(webkit.BehaviorDisabled)},
		{"link previews", webkit.LinkPreviews(webkit.BehaviorAutomatic)},
		{"text selection enabled", webkit.TextSelection(true)},
		{"text selection disabled", webkit.TextSelection(false)},
		{"fullscreen", webkit.ElementFullscreenBehavior(webkit.BehaviorEnabled)},
		{"background", webkit.ContentBackground(webkit.VisibilityHidden)},
	}
	check := func(t *testing.T, mods ...ui.Modifier) {
		runOnMain(t, func() error {
			page, err := webkit.NewWebPage()
			if err != nil {
				return err
			}
			defer page.Close()
			view := page.View().Apply(mods...)
			host, err := ui.NewHost(func() ui.Viewable { return view.FrameSize(320, 200) })
			if err != nil {
				return err
			}
			defer host.Close()
			size, err := host.FittingSize()
			if err != nil {
				return err
			}
			if size != (ui.Size{Width: 320, Height: 200}) {
				return fmt.Errorf("web view fitting size = %v", size)
			}
			return nil
		})
	}
	var all []ui.Modifier
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.mod) })
		all = append(all, tc.mod)
	}
	t.Run("combined", func(t *testing.T) { check(t, all...) })
}
