//go:build darwin && arm64

package webkit_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/webkit"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	// Pin goroutine 1 to the macOS main OS thread for @MainActor AppKit/SwiftUI calls.
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() {
		done <- m.Run()
	}()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func send(id objc.ID, sel string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(sel), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func findViews(root objc.ID, name string) []objc.ID {
	var out []objc.ID
	if objc.Send[bool](root, objc.RegisterName("isKindOfClass:"), class(name)) {
		out = append(out, root)
	}
	subs := send(root, "subviews")
	n := objc.Send[uint](subs, objc.RegisterName("count"))
	for i := range n {
		out = append(out, findViews(send(subs, "objectAtIndex:", i), name)...)
	}
	return out
}

func TestWebViewNavigationAndLifetime(t *testing.T) {
	var first, second atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/first":
			first.Add(1)
			fmt.Fprint(w, "<!doctype html><title>First</title><p>First page</p>")
		case "/second":
			second.Add(1)
			fmt.Fprint(w, "<!doctype html><title>Second</title><p>Second page</p>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	runOnMain(t, func() error {
		send(class("NSApplication"), "sharedApplication")
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		if invalid, err := webkit.NewWebView("relative", webkit.WebViewOptions{}); invalid != nil || err == nil {
			return fmt.Errorf("relative URL unexpectedly accepted: %v, %v", invalid, err)
		}
		if invalid, err := webkit.NewWebView("", webkit.WebViewOptions{BackForwardGestures: webkit.Behavior(99)}); invalid != nil || err == nil {
			return fmt.Errorf("invalid back/forward behavior unexpectedly accepted: %v, %v", invalid, err)
		}
		if invalid, err := webkit.NewWebView("", webkit.WebViewOptions{MagnificationGestures: webkit.Behavior(99)}); invalid != nil || err == nil {
			return fmt.Errorf("invalid magnification behavior unexpectedly accepted: %v, %v", invalid, err)
		}
		if invalid, err := webkit.NewWebView("", webkit.WebViewOptions{LinkPreviews: webkit.Behavior(99)}); invalid != nil || err == nil {
			return fmt.Errorf("invalid behavior unexpectedly accepted: %v, %v", invalid, err)
		}
		if invalid, err := webkit.NewWebView("", webkit.WebViewOptions{ContentBackground: webkit.Visibility(99)}); invalid != nil || err == nil {
			return fmt.Errorf("invalid visibility unexpectedly accepted: %v, %v", invalid, err)
		}
		w, err := webkit.NewWebView(server.URL+"/second", webkit.WebViewOptions{
			BackForwardGestures:   webkit.BehaviorEnabled,
			MagnificationGestures: webkit.BehaviorEnabled,
			ContentBackground:     webkit.VisibilityHidden,
			LinkPreviews:          webkit.BehaviorDisabled,
			ElementFullscreen:     webkit.BehaviorEnabled,
			TextSelection:         webkit.BehaviorDisabled,
		})
		if err != nil {
			return err
		}
		defer w.Close()
		if err := w.LoadURL(server.URL + "/first"); err != nil {
			return err
		}
		if err := w.Reload(); err != nil {
			return err
		}
		if first.Load() != 0 || second.Load() != 0 {
			return fmt.Errorf("premature navigation before mounting")
		}
		show := true
		host, err := ui.NewHost(func() ui.Viewable {
			if show {
				return ui.VStack(ui.Text("Browser"), w.View())
			}
			return ui.Text("Unmounted")
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := host.NSView()
		if err != nil {
			return err
		}
		views := findViews(root, "WKWebView")
		if len(views) != 1 {
			return fmt.Errorf("found %d WKWebViews, want one", len(views))
		}
		view := views[0]
		if !objc.Send[bool](view, objc.RegisterName("allowsBackForwardNavigationGestures")) ||
			!objc.Send[bool](view, objc.RegisterName("allowsMagnification")) {
			return fmt.Errorf("native WebKit options were not applied")
		}
		if objc.Send[bool](view, objc.RegisterName("allowsLinkPreview")) {
			return fmt.Errorf("native WebKit allowsLinkPreview = true, want false")
		}
		prefs := send(send(view, "configuration"), "preferences")
		if prefs == 0 {
			return fmt.Errorf("native WebKit preferences missing")
		}
		if !objc.Send[bool](prefs, objc.RegisterName("isElementFullscreenEnabled")) {
			return fmt.Errorf("native WebKit isElementFullscreenEnabled = false, want true")
		}
		if objc.Send[bool](prefs, objc.RegisterName("isTextInteractionEnabled")) {
			return fmt.Errorf("native WebKit isTextInteractionEnabled = true, want false")
		}
		if color := send(view, "underPageBackgroundColor"); color == 0 ||
			objc.Send[float64](color, objc.RegisterName("alphaComponent")) != 0 {
			return fmt.Errorf("native WebKit under-page color is not clear")
		}
		wait := func(check func() bool) bool {
			until := time.Now().Add(8 * time.Second)
			loop := send(class("NSRunLoop"), "currentRunLoop")
			for time.Now().Before(until) {
				if check() {
					return true
				}
				tick := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.02)
				send(loop, "runUntilDate:", tick)
			}
			return check()
		}
		title := func() string {
			name := send(view, "title")
			return objc.Send[string](name, objc.RegisterName("UTF8String"))
		}
		if !wait(func() bool { return first.Load() > 0 && title() == "First" }) || second.Load() != 0 {
			return fmt.Errorf("queued first navigation failed: requests=%d/%d title=%q", first.Load(), second.Load(), title())
		}
		if err := host.Render(); err != nil {
			return err
		}
		if !slices.Contains(findViews(root, "WKWebView"), view) || title() != "First" {
			return fmt.Errorf("SwiftUI update replaced the browser")
		}
		if err := w.Close(); err == nil {
			return fmt.Errorf("closed browser while mounted")
		}
		if err := w.LoadURL(server.URL + "/second"); err != nil {
			return err
		}
		if !wait(func() bool { return second.Load() > 0 && title() == "Second" }) {
			return fmt.Errorf("second navigation failed: requests=%d title=%q", second.Load(), title())
		}
		start := second.Load()
		if err := w.Reload(); err != nil {
			return err
		}
		if !wait(func() bool {
			return second.Load() > start && title() == "Second" &&
				!objc.Send[bool](view, objc.RegisterName("isLoading"))
		}) {
			return fmt.Errorf("reload did not issue a second request")
		}
		show = false
		if err := host.Render(); err != nil {
			return err
		}
		if !wait(func() bool { return len(findViews(root, "WKWebView")) == 0 }) {
			return fmt.Errorf("SwiftUI did not remove the native browser")
		}
		if err := w.Err(); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		if err := w.LoadURL(server.URL + "/first"); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("closed browser navigation error = %v", err)
		}
		return w.Close()
	})
}

func TestWebViewMainThreadAndZeroValue(t *testing.T) {
	var nilView *webkit.WebView
	if err := nilView.Close(); !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("nil WebView.Close off main = %v, want ErrMainThread", err)
	}
	zero := &webkit.WebView{}
	if err := zero.Close(); !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("zero WebView.Close off main = %v, want ErrMainThread", err)
	}
	if _, err := webkit.NewWebView("", webkit.WebViewOptions{}); !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("NewWebView off main = %v, want ErrMainThread", err)
	}

	var lib *swiftuibind.Library
	runOnMain(t, func() error {
		var err error
		lib, err = swiftuibind.Open()
		if err != nil {
			return err
		}
		if err := nilView.Close(); err != nil {
			return fmt.Errorf("nil WebView.Close on main = %v, want nil", err)
		}
		if err := zero.Close(); err != nil {
			return fmt.Errorf("zero WebView.Close on main = %v, want nil", err)
		}
		return nil
	})
	defer func() {
		runOnMain(t, func() error { return lib.Close() })
	}()

	scope := viewcore.NewScope(lib)
	defer scope.Close()
	if _, err := viewcore.MaterializeView(scope, zero.View()); !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("WebView.View materialize off main = %v, want ErrMainThread", err)
	}
}
