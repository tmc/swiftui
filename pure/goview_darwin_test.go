//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestGoViewBodyEnvironmentAndInvalidate(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open(swiftgo.WithAutoClose())
		if err != nil {
			return fmt.Errorf("swiftui.Open: %w", err)
		}
		defer func() { _ = lib.Close() }()

		var (
			calls  int
			rev    int
			scheme swiftui.ColorScheme
		)
		gv, err := ui.NewGoView(lib, func(ctx *ui.BodyContext) ui.Viewable {
			calls++
			rev = ctx.Revision()
			cs, err := ctx.ColorScheme()
			if err != nil {
				t.Errorf("ColorScheme: %v", err)
			}
			scheme = cs
			return ui.Textf("revision %d", rev).Padding(4)
		})
		if err != nil {
			return fmt.Errorf("NewGoView: %w", err)
		}
		defer func() { _ = gv.Close() }()

		root, err := lib.AnyView().New(gv)
		if err != nil {
			return fmt.Errorf("AnyView(GoView): %w", err)
		}
		ctrl, err := lib.NSHostingController().NewRootView(root)
		_ = root.Close()
		if err != nil {
			return fmt.Errorf("NSHostingController: %w", err)
		}
		defer func() { _ = ctrl.Close() }()
		view, err := ctrl.SwiftValue().As(func(p unsafe.Pointer) (objc.ID, error) {
			return objc.Send[objc.ID](objc.ID(*(*uintptr)(p)), objc.RegisterName("view")), nil
		})
		if err != nil || view == 0 {
			return fmt.Errorf("NSHostingController.view: %v", err)
		}

		layout := func(appearance string) error {
			if appearance != "" {
				name := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), objc.RegisterName("stringWithUTF8String:"), appearance)
				app := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAppearance")), objc.RegisterName("appearanceNamed:"), name)
				if app == 0 {
					return fmt.Errorf("NSAppearance %s not found", appearance)
				}
				objc.Send[objc.ID](view, objc.RegisterName("setAppearance:"), app)
			}
			objc.Send[objc.ID](view, objc.RegisterName("layoutSubtreeIfNeeded"))
			sz := objc.Send[swiftui.CGSize](view, objc.RegisterName("fittingSize"))
			if sz.Width <= 0 || sz.Height <= 0 {
				return fmt.Errorf("fittingSize = %+v, want positive", sz)
			}
			return gv.Err()
		}

		if err := layout("NSAppearanceNameDarkAqua"); err != nil {
			return err
		}
		if calls == 0 || rev != 0 || scheme != swiftui.ColorSchemeDark {
			return fmt.Errorf("initial body: calls=%d rev=%d scheme=%v, want calls>0 rev=0 scheme=dark", calls, rev, scheme)
		}

		for want := 1; want <= 2; want++ {
			before := calls
			if err := gv.Invalidate(); err != nil {
				return fmt.Errorf("Invalidate: %w", err)
			}
			if err := layout(""); err != nil {
				return err
			}
			if calls <= before || rev != want {
				return fmt.Errorf("after Invalidate %d: calls=%d (before %d) rev=%d", want, calls, before, rev)
			}
		}

		before := calls
		if err := layout("NSAppearanceNameAqua"); err != nil {
			return err
		}
		if calls <= before || scheme != swiftui.ColorSchemeLight || rev != 2 {
			return fmt.Errorf("after aqua: calls=%d (before %d) scheme=%v rev=%d", calls, before, scheme, rev)
		}

		// The appearance flip makes SwiftUI re-evaluate the closed GoView,
		// whose body now falls back to EmptyView without calling Go.
		if err := gv.Close(); err != nil {
			return fmt.Errorf("Close: %w", err)
		}
		if err := gv.Invalidate(); err != swiftgo.ErrClosed {
			return fmt.Errorf("Invalidate after Close = %v, want ErrClosed", err)
		}
		before = calls
		_ = layout("NSAppearanceNameDarkAqua") // the size may be empty
		if calls != before {
			return fmt.Errorf("closed GoView: calls=%d (before %d), want no Go body", calls, before)
		}
		return nil
	})
}
