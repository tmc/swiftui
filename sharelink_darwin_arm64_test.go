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

func TestShareLink(t *testing.T) {
	runOnMain(t, func() error {
		if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return err
		}
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")

		host, err := ui.NewHost(func() ui.Viewable {
			return ui.VStack(
				ui.ShareLink("Share URL", "https://example.com"),
				ui.ShareLink("Share Text", "hello world"),
				ui.ShareLink("Share Empty", ""),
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
			return fmt.Errorf("ShareLink fitting size = %+v, want positive", size)
		}
		if err := host.Render(); err != nil {
			return err
		}

		// Verify NSSharingServicePicker construction with both URL and text items.
		urlStr := send(class("NSString"), "stringWithUTF8String:", "https://example.com")
		nsurl := send(class("NSURL"), "URLWithString:", urlStr)
		if nsurl == 0 {
			return fmt.Errorf("NSURL creation failed")
		}
		for _, item := range []objc.ID{nsurl, send(class("NSString"), "stringWithUTF8String:", "hello world")} {
			arr := send(class("NSArray"), "arrayWithObject:", item)
			picker := appkitbind.InitSharingServicePicker(send(class("NSSharingServicePicker"), "alloc"), arr)
			if picker == 0 {
				return fmt.Errorf("InitSharingServicePicker returned nil")
			}
			send(picker, "release")
		}
		return nil
	})
}
