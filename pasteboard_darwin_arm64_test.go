//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/appkitbind"
)

func TestCopyButton(t *testing.T) {
	runOnMain(t, func() error {
		if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return err
		}
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		label := ui.NewState("Copy")
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.VStack(
				ui.CopyButton(label.Get(), "swiftui-copy-test ☕"),
				ui.CopyButton("Copy Empty", ""),
				ui.CopyButton("Copy NUL", "before\x00after"),
			)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		sz1, err := host.FittingSize()
		if err != nil {
			return err
		}
		if sz1.Width <= 0 || sz1.Height <= 0 {
			return fmt.Errorf("CopyButton fitting size = %+v, want positive", sz1)
		}

		label.Set("Copy Longer Payload")
		if err := host.Render(); err != nil {
			return err
		}
		sz2, err := host.FittingSize()
		if err != nil {
			return err
		}
		if sz2.Width <= sz1.Width {
			return fmt.Errorf("updated CopyButton width = %.1f, want > %.1f", sz2.Width, sz1.Width)
		}

		// Verify the underlying NSPasteboard selector round-trip on an isolated board.
		board := appkitbind.UniquePasteboard()
		if board == 0 {
			return fmt.Errorf("UniquePasteboard returned nil")
		}
		defer appkitbind.ReleasePasteboardGlobally(board)
		utf8Type := send(class("NSString"), "stringWithUTF8String:", "public.utf8-plain-text")
		const want = "swiftui-copy-test ☕"
		appkitbind.ClearPasteboard(board)
		if !appkitbind.SetPasteboardString(board, send(class("NSString"), "stringWithUTF8String:", want), utf8Type) {
			return fmt.Errorf("SetPasteboardString failed")
		}
		gotID := appkitbind.PasteboardString(board, utf8Type)
		if gotID == 0 {
			return fmt.Errorf("PasteboardString returned nil")
		}
		if got := objc.Send[string](gotID, objc.RegisterName("UTF8String")); got != want {
			return fmt.Errorf("pasteboard = %q, want %q", got, want)
		}
		return nil
	})
}

func TestPasteButton(t *testing.T) {
	runOnMain(t, func() error {
		if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return err
		}
		pasted := ui.NewState("")
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.VStack(
				ui.PasteButton("Paste Text", pasted.Binding().Set),
				ui.PasteButton("Paste Callback", func(s string) { pasted.Set(s) }),
				ui.PasteButton("No-op Paste", nil),
			)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size.Width <= 0 || size.Height <= 0 {
			return fmt.Errorf("PasteButton fitting size = %+v, want positive", size)
		}
		if err := host.Render(); err != nil {
			return err
		}
		return nil
	})
}
