//go:build darwin && arm64

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-onMain:
			work()
		case result := <-done:
			os.Exit(result)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	onMain <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeAddress(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{" \n ", ""},
		{" https://example.test/path?q=go ", "https://example.test/path?q=go"},
		{"example.test/path", "https://example.test/path"},
		{"apple go", "https://duckduckgo.com/?q=apple+go"},
		{"apple", "https://duckduckgo.com/?q=apple"},
	} {
		if got := normalizeAddress(tc.input); got != tc.want {
			t.Errorf("normalizeAddress(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestWebBrowserViewRender(t *testing.T) {
	runOnMain(t, func() error {
		b, err := newBrowserApp(homeURL, homeURL, ui.Available(ui.FeatureWebPage))
		if err != nil {
			return err
		}
		defer b.close()

		show := true
		host, err := ui.NewHost(func() ui.Viewable {
			if !show {
				return ui.Empty()
			}
			return b.view().FrameSize(windowWidth, windowHeight)
		})
		if err != nil {
			return err
		}
		defer host.Close()

		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if size != (ui.Size{Width: windowWidth, Height: windowHeight}) {
			return fmt.Errorf("browser view fitting size = %v, want {%g %g}", size, float64(windowWidth), float64(windowHeight))
		}

		// Exercise all 6 webkit modifier toggles through a live SwiftUI update.
		b.backForward.Set(false)
		b.magnification.Set(false)
		b.linkPreviews.Set(false)
		b.fullscreen.Set(false)
		b.textSelection.Set(false)
		b.hideBackground.Set(true)
		if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
			return fmt.Errorf("RenderIfDirty after modifier toggle = (%v, %v)", rendered, err)
		}

		// Verify the options popover content renders cleanly on its own.
		popoverHost, err := ui.NewHost(func() ui.Viewable { return b.optionsPopover() })
		if err != nil {
			return err
		}
		defer popoverHost.Close()
		popSize, err := popoverHost.FittingSize()
		if err != nil {
			return err
		}
		if popSize.Width < 200 || popSize.Height <= 0 {
			return fmt.Errorf("options popover fitting size = %v, want width >= 200 and height > 0", popSize)
		}

		show = false
		return host.Render()
	})
}

func TestWebBrowserNavigation(t *testing.T) {
	visits := map[string]*atomic.Int32{
		"/start":  new(atomic.Int32),
		"/second": new(atomic.Int32),
		"/home":   new(atomic.Int32),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits := visits[r.URL.Path]
		if hits == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "<!doctype html><title>%s</title><p>browser fixture</p>", strings.TrimPrefix(r.URL.Path, "/"))
		hits.Add(1)
	}))
	defer server.Close()

	runOnMain(t, func() error {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
		defer pool.Send(objc.RegisterName("drain"))
		objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))

		b, err := newBrowserApp(server.URL+"/home", server.URL+"/start", false)
		if err != nil {
			return err
		}
		defer b.close()

		show := true
		host, err := ui.NewHost(func() ui.Viewable {
			if !show {
				return ui.Empty()
			}
			return b.view().FrameSize(windowWidth, windowHeight)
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
			return fmt.Errorf("found %d WKWebViews, want 1", len(views))
		}
		web := views[0]

		if err := waitTitle(web, "start", 1, visits["/start"]); err != nil {
			return err
		}
		if got := b.status.Get(); got != server.URL+"/start" {
			return fmt.Errorf("status = %q, want %q", got, server.URL+"/start")
		}

		b.draft.Set(" " + server.URL + "/second ")
		if err := b.submit(); err != nil {
			return err
		}
		if err := waitTitle(web, "second", 1, visits["/second"]); err != nil {
			return err
		}

		if err := b.reload(); err != nil {
			return err
		}
		if err := waitTitle(web, "second", 2, visits["/second"]); err != nil {
			return err
		}

		if err := b.goHome(); err != nil {
			return err
		}
		if err := waitTitle(web, "home", 1, visits["/home"]); err != nil {
			return err
		}

		show = false
		if err := host.Render(); err != nil {
			return err
		}
		waitUntil(func() bool { return len(findViews(root, "WKWebView")) == 0 })
		return nil
	})
}

func findViews(root objc.ID, name string) []objc.ID {
	var out []objc.ID
	if objc.Send[bool](root, objc.RegisterName("isKindOfClass:"), objc.ID(objc.GetClass(name))) {
		out = append(out, root)
	}
	subs := root.Send(objc.RegisterName("subviews"))
	count := objc.Send[uint](subs, objc.RegisterName("count"))
	for i := range count {
		out = append(out, findViews(subs.Send(objc.RegisterName("objectAtIndex:"), i), name)...)
	}
	return out
}

func goString(id objc.ID) string {
	return objc.Send[string](id, objc.RegisterName("UTF8String"))
}

func waitUntil(check func() bool) bool {
	loop := objc.ID(objc.GetClass("NSRunLoop")).Send(objc.RegisterName("currentRunLoop"))
	deadline := time.Now().Add(7 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return true
		}
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
		until := objc.ID(objc.GetClass("NSDate")).Send(objc.RegisterName("dateWithTimeIntervalSinceNow:"), 0.025)
		loop.Send(objc.RegisterName("runUntilDate:"), until)
		pool.Send(objc.RegisterName("drain"))
	}
	return check()
}

func waitTitle(web objc.ID, want string, requests int32, visits *atomic.Int32) error {
	ok := waitUntil(func() bool {
		title := goString(web.Send(objc.RegisterName("title")))
		return title == want && visits.Load() >= requests && !objc.Send[bool](web, objc.RegisterName("isLoading"))
	})
	if !ok {
		return fmt.Errorf("WebKit title = %q after %d requests, want %q after %d",
			goString(web.Send(objc.RegisterName("title"))), visits.Load(), want, requests)
	}
	return nil
}
