//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
)

func TestAppKitSelectors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "résumé.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 3)))
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("write image: %v, %v", err, closeErr)
	}
	runOnMain(t, func() error {
		_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			return err
		}
		sel := objc.RegisterName
		class := func(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
		pool := class("NSAutoreleasePool").Send(sel("new"))
		defer pool.Send(sel("drain"))
		str := func(s string) objc.ID {
			return class("NSString").Send(sel("stringWithUTF8String:"), s)
		}
		text := func(s objc.ID) string { return objc.Send[string](s, sel("UTF8String")) }
		array := func(object objc.ID) objc.ID {
			return class("NSArray").Send(sel("arrayWithObject:"), object)
		}
		if appkitbind.WindowFrame(0) != (appkitbind.CGRect{}) || appkitbind.ImageSize(0) != (appkitbind.CGSize{}) ||
			appkitbind.PasteboardString(0, 0) != 0 || appkitbind.WindowIsVisible(0) {
			return fmt.Errorf("nil receiver did not produce zero values")
		}
		appkitbind.SetWindowContentSize(0, appkitbind.CGSize{Width: 2, Height: 3})

		img := appkitbind.InitImageWithContentsOfFile(class("NSImage").Send(sel("alloc")), str(path))
		if img == 0 {
			return fmt.Errorf("open image at %q", path)
		}
		defer img.Send(sel("release"))
		if got := appkitbind.ImageSize(img); got != (appkitbind.CGSize{Width: 2, Height: 3}) {
			return fmt.Errorf("image size = %+v, want 2 by 3", got)
		}
		if appkitbind.InitImageWithContentsOfFile(class("NSImage").Send(sel("alloc")), str(path+".missing")) != 0 {
			return fmt.Errorf("opening a missing image returned an object")
		}

		board := appkitbind.UniquePasteboard()
		if board == 0 {
			return fmt.Errorf("create a unique pasteboard")
		}
		defer appkitbind.ReleasePasteboardGlobally(board)
		typ := str("public.utf8-plain-text")
		appkitbind.ClearPasteboard(board)
		if appkitbind.PasteboardString(board, typ) != 0 {
			return fmt.Errorf("empty pasteboard returned a string")
		}
		const want = "résumé ☕"
		if !appkitbind.SetPasteboardString(board, str(want), typ) || text(appkitbind.PasteboardString(board, typ)) != want {
			return fmt.Errorf("pasteboard did not round-trip Unicode text")
		}
		url := class("NSURL").Send(sel("fileURLWithPath:"), str(path))
		appkitbind.ClearPasteboard(board)
		if !appkitbind.WritePasteboardObjects(board, array(url)) {
			return fmt.Errorf("write URL to pasteboard")
		}
		urls := appkitbind.ReadPasteboardObjects(board, array(class("NSURL")), 0)
		if objc.Send[uint](urls, sel("count")) != 1 {
			return fmt.Errorf("expected one URL from pasteboard")
		}
		got := urls.Send(sel("objectAtIndex:"), uint(0))
		gotInfo, err := os.Stat(text(got.Send(sel("path"))))
		if err != nil {
			return err
		}
		wantInfo, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !os.SameFile(gotInfo, wantInfo) {
			return fmt.Errorf("pasteboard URL points at a different file")
		}

		picker := appkitbind.InitSharingServicePicker(class("NSSharingServicePicker").Send(sel("alloc")), array(url))
		if picker == 0 {
			return fmt.Errorf("create sharing service picker with a URL")
		}
		picker.Send(sel("release"))
		return nil
	})
}
