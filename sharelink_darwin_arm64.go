//go:build darwin && arm64

package swiftui

import (
	"net/url"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
)

// ShareLink returns a [Button] that presents macOS's native
// NSSharingServicePicker for item when tapped. Absolute URLs are shared as
// NSURL objects; all other non-empty strings are shared as plain text.
// Presentation is best-effort: if AppKit cannot be loaded, item is empty, or
// no key or main window is available as an anchor, tapping the button is a
// no-op.
func ShareLink(title, item string) View {
	return Button(title, func() {
		showSharingPicker(item)
	})
}

var (
	sharePickerMu            sync.Mutex
	activeSharePickers       = make(map[objc.ID]objc.ID) // delegate -> retained picker
	sharePickerDelegateClass = sync.OnceValues(registerSharePickerDelegate)
)

func registerSharePickerDelegate() (objc.Class, error) {
	sel := objc.RegisterName
	return objc.RegisterClass("TMCPureSwiftUISharePickerDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("sharingServicePicker:didChooseSharingService:"), Fn: func(delegate objc.ID, _ objc.SEL, picker objc.ID, _ objc.ID) {
			finishSharingPicker(delegate, picker)
		}},
	})
}

func finishSharingPicker(delegate, picker objc.ID) {
	sharePickerMu.Lock()
	tracked, ok := activeSharePickers[delegate]
	if ok {
		delete(activeSharePickers, delegate)
	}
	sharePickerMu.Unlock()
	if !ok {
		return
	}
	sel := objc.RegisterName
	if tracked == 0 {
		tracked = picker
	}
	if tracked != 0 {
		tracked.Send(sel("setDelegate:"), objc.ID(0))
		tracked.Send(sel("release"))
	}
	delegate.Send(sel("release"))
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
	class, err := sharePickerDelegateClass()
	if err != nil {
		picker.Send(sel("release"))
		return
	}
	delegate := objc.ID(class).Send(sel("new"))
	if delegate == 0 {
		picker.Send(sel("release"))
		return
	}
	sharePickerMu.Lock()
	activeSharePickers[delegate] = picker
	sharePickerMu.Unlock()
	picker.Send(sel("setDelegate:"), delegate)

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
