//go:build darwin && arm64

// Command web-browser embeds WebKit in a native SwiftUI window using the
// webkit overlay package, with SF Symbol toolbar controls, clipboard copy,
// native sharing, and a popover for live macOS 26 WebPage options.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/web-browser [url]
package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"strings"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/webkit"
)

const homeURL = "https://go.dev"

const (
	windowWidth  = 1040
	windowHeight = 740
)

func main() {
	address := homeURL
	if len(os.Args) > 1 {
		if resolved := normalizeAddress(os.Args[1]); resolved != "" {
			address = resolved
		}
	}
	ui.Main(func() {
		if err := run(address); err != nil {
			log.Fatal(err)
		}
	})
}

func normalizeAddress(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if u, err := url.Parse(s); err == nil && u.Scheme != "" && u.Host != "" {
		return u.String()
	}
	if strings.ContainsAny(s, " \t\n") || !strings.Contains(s, ".") {
		return "https://duckduckgo.com/?q=" + url.QueryEscape(s)
	}
	return "https://" + s
}

func run(address string) error {
	b, err := newBrowserApp(homeURL, address, ui.Available(ui.FeatureWebPage))
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := b.close(); closeErr != nil {
			log.Print(closeErr)
		}
	}()

	return ui.Run(ui.App{
		StandardMenus: true,
		Windows: []ui.WindowConfig{{
			ID:     "browser",
			Title:  "Web Browser",
			Width:  windowWidth,
			Height: windowHeight,
			Render: func() ui.Viewable { return b.view() },
		}},
	})
}

type browserApp struct {
	home    string
	page    *webkit.WebPage
	webView *webkit.WebView

	address        *ui.State[string]
	draft          *ui.State[string]
	status         *ui.State[string]
	showOptions    *ui.State[bool]
	backForward    *ui.State[bool]
	magnification  *ui.State[bool]
	linkPreviews   *ui.State[bool]
	fullscreen     *ui.State[bool]
	textSelection  *ui.State[bool]
	hideBackground *ui.State[bool]
}

func newBrowserApp(home, initial string, useWebPage bool) (*browserApp, error) {
	resolved := normalizeAddress(initial)
	if resolved == "" {
		resolved = home
	}

	b := &browserApp{
		home:           home,
		address:        ui.NewState(resolved),
		draft:          ui.NewState(resolved),
		status:         ui.NewState(resolved),
		showOptions:    ui.NewState(false),
		backForward:    ui.NewState(true),
		magnification:  ui.NewState(true),
		linkPreviews:   ui.NewState(true),
		fullscreen:     ui.NewState(true),
		textSelection:  ui.NewState(true),
		hideBackground: ui.NewState(false),
	}

	if useWebPage && ui.Available(ui.FeatureWebPage) {
		page, err := webkit.NewWebPageURL(resolved)
		if err != nil {
			return nil, fmt.Errorf("create WebPage: %w", err)
		}
		b.page = page
		return b, nil
	}

	webView, err := webkit.NewWebView(resolved, webkit.WebViewOptions{
		BackForwardGestures:   webkit.BehaviorEnabled,
		MagnificationGestures: webkit.BehaviorEnabled,
		LinkPreviews:          webkit.BehaviorEnabled,
		ElementFullscreen:     webkit.BehaviorEnabled,
		TextSelection:         webkit.BehaviorEnabled,
		ContentBackground:     webkit.VisibilityAutomatic,
	})
	if err != nil {
		return nil, fmt.Errorf("create WebView: %w", err)
	}
	b.webView = webView
	return b, nil
}

func (b *browserApp) close() error {
	var err error
	if b.page != nil {
		err = errors.Join(err, b.page.Close())
	}
	if b.webView != nil {
		err = errors.Join(err, b.webView.Close())
	}
	return err
}

func (b *browserApp) load(raw string) error {
	target := normalizeAddress(raw)
	if target == "" {
		return nil
	}
	var err error
	if b.page != nil {
		err = b.page.LoadURL(target)
	} else if b.webView != nil {
		err = b.webView.LoadURL(target)
	}
	if err != nil {
		b.status.Set("Error: " + err.Error())
		return err
	}
	b.address.Set(target)
	b.draft.Set(target)
	b.status.Set(target)
	return nil
}

func (b *browserApp) reload() error {
	var err error
	if b.page != nil {
		err = b.page.Reload()
	} else if b.webView != nil {
		err = b.webView.Reload()
	}
	if err != nil {
		b.status.Set("Error: " + err.Error())
		return err
	}
	b.status.Set("Reloaded " + b.address.Get())
	return nil
}

