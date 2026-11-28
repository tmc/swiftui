//go:build darwin && arm64

package webkit

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/mainthread"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// WebViewOptions configures a native WKWebView before its first navigation.
// The zero value leaves all WebKit defaults unchanged.
type WebViewOptions struct {
	// BackForwardGestures controls whether users can swipe through navigation history.
	// BehaviorAutomatic leaves WebKit's default unchanged.
	BackForwardGestures Behavior
	// MagnificationGestures controls whether users can zoom with gestures.
	// BehaviorAutomatic leaves WebKit's default unchanged.
	MagnificationGestures Behavior
	// ContentBackground controls the visibility of WebKit's under-page background.
	// VisibilityHidden sets WebKit's under-page color to clear; a page's own CSS
	// background still applies. VisibilityAutomatic leaves WebKit's default unchanged.
	ContentBackground Visibility
	// LinkPreviews controls whether link previews are allowed.
	// BehaviorAutomatic leaves WebKit's default unchanged.
	LinkPreviews Behavior
	// ElementFullscreen controls whether web elements can enter fullscreen.
	// BehaviorAutomatic leaves WebKit's default unchanged.
	ElementFullscreen Behavior
	// TextSelection controls whether users can select text in the web view.
	// BehaviorAutomatic leaves WebKit's default unchanged.
	TextSelection Behavior
}

// WebView is a view description with its own native WKWebView. Use it in one
// mounted SwiftUI hierarchy at a time. Call its methods on the macOS main thread.
type WebView struct {
	adapter *swiftui.NativeView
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
	if !mainthread.OnMain() {
		return nil, fmt.Errorf("webkit: WebView: %w", swiftui.ErrMainThread)
	}
	for _, b := range []Behavior{
		opts.BackForwardGestures,
		opts.MagnificationGestures,
		opts.LinkPreviews,
		opts.ElementFullscreen,
		opts.TextSelection,
	} {
		if b > BehaviorDisabled {
			return nil, fmt.Errorf("webkit: invalid behavior %d", b)
		}
	}
	if opts.ContentBackground > VisibilityHidden {
		return nil, fmt.Errorf("webkit: invalid visibility %d", opts.ContentBackground)
	}
	if address != "" {
		parsed, err := parseWebAddress(address)
		if err != nil {
			return nil, err
		}
		address = parsed
	}
	if _, err := openWebKit(); err != nil {
		return nil, fmt.Errorf("webkit: open WebKit: %w", err)
	}
	w := &WebView{target: address}
	view, err := swiftui.NewNativeView(swiftui.NativeViewCallbacks[objc.ID]{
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

// View returns a composable SwiftUI view backed by this WebView.
func (w *WebView) View() swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := w.ready(); err != nil {
			return nil, err
		}
		return viewcore.MaterializeView(s, w.adapter)
	})
}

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
	if !mainthread.OnMain() {
		return fmt.Errorf("webkit: WebView: %w", swiftui.ErrMainThread)
	}
	if w == nil || w.adapter == nil || w.closed {
		return nil
	}
	if err := w.adapter.Close(); err != nil {
		return err
	}
	w.closed = true
	return nil
}

func (w *WebView) ready() error {
	if !mainthread.OnMain() {
		return fmt.Errorf("webkit: WebView: %w", swiftui.ErrMainThread)
	}
	if w == nil || w.adapter == nil || w.closed {
		return fmt.Errorf("webkit: WebView: %w", swiftgo.ErrClosed)
	}
	return nil
}

func (w *WebView) mount(opts WebViewOptions) (objc.ID, error) {
	if w.native != 0 {
		return 0, fmt.Errorf("webkit: WebView already mounted")
	}
	config := objc.ID(objc.GetClass("WKWebViewConfiguration")).Send(objc.RegisterName("new"))
	if config == 0 {
		return 0, fmt.Errorf("webkit: could not create WKWebViewConfiguration")
	}
	defer config.Send(objc.RegisterName("release"))
	if prefs := config.Send(objc.RegisterName("preferences")); prefs != 0 {
		if opts.ElementFullscreen != BehaviorAutomatic {
			prefs.Send(objc.RegisterName("setElementFullscreenEnabled:"), opts.ElementFullscreen == BehaviorEnabled)
		}
		if opts.TextSelection != BehaviorAutomatic {
			prefs.Send(objc.RegisterName("setTextInteractionEnabled:"), opts.TextSelection == BehaviorEnabled)
		}
	}
	type rect struct{ X, Y, Width, Height float64 }
	view := objc.ID(objc.GetClass("WKWebView")).Send(objc.RegisterName("alloc")).Send(
		objc.RegisterName("initWithFrame:configuration:"), rect{}, config)
	if view == 0 {
		return 0, fmt.Errorf("webkit: could not create WKWebView")
	}
	if opts.BackForwardGestures != BehaviorAutomatic {
		view.Send(objc.RegisterName("setAllowsBackForwardNavigationGestures:"), opts.BackForwardGestures == BehaviorEnabled)
	}
	if opts.MagnificationGestures != BehaviorAutomatic {
		view.Send(objc.RegisterName("setAllowsMagnification:"), opts.MagnificationGestures == BehaviorEnabled)
	}
	if opts.LinkPreviews != BehaviorAutomatic {
		view.Send(objc.RegisterName("setAllowsLinkPreview:"), opts.LinkPreviews == BehaviorEnabled)
	}
	if opts.ContentBackground == VisibilityHidden {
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
		return "", fmt.Errorf("webkit: WebView address contains NUL")
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("webkit: parse WebView address: %w", err)
	}
	if !u.IsAbs() {
		return "", fmt.Errorf("webkit: WebView address must be absolute")
	}
	return u.String(), nil
}

func loadWebAddress(view objc.ID, address string) error {
	str := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), address)
	u := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("URLWithString:"), str)
	if u == 0 {
		return fmt.Errorf("webkit: could not create WebView URL")
	}
	req := objc.ID(objc.GetClass("NSURLRequest")).Send(objc.RegisterName("requestWithURL:"), u)
	if req == 0 {
		return fmt.Errorf("webkit: could not create WebView request")
	}
	if view.Send(objc.RegisterName("loadRequest:"), req) == 0 {
		return fmt.Errorf("webkit: WebView rejected the navigation")
	}
	return nil
}
