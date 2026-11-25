//go:build darwin && arm64

package swiftui_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestGlassNamespaceHosted(t *testing.T) {
	runOnMain(t, func() error {
		ns := ui.NewNamespace()
		defer ns.Close()
		makeView := func() ui.Viewable {
			const group = "glass union — shared identifier"
			return ui.GlassEffectContainerSpaced(12, ui.HStack(
				ui.Text("First").Padding(8).GlassEffect().GlassEffectID("first", ns).GlassEffectUnion(group, ns),
				ui.Text("Second").Padding(8).GlassEffect().GlassEffectID("second", ns).GlassEffectUnion(group, ns),
			))
		}
		for range 2 {
			host, err := ui.NewHost(makeView)
			if err != nil {
				return err
			}
			err = func() error {
				defer host.Close()
				if err := host.Render(); err != nil {
					return err
				}
				sz, err := host.FittingSize()
				if err != nil || sz.Width <= 0 || sz.Height <= 0 {
					return fmt.Errorf("Glass namespace fitting size = %+v, %v", sz, err)
				}
				return nil
			}()
			if err != nil {
				return err
			}
		}
		if err := ns.Close(); err != nil {
			return err
		}
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		scope := ui.NewScope(lib)
		defer scope.Close()
		if _, err := ui.MaterializeView(ui.Text("Closed").GlassEffectID("id", ns), scope); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("closed namespace: got %v, want ErrClosed", err)
		}
		return nil
	})
}
