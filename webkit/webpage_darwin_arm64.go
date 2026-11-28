//go:build darwin && arm64

package webkit

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/mainthread"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/internal/webpagebind"
	"github.com/tmc/swiftui/internal/webpagefoundation"
)

const webPageViewImage = "/System/Library/Frameworks/_WebKit_SwiftUI.framework/_WebKit_SwiftUI"

// WebPage owns a Swift WebKit page and exposes a composable [swiftui.View]
// via [WebPage.View]. All page operations and view materialization require
// the macOS main thread. Requires macOS 26. Construct it with [NewWebPage],
// [NewWebPageURL], or [NewWebPageFromBorrowed].
type WebPage struct {
	kit        *webpagebind.Library
	foundation *webpagefoundation.Library
	page       *webpagebind.WebPage
}

// NewWebPage creates a WebKit page with its default configuration.
// Requires macOS 26.
func NewWebPage() (*WebPage, error) {
	return openWebPage(func(kit *webpagebind.Library) (*webpagebind.WebPage, error) {
		cfg := kit.WebPageConfiguration().New()
		if cfg == nil {
			return nil, nonNilErr(kit.Err(), swiftgo.ErrClosed)
		}
		defer cfg.Close()
		page := kit.WebPage().NewConfiguration(cfg)
		if page == nil {
			return nil, nonNilErr(kit.Err(), swiftgo.ErrClosed)
		}
		return page, nil
	})
}

// NewWebPageURL creates a WebKit page with its default configuration and loads
// address. An address Foundation cannot parse leaves the page unloaded.
// Requires macOS 26.
func NewWebPageURL(address string) (*WebPage, error) {
	p, err := NewWebPage()
	if err != nil {
		return nil, err
	}
	if err := p.LoadURL(address); err != nil {
		_ = p.Close()
		return nil, err
	}
	return p, nil
}

// NewWebPageFromBorrowed retains a copy of the native WebKit.WebPage
// reference held by value. The caller retains ownership of value.
// Requires macOS 26.
func NewWebPageFromBorrowed(value *swiftgo.Value) (*WebPage, error) {
	return openWebPage(func(kit *webpagebind.Library) (*webpagebind.WebPage, error) {
		return copyWebPage(kit, value)
	})
}

func openWebPage(makePage func(*webpagebind.Library) (*webpagebind.WebPage, error)) (*WebPage, error) {
	if !mainthread.OnMain() {
		return nil, fmt.Errorf("webkit: WebPage: %w", swiftui.ErrMainThread)
	}
	if !swiftui.Available(swiftui.FeatureWebPage) {
		return nil, fmt.Errorf("webkit: WebPage: %w", swiftui.ErrUnavailable)
	}
	kit, err := webpagebind.Open()
	if err != nil {
		return nil, fmt.Errorf("webkit: open WebKit for WebPage (macOS 26 or later): %w", err)
	}
	rt, err := kit.SwiftLibrary().Runtime()
	if err != nil {
		kit.Close()
		return nil, fmt.Errorf("webkit: WebPage runtime: %w", err)
	}
	foundation, err := webpagefoundation.Open(swiftgo.WithRuntime(rt))
	if err != nil {
		kit.Close()
		return nil, fmt.Errorf("webkit: open Foundation for WebPage: %w", err)
	}
	page, err := makePage(kit)
	if err != nil || page == nil {
		if page != nil {
			_ = page.Close()
		}
		foundation.Close()
		kit.Close()
		return nil, fmt.Errorf("webkit: initialize WebPage: %w", nonNilErr(err, swiftgo.ErrClosed))
	}
	return &WebPage{kit: kit, foundation: foundation, page: page}, nil
}

// LoadURL loads address using Foundation URL(string:) and the default
// URLRequest configuration. An address Foundation cannot parse leaves the
// page unchanged. The native navigation sequence is discarded.
func (p *WebPage) LoadURL(address string) error {
	if err := p.ready(); err != nil {
		return err
	}
	url, err := p.foundation.URL().NewString(webPageCString(address))
	if errors.Is(err, swiftgo.ErrInitFailed) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("webkit: WebPage URL: %w", err)
	}
	defer url.Close()
	source := p.foundation.URLRequest().NewURL(url)
	if source == nil {
		return fmt.Errorf("webkit: WebPage request: %w", nonNilErr(p.foundation.Err(), swiftgo.ErrClosed))
	}
	defer source.Close()
	raw, err := viewcore.CopySwiftValue(p.kit.SwiftLibrary(), source.SwiftValue())
	if err != nil {
		return fmt.Errorf("webkit: WebPage request: %w", err)
	}
	request, err := p.kit.URLRequest().AdoptSwiftValue(raw)
	if err != nil {
		raw.Close()
		return fmt.Errorf("webkit: WebPage request: %w", err)
	}
	result, err := p.page.Load(request)
	closeRequest := request.Close()
	if err != nil {
		return fmt.Errorf("webkit: WebPage load: %w", errors.Join(err, closeRequest))
	}
	return errors.Join(closeRequest, result.Close())
}

