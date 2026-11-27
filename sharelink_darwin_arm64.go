//go:build darwin && arm64

package swiftui

import (
	"net/url"
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
)

// ShareLink returns a [Button] that presents macOS's native
// NSSharingServicePicker for item when tapped. Absolute URLs are shared as
// NSURL objects; all other non-empty strings are shared as plain text.
func ShareLink(title, item string) View {
	return Button(title, func() {
		showSharingPicker(item)
	})
}

func showSharingPicker(item string) {
	if err := loadPanelAppKit(); err != nil {
		return
	}
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))

	obj := shareItemObject(item)
	if obj == 0 {
		return
	}
	items := objc.ID(objc.GetClass("NSArray")).Send(sel("arrayWithObject:"), obj)
	if items == 0 {
		return
	}
	view := shareAnchorView()
	if view == 0 {
		return
	}
	picker := appkitbind.InitSharingServicePicker(
		objc.ID(objc.GetClass("NSSharingServicePicker")).Send(sel("alloc")),
		items,
	)
	if picker == 0 {
		return
	}
	defer picker.Send(sel("release"))

	const nsRectEdgeMinY = 1
	rect := appkitbind.CGRect{
		Origin: appkitbind.CGPoint{X: 1, Y: 1},
		Size:   appkitbind.CGSize{Width: 1, Height: 1},
	}
	appkitbind.ShowSharingServicePicker(picker, rect, view, nsRectEdgeMinY)
}

func shareItemObject(item string) objc.ID {
	clean, _, _ := strings.Cut(item, "\x00")
	if clean == "" {
		return 0
	}
	str := panelString(clean)
	if u, err := url.Parse(clean); err == nil && u.IsAbs() {
		if nsurl := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("URLWithString:"), str); nsurl != 0 {
			return nsurl
		}
	}
	return str
}

func shareAnchorView() objc.ID {
	app := sharedApplication()
	if app == 0 {
		return 0
	}
	sel := objc.RegisterName
	for _, selector := range []string{"keyWindow", "mainWindow"} {
		if win := app.Send(sel(selector)); win != 0 {
			if view := win.Send(sel("contentView")); view != 0 {
				return view
			}
		}
	}
	return 0
}
