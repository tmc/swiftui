//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftmainloop"
)

// WebViewOptions configures a native WKWebView before its first navigation.
type WebViewOptions struct {
	BackForwardGestures   bool
	MagnificationGestures bool
	// ClearUnderPageBackground sets WebKit's under-page color to clear.
	// A page's own CSS background still applies.
	ClearUnderPageBackground bool
}

// WebView is a view description with its own native WKWebView. Use it in one
// mounted SwiftUI hierarchy at a time. Call its methods on the macOS main thread.
type WebView struct {
	adapter *NativeView
	native  objc.ID
	target  string
	closed  bool
}

var openWebKit = sync.OnceValues(func() (uintptr, error) {
	return purego.Dlopen("/System/Library/Frameworks/WebKit.framework/WebKit", purego.RTLD_NOW|purego.RTLD_LOCAL)
})

// NewWebView creates a native WebKit view description. A nonempty initial
// address is loaded when SwiftUI mounts it.
func NewWebView(address string, opts WebViewOptions) (*WebView, error) {
	if !swiftmainloop.OnMainThread() {
		return nil, fmt.Errorf("swiftui: WebView: %w", ErrMainThread)
	}
	if address != "" {
		parsed, err := parseWebAddress(address)
		if err != nil {
			return nil, err
		}
		address = parsed
	}
	if _, err := openWebKit(); err != nil {
		return nil, fmt.Errorf("swiftui: open WebKit: %w", err)
	}
	w := &WebView{target: address}
	view, err := NewNativeView(NativeViewCallbacks[objc.ID]{
		Make: func() (objc.ID, error) { return w.mount(opts) },
		Dismantle: func(id objc.ID) {
			if w.native == id {
				w.native = 0
				id.Send(objc.RegisterName("stopLoading"))
			}
		},
	})
	if err != nil {
		return nil, err
	}
	w.adapter = view
	return w, nil
}

func (w *WebView) view() View { return w.adapter.view() }

// LoadURL navigates to an absolute URL. If the view is not yet mounted, it
// remembers the most recently requested address for its next mount.
func (w *WebView) LoadURL(address string) error {
	if err := w.ready(); err != nil {
		return err
	}
	target, err := parseWebAddress(address)
	if err != nil {
		return err
	}
	if w.native != 0 {
		if err := loadWebAddress(w.native, target); err != nil {
			return err
		}
	}
	w.target = target
	return nil
}

// Reload reloads the mounted page. Before mount it leaves the pending
// navigation unchanged.
func (w *WebView) Reload() error {
	if err := w.ready(); err != nil {
		return err
	}
	if w.native != 0 {
		w.native.Send(objc.RegisterName("reload"))
	}
	return nil
}

// Err returns the first error during native view creation.
func (w *WebView) Err() error {
	if err := w.ready(); err != nil {
		return err
	}
	return w.adapter.Err()
}

// Close releases callbacks after SwiftUI unmounts the WebView. It is
// idempotent. Closing a mounted WebView returns an error and may be retried.
func (w *WebView) Close() error {
	if w == nil || w.closed {
		return nil
	}
	if err := w.ready(); err != nil {
		return err
	}
	if err := w.adapter.Close(); err != nil {
		return err
	}
	w.closed = true
	return nil
}

func (w *WebView) ready() error {
	if w == nil || w.adapter == nil || w.closed {
		return swiftgo.ErrClosed
	}
	if !swiftmainloop.OnMainThread() {
		return fmt.Errorf("swiftui: WebView: %w", ErrMainThread)
	}
	return nil
}

func (w *WebView) mount(opts WebViewOptions) (objc.ID, error) {
	if w.native != 0 {
		return 0, fmt.Errorf("swiftui: WebView already mounted")
	}
	config := objc.ID(objc.GetClass("WKWebViewConfiguration")).Send(objc.RegisterName("new"))
	if config == 0 {
		return 0, fmt.Errorf("swiftui: could not create WKWebViewConfiguration")
	}
	defer config.Send(objc.RegisterName("release"))
	type rect struct{ X, Y, Width, Height float64 }
	view := objc.ID(objc.GetClass("WKWebView")).Send(objc.RegisterName("alloc")).Send(
		objc.RegisterName("initWithFrame:configuration:"), rect{}, config)
	if view == 0 {
		return 0, fmt.Errorf("swiftui: could not create WKWebView")
	}
	view.Send(objc.RegisterName("setAllowsBackForwardNavigationGestures:"), opts.BackForwardGestures)
	view.Send(objc.RegisterName("setAllowsMagnification:"), opts.MagnificationGestures)
	if opts.ClearUnderPageBackground {
		clear := objc.ID(objc.GetClass("NSColor")).Send(objc.RegisterName("clearColor"))
		view.Send(objc.RegisterName("setUnderPageBackgroundColor:"), clear)
	}
	if w.target != "" {
		if err := loadWebAddress(view, w.target); err != nil {
			view.Send(objc.RegisterName("release"))
			return 0, err
		}
	}
	w.native = view
	return view, nil
}

func parseWebAddress(address string) (string, error) {
	if strings.IndexByte(address, 0) >= 0 {
		return "", fmt.Errorf("swiftui: WebView address contains NUL")
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("swiftui: parse WebView address: %w", err)
	}
	if !u.IsAbs() {
		return "", fmt.Errorf("swiftui: WebView address must be absolute")
	}
	return u.String(), nil
}

func loadWebAddress(view objc.ID, address string) error {
	str := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), address)
	u := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("URLWithString:"), str)
	if u == 0 {
		return fmt.Errorf("swiftui: could not create WebView URL")
	}
	req := objc.ID(objc.GetClass("NSURLRequest")).Send(objc.RegisterName("requestWithURL:"), u)
	if req == 0 {
		return fmt.Errorf("swiftui: could not create WebView request")
	}
	if view.Send(objc.RegisterName("loadRequest:"), req) == 0 {
		return fmt.Errorf("swiftui: WebView rejected the navigation")
	}
	return nil
}