// Reload reloads the current page.
func (p *WebPage) Reload() error {
	if err := p.ready(); err != nil {
		return err
	}
	result, err := p.page.Reload(false)
	if err != nil {
		return fmt.Errorf("webkit: WebPage reload: %w", err)
	}
	return result.Close()
}

// Close releases this wrapper's page reference. Already materialized views
// keep their own native references. Close is idempotent on the main thread.
func (p *WebPage) Close() error {
	if !mainthread.OnMain() {
		return fmt.Errorf("webkit: WebPage: %w", swiftui.ErrMainThread)
	}
	if p == nil || p.page == nil {
		return nil
	}
	err := errors.Join(p.page.Close(), p.foundation.Close(), p.kit.Close())
	p.page, p.foundation, p.kit = nil, nil, nil
	return err
}

func (p *WebPage) ready() error {
	if !mainthread.OnMain() {
		return fmt.Errorf("webkit: WebPage: %w", swiftui.ErrMainThread)
	}
	if p == nil || p.page == nil || p.kit.Closed() {
		return fmt.Errorf("webkit: WebPage: %w", swiftgo.ErrClosed)
	}
	return nil
}

// View returns a composable SwiftUI WebView backed by this page. Use a page
// in one mounted hierarchy at a time. A fresh materialization after Close
// reports swiftgo.ErrClosed.
func (p *WebPage) View() swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := p.ready(); err != nil {
			return nil, err
		}
		rt, err := p.kit.SwiftLibrary().Runtime()
		if err != nil {
			return nil, fmt.Errorf("webkit: WebPage runtime: %w", err)
		}
		overlay, err := webpagebind.OpenPath(webPageViewImage, swiftgo.WithRuntime(rt))
		if err != nil {
			return nil, fmt.Errorf("webkit: open SwiftUI WebView overlay: %w", err)
		}
		defer overlay.Close()
		page, err := copyWebPage(overlay, p.page.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("webkit: WebPage copy: %w", err)
		}
		defer page.Close()
		view := overlay.WebView().NewPage(page)
		if view == nil {
			return nil, fmt.Errorf("webkit: WebPage view: %w", nonNilErr(overlay.Err(), swiftgo.ErrClosed))
		}
		defer view.Close()
		result, err := viewcore.CopySwiftValue(s.SwiftLibrary(), view.SwiftValue())
		if err != nil {
			return nil, fmt.Errorf("webkit: WebPage view: %w", err)
		}
		s.Track(result)
		return viewcore.SwiftValue{Value: result}, nil
	})
}

func nonNilErr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

func copyWebPage(kit *webpagebind.Library, source *swiftgo.Value) (*webpagebind.WebPage, error) {
	if source == nil || !source.Type().Valid() {
		return nil, swiftgo.ErrClosed
	}
	typ, err := kit.WebPage().SwiftType()
	if err != nil {
		return nil, err
	}
	if source.Type().Pointer() != typ.Pointer() {
		return nil, fmt.Errorf("webkit: expected a WebKit.WebPage value")
	}
	copied, err := viewcore.CopySwiftValue(kit.SwiftLibrary(), source)
	if err != nil {
		return nil, err
	}
	page, err := kit.WebPage().AdoptSwiftValue(copied)
	if err != nil {
		copied.Close()
	}
	return page, err
}

// webPageCString matches Swift String(cString:) at the legacy input boundary.
func webPageCString(s string) string {
	s, _, _ = strings.Cut(s, "\x00")
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			for n < len(s) && !utf8.FullRuneInString(s[:n]) && !utf8.FullRuneInString(s[:n+1]) {
				n++
			}
		}
		b.WriteRune(r)
		s = s[n:]
	}
	return b.String()
}
