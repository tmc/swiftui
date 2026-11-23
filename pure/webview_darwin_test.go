//go:build darwin && arm64

package pure_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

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
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		send(class("NSApplication"), "sharedApplication")
		pool := send(class("NSAutoreleasePool"), "new")
		defer send(pool, "drain")
		if invalid, err := ui.NewWebView("relative", ui.WebViewOptions{}); invalid != nil || err == nil {
			return fmt.Errorf("relative URL unexpectedly accepted: %v, %v", invalid, err)
		}
		w, err := ui.NewWebView(server.URL+"/second", ui.WebViewOptions{
			BackForwardGestures: true, MagnificationGestures: true, ClearUnderPageBackground: true,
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
		host, err := ui.NewHost(lib, func() ui.Viewable {
			if show {
				return ui.VStack(ui.Text("Browser"), w)
			}
			return ui.Text("Unmounted")
		})
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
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
		if !contains(findViews(root, "WKWebView"), view) || title() != "First" {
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