func (b *browserApp) goHome() error {
	return b.load(b.home)
}

func (b *browserApp) submit() error {
	return b.load(b.draft.Get())
}

func (b *browserApp) backendLabel() string {
	if b.page != nil {
		return "WebKit WebPage (macOS 26+)"
	}
	return "WKWebView"
}

func behaviorFor(enabled bool) webkit.Behavior {
	if enabled {
		return webkit.BehaviorEnabled
	}
	return webkit.BehaviorDisabled
}

func visibilityFor(hidden bool) webkit.Visibility {
	if hidden {
		return webkit.VisibilityHidden
	}
	return webkit.VisibilityAutomatic
}

func iconButton(symbol, help string, action func()) ui.View {
	return ui.ButtonView(ui.ImageSystem(symbol), action).
		ButtonStyle(ui.ButtonStyleBorderless).
		Help(help)
}

func (b *browserApp) optionsPopover() ui.View {
	return ui.VStack(
		ui.Text("WebPage Options").Font(ui.FontHeadline),
		ui.Toggle("Swipe Navigation", b.backForward.Binding()),
		ui.Toggle("Magnification", b.magnification.Binding()),
		ui.Toggle("Link Previews", b.linkPreviews.Binding()),
		ui.Toggle("Element Fullscreen", b.fullscreen.Binding()),
		ui.Toggle("Text Selection", b.textSelection.Binding()),
		ui.Toggle("Clear Background", b.hideBackground.Binding()),
	).Alignment(ui.HorizontalLeading).Spacing(8).Padding(14).MinFrame(200, 0)
}

func (b *browserApp) webContent() ui.View {
	if b.page != nil {
		return b.page.View().Apply(
			webkit.BackForwardGestures(behaviorFor(b.backForward.Get())),
			webkit.MagnificationGestures(behaviorFor(b.magnification.Get())),
			webkit.LinkPreviews(behaviorFor(b.linkPreviews.Get())),
			webkit.ElementFullscreen(behaviorFor(b.fullscreen.Get())),
			webkit.TextSelection(behaviorFor(b.textSelection.Get())),
			webkit.ContentBackground(visibilityFor(b.hideBackground.Get())),
		)
	}
	return b.webView.View()
}

func (b *browserApp) view() ui.View {
	current := b.address.Get()
	statusText := b.status.Get()

	header := ui.HStack(
		ui.Text("Browser").Font(ui.FontTitle2).FontWeight(ui.WeightBold),
		ui.Spacer(),
		ui.Label(b.backendLabel(), "safari.fill").
			Font(ui.FontCaption).
			ForegroundStyleNamed("secondary"),
	).Spacing(8)

	navItems := []ui.Viewable{
		iconButton("house", "Home", func() { _ = b.goHome() }),
		iconButton("arrow.clockwise", "Reload", func() { _ = b.reload() }),
		ui.TextFieldCallbacks("Search or enter URL", b.draft.Binding(), nil, func() {
			_ = b.submit()
		}).TextFieldStyle(ui.TextFieldStyleRoundedBorder),
		iconButton("arrow.right.circle.fill", "Go", func() { _ = b.submit() }),
		ui.CopyButton("Copy", current).ControlSize(ui.ControlSizeSmall).Help("Copy URL"),
		ui.ShareLink("Share", current).ControlSize(ui.ControlSizeSmall).Help("Share URL"),
	}
	if b.page != nil {
		navItems = append(navItems,
			iconButton("slider.horizontal.3", "WebPage Options", func() {
				ui.ToggleState(b.showOptions)
			}).Popover(b.showOptions.Binding(), b.optionsPopover()),
		)
	}
	navBar := ui.HStack(navItems...).Spacing(8)

	footer := ui.HStack(
		ui.Text("Address").Font(ui.FontCaption).ForegroundStyleNamed("secondary"),
		ui.Spacer(),
		ui.Text(statusText).Font(ui.FontCaption).ForegroundStyleNamed("secondary").LineLimit(1),
	).Spacing(8).PaddingEdges(ui.EdgeHorizontal, 16).PaddingEdges(ui.EdgeVertical, 8)

	return ui.VStack(
		ui.VStack(
			header,
			navBar,
		).Alignment(ui.HorizontalLeading).Spacing(8).PaddingEdges(ui.EdgeHorizontal, 16).PaddingEdges(ui.EdgeVertical, 10),
		ui.Divider(),
		b.webContent().MaxFrame(math.Inf(1), math.Inf(1)),
		ui.Divider(),
		footer,
	).Spacing(0).View
}
