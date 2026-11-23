//go:build darwin

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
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

func TestNativeBrowserNavigation(t *testing.T) {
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

	done := make(chan error, 1)
	onMain <- func() {
		done <- verifyNativeNavigation(server.URL, visits)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func verifyNativeNavigation(base string, visits map[string]*atomic.Int32) error {
	if err := loadFrameworks(); err != nil {
		return err
	}
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	class("NSApplication").Send(sel("sharedApplication"))
	var external string
	b, err := newBrowser(base+"/home", func(target objc.ID) {
		external = goString(target.Send(sel("absoluteString")))
	}, true)
	if err != nil {
		return err
	}
	defer b.close()
	back := objc.Send[bool](b.web, sel("allowsBackForwardNavigationGestures"))
	zoom := objc.Send[bool](b.web, sel("allowsMagnification"))
	color := b.web.Send(sel("underPageBackgroundColor"))
	alpha := objc.Send[float64](color, sel("alphaComponent"))
	if !back || !zoom || color == 0 || alpha != 0 {
		return fmt.Errorf("WebKit settings: back=%t zoom=%t background alpha=%g", back, zoom, alpha)
	}

	b.load(base + "/start")
	if err := waitTitle(b, "start", 1, visits["/start"]); err != nil {
		return err
	}
	if got := goString(b.status.Send(sel("stringValue"))); got != base+"/start" {
		return fmt.Errorf("status address = %q", got)
	}
	b.entry.Send(sel("setStringValue:"), nsString(" "+base+"/second "))
	b.entry.Send(sel("sendAction:to:"), b.entry.Send(sel("action")), b.entry.Send(sel("target")))
	if err := waitTitle(b, "second", 1, visits["/second"]); err != nil {
		return err
	}
	if err := click(b, "reloadPage:"); err != nil {
		return err
	}
	if err := waitTitle(b, "second", 2, visits["/second"]); err != nil {
		return err
	}
	if err := click(b, "goHome:"); err != nil {
		return err
	}
	if err := waitTitle(b, "home", 1, visits["/home"]); err != nil {
		return err
	}
	b.entry.Send(sel("setStringValue:"), nsString(" "+base+"/external "))
	if err := click(b, "openExternal:"); err != nil {
		return err
	}
	if external != base+"/external" || b.address() != external ||
		goString(b.status.Send(sel("stringValue"))) != external {
		return fmt.Errorf("external action = %q, address = %q", external, b.address())
	}
	if got := goString(b.web.Send(sel("URL")).Send(sel("absoluteString"))); got != base+"/home" {
		return fmt.Errorf("external action changed the embedded view URL to %q", got)
	}
	return nil
}

func goString(object objc.ID) string { return objc.Send[string](object, sel("UTF8String")) }

func waitTitle(b *browser, want string, requests int32, visits *atomic.Int32) error {
	loop := class("NSRunLoop").Send(sel("currentRunLoop"))
	deadline := time.Now().Add(7 * time.Second)
	for time.Now().Before(deadline) {
		title := goString(b.web.Send(sel("title")))
		if title == want && visits.Load() >= requests && !objc.Send[bool](b.web, sel("isLoading")) {
			return nil
		}
		pool := class("NSAutoreleasePool").Send(sel("new"))
		until := class("NSDate").Send(sel("dateWithTimeIntervalSinceNow:"), 0.025)
		loop.Send(sel("runUntilDate:"), until)
		pool.Send(sel("drain"))
	}
	return fmt.Errorf("WebKit title = %q after %d requests, want %q after %d",
		goString(b.web.Send(sel("title"))), visits.Load(), want, requests)
}

func click(b *browser, action string) error {
	children := b.content.Send(sel("subviews"))
	count := objc.Send[uint](children, sel("count"))
	for index := uint(0); index < count; index++ {
		child := children.Send(sel("objectAtIndex:"), index)
		if objc.Send[bool](child, sel("isKindOfClass:"), objc.GetClass("NSButton")) &&
			objc.Send[objc.SEL](child, sel("action")) == sel(action) {
			child.Send(sel("performClick:"), objc.ID(0))
			return nil
		}
	}
	return fmt.Errorf("missing browser button for %s", action)
}
