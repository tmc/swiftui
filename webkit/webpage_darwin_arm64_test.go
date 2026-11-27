//go:build darwin && arm64

package webkit_test

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/internal/webpagebind"
	"github.com/tmc/swiftui/webkit"
)

func TestWebPageMainThread(t *testing.T) {
	if p, err := webkit.NewWebPage(); p != nil || !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("NewWebPage on worker = %v, %v", p, err)
	}
	if p, err := webkit.NewWebPageURL("https://example.com"); p != nil || !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("NewWebPageURL on worker = %v, %v", p, err)
	}
	if p, err := webkit.NewWebPageFromBorrowed(nil); p != nil || !errors.Is(err, ui.ErrMainThread) {
		t.Fatalf("NewWebPageFromBorrowed on worker = %v, %v", p, err)
	}
}

func TestWebPageBorrowAndHost(t *testing.T) {
	runOnMain(t, func() error {
		kit, err := webpagebind.Open()
		if err != nil {
			return err
		}
		defer kit.Close()
		cfg := kit.WebPageConfiguration().New()
		if cfg == nil {
			return kit.Err()
		}
		defer cfg.Close()
		raw := kit.WebPage().NewConfiguration(cfg)
		if raw == nil {
			return kit.Err()
		}
		defer raw.Close()
		if p, err := webkit.NewWebPageFromBorrowed(cfg.SwiftValue()); p != nil || err == nil {
			return fmt.Errorf("borrowed a non-page value")
		}
		if p, err := webkit.NewWebPageFromBorrowed(nil); p != nil || !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("nil borrow: %v", err)
		}
		rt, err := kit.SwiftLibrary().Runtime()
		if err != nil {
			return err
		}
		var ptr uintptr
		err = raw.SwiftValue().Borrow(func(src unsafe.Pointer) error {
			ptr = *(*uintptr)(src)
			return nil
		})
		if err != nil {
			return err
		}
		if n, err := rt.RetainCount(ptr); err != nil || n != 1 {
			return fmt.Errorf("initial retain count = %d, %v", n, err)
		}
		p, err := webkit.NewWebPageFromBorrowed(raw.SwiftValue())
		if err != nil {
			return err
		}
		defer p.Close()
		if n, err := rt.RetainCount(ptr); err != nil || n != 2 {
			return fmt.Errorf("borrow retain count = %d, %v", n, err)
		}
		if err := raw.Close(); err != nil {
			return err
		}
		if n, err := rt.RetainCount(ptr); err != nil || n != 1 {
			return fmt.Errorf("retain count after source close = %d, %v", n, err)
		}

		pool := send(class("NSAutoreleasePool"), "new")
		defer func() {
			if pool != 0 {
				send(pool, "drain")
			}
		}()
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		view := p.View()
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.VStack(ui.Text("Stock WebKit"), view.FrameSize(200, 100))
		})
		if err != nil {
			return err
		}
		defer host.Close()
		if _, err := host.FittingSize(); err != nil {
			return err
		}
		if n, err := rt.RetainCount(ptr); err != nil || n < 2 {
			return fmt.Errorf("mounted retain count = %d, %v", n, err)
		}
		// Keep one independently owned sentinel so retain sampling stays
		// valid even if the native host releases everything immediately.
		if _, err := rt.Retain(ptr); err != nil {
			return err
		}
		defer rt.Release(ptr)
		if err := p.Close(); err != nil {
			return err
		}
		if n, err := rt.RetainCount(ptr); err != nil || n < 2 {
			return fmt.Errorf("host retain count after Go owner close = %d, %v", n, err)
		}
		if err := host.Close(); err != nil {
			return err
		}
		send(pool, "drain")
		pool = 0
		deadline := time.Now().Add(2 * time.Second)
		for {
			n, err := rt.RetainCount(ptr)
			if err != nil {
				return err
			}
			if n == 1 {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("native WebView retained the page after host teardown: %d", n)
			}
			until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.01)
			send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		}
		if err := p.Close(); err != nil {
			return err
		}
		if err := p.Reload(); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("reload after close: %v", err)
		}
		if err := p.LoadURL("http://[:::"); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("load after close: %v", err)
		}
		scope := viewcore.NewScope(lib)
		defer scope.Close()
		if _, err := viewcore.MaterializeView(scope, view); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("materialize after close: %v", err)
		}
		return nil
	})
}

func TestWebPageNavigation(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var documents, markers atomic.Int32
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/page":
			documents.Add(1)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><title>WebPage fixture</title><img src='/parsed'>")
		case "/parsed":
			markers.Add(1)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})}
	defer server.Close()
	go server.Serve(ln)
	runOnMain(t, func() error {
		p, err := webkit.NewWebPage()
		if err != nil {
			return err
		}
		defer p.Close()
		pump := func() {
			until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.01)
			send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		}
		await := func(want int32) error {
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				if documents.Load() == want && markers.Load() == want {
					return nil
				}
				pump()
			}
			return fmt.Errorf("want %d document and parser requests, got %d and %d", want, documents.Load(), markers.Load())
		}
		if err := p.LoadURL("http://" + ln.Addr().String() + "/page\x00ignored"); err != nil {
			return err
		}
		if err := await(1); err != nil {
			return err
		}
		if err := p.Reload(); err != nil {
			return err
		}
		if err := await(2); err != nil {
			return err
		}
		if err := p.LoadURL("http://[:::"); err != nil {
			return err
		}
		pump()
		if documents.Load() != 2 || markers.Load() != 2 {
			return fmt.Errorf("invalid URL changed navigation")
		}
		return nil
	})
}

func TestWebPageURL(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var documents atomic.Int32
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/start" {
			documents.Add(1)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><title>Start</title><p>Loaded</p>")
			return
		}
		http.NotFound(w, r)
	})}
	defer server.Close()
	go server.Serve(ln)

	runOnMain(t, func() error {
		p, err := webkit.NewWebPageURL("http://" + ln.Addr().String() + "/start")
		if err != nil {
			return err
		}
		defer p.Close()
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) {
			if documents.Load() > 0 {
				return nil
			}
			until := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.01)
			send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", until)
		}
		return fmt.Errorf("NewWebPageURL did not request /start")
	})
}
