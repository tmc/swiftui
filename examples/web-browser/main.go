//go:build darwin

// Command web-browser embeds WebKit in a native AppKit window.
//
// Usage:
//
//	go run . [url]
package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const homeURL = "https://go.dev"

const (
	windowWidth   = 1000
	windowHeight  = 720
	margin        = 16
	footerHeight  = 34
	toolbarHeight = 90
)

type point struct{ X, Y float64 }
type size struct{ Width, Height float64 }
type rect struct {
	Origin point
	Size   size
}

const (
	widthSizable  = 1 << 1
	bottomMargin  = 1 << 3
	heightSizable = 1 << 4
	leftMargin    = 1
)

var sel = objc.RegisterName

func init() { runtime.LockOSThread() }

func main() {
	address := homeURL
	if len(os.Args) > 1 {
		if resolved := normalizeAddress(os.Args[1]); resolved != "" {
			address = resolved
		}
	}
	if err := run(address); err != nil {
		log.Fatal(err)
	}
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

var loadFrameworks = sync.OnceValue(func() error {
	for _, name := range []string{"AppKit", "WebKit"} {
		image := "/System/Library/Frameworks/" + name + ".framework/" + name
		if _, err := purego.Dlopen(image, purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return fmt.Errorf("load %s: %w", name, err)
		}
	}
	return nil
})

type browser struct {
	content, web, target objc.ID
	entry, status        objc.ID
	home                 string
	openExternal         func(objc.ID)
}

// Action targets and the application delegate run on AppKit's main thread.
var browsers = map[objc.ID]*browser{}

var targetClass = sync.OnceValues(func() (objc.Class, error) {
	return objc.RegisterClass("TMCWebBrowserActions", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool {
			return true
		}},
		{Cmd: sel("goHome:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if b := browsers[self]; b != nil {
				b.load(b.home)
			}
		}},
		{Cmd: sel("reloadPage:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if b := browsers[self]; b != nil {
				b.web.Send(sel("reload"))
			}
		}},
		{Cmd: sel("submitAddress:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if b := browsers[self]; b != nil {
				b.load(b.address())
			}
		}},
		{Cmd: sel("openExternal:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if b := browsers[self]; b != nil {
				if target := b.setAddress(b.address()); target != 0 {
					b.openExternal(target)
				}
			}
		}},
	})
})

func run(address string) error {
	if err := loadFrameworks(); err != nil {
		return err
	}
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	app := class("NSApplication").Send(sel("sharedApplication"))
	if app == 0 {
		return fmt.Errorf("get AppKit application")
	}
	const regular = 0
	if objc.Send[int](app, sel("activationPolicy")) != regular &&
		!objc.Send[bool](app, sel("setActivationPolicy:"), regular) {
		return fmt.Errorf("set regular AppKit activation policy")
	}

	b, err := newBrowser(homeURL, openURL, false)
	if err != nil {
		return err
	}
	defer b.close()
	app.Send(sel("setDelegate:"), b.target)
	defer app.Send(sel("setDelegate:"), objc.ID(0))
	app.Send(sel("finishLaunching"))

	window := class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		frame(0, 0, windowWidth, windowHeight), uint(15), uint(2), true)
	if window == 0 {
		return fmt.Errorf("create browser window")
	}
	defer window.Send(sel("release"))
	window.Send(sel("setReleasedWhenClosed:"), false)
	window.Send(sel("setTitle:"), nsString("Web Browser"))
	window.Send(sel("setContentMinSize:"), size{510, 360})
	window.Send(sel("setContentView:"), b.content)
	window.Send(sel("center"))
	window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	app.Send(sel("activateIgnoringOtherApps:"), true)
	b.load(address)
	app.Send(sel("run"))
	return nil
}

func newBrowser(home string, openExternal func(objc.ID), ephemeral bool) (*browser, error) {
	target, err := targetClass()
	if err != nil {
		return nil, err
	}
	content := class("NSView").Send(sel("alloc")).Send(sel("initWithFrame:"), frame(0, 0, windowWidth, windowHeight))
	config := class("WKWebViewConfiguration").Send(sel("new"))
	if ephemeral {
		config.Send(sel("setWebsiteDataStore:"), class("WKWebsiteDataStore").Send(sel("nonPersistentDataStore")))
	}
	web := class("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"),
		frame(0, footerHeight, windowWidth, windowHeight-footerHeight-toolbarHeight), config)
	config.Send(sel("release"))
	if content == 0 || web == 0 {
		web.Send(sel("release"))
		content.Send(sel("release"))
		return nil, fmt.Errorf("create WebKit content")
	}
	actions := objc.ID(target).Send(sel("new"))
	if actions == 0 {
		web.Send(sel("release"))
		content.Send(sel("release"))
		return nil, fmt.Errorf("create browser action target")
	}
	b := &browser{content: content, web: web, target: actions, home: home, openExternal: openExternal}
	browsers[b.target] = b
	web.Send(sel("setAllowsBackForwardNavigationGestures:"), true)
	web.Send(sel("setAllowsMagnification:"), true)
	web.Send(sel("setUnderPageBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
	addView(content, web, widthSizable|heightSizable)
	addSeparator(content, windowHeight-toolbarHeight, widthSizable|bottomMargin)
	addSeparator(content, footerHeight, widthSizable)

	title := label("Browser", 20, frame(margin, windowHeight-38, 130, 25))
	title.Send(sel("setFont:"), class("NSFont").Send(sel("boldSystemFontOfSize:"), float64(20)))
	addView(content, title, bottomMargin)
	safari := class("NSImage").Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), nsString("safari.fill"), nsString(""))
	if safari != 0 {
		icon := class("NSImageView").Send(sel("imageViewWithImage:"), safari)
		icon.Send(sel("setFrame:"), frame(windowWidth-185, windowHeight-31, 14, 14))
		addView(content, icon, bottomMargin|leftMargin)
	}
	detail := label("Embedded WKWebView", 12, frame(windowWidth-165, windowHeight-35, 149, 21))
	detail.Send(sel("setTextColor:"), class("NSColor").Send(sel("secondaryLabelColor")))
	addView(content, detail, bottomMargin|leftMargin)

	b.addButton("Home", "house", "goHome:", frame(margin, windowHeight-73, 30, 26), bottomMargin)
	b.addButton("Reload", "arrow.clockwise", "reloadPage:", frame(margin+36, windowHeight-73, 30, 26), bottomMargin)
	b.entry = class("NSTextField").Send(sel("textFieldWithString:"), nsString(""))
	b.entry.Send(sel("setFrame:"), frame(margin+74, windowHeight-73, windowWidth-224, 26))
	b.entry.Send(sel("setPlaceholderString:"), nsString("Search or enter URL"))
	b.entry.Send(sel("setTarget:"), b.target)
	b.entry.Send(sel("setAction:"), sel("submitAddress:"))
	b.entry.Send(sel("cell")).Send(sel("setSendsActionOnEndEditing:"), false)
	addView(content, b.entry, bottomMargin|widthSizable)
	b.addButton("Open in Safari", "", "openExternal:", frame(windowWidth-126, windowHeight-73, 110, 26), bottomMargin|leftMargin)

	footer := label("Address", 12, frame(margin, 6, 62, 20))
	footer.Send(sel("setTextColor:"), class("NSColor").Send(sel("secondaryLabelColor")))
	addView(content, footer, 0)
	b.status = label("", 12, frame(86, 6, windowWidth-102, 20))
	b.status.Send(sel("setTextColor:"), class("NSColor").Send(sel("secondaryLabelColor")))
	b.status.Send(sel("setAlignment:"), int(2))
	b.status.Send(sel("setLineBreakMode:"), int(4))
	addView(content, b.status, widthSizable)
	return b, nil
}

func (b *browser) close() {
	delete(browsers, b.target)
	b.web.Send(sel("stopLoading"))
	b.entry.Send(sel("setTarget:"), objc.ID(0))
	b.content.Send(sel("release"))
	b.web.Send(sel("release"))
	b.target.Send(sel("release"))
}

func (b *browser) address() string {
	return objc.Send[string](b.entry.Send(sel("stringValue")), sel("UTF8String"))
}

func (b *browser) setAddress(raw string) objc.ID {
	address := normalizeAddress(raw)
	if address == "" {
		return 0
	}
	text := nsString(address)
	url := class("NSURL").Send(sel("URLWithString:"), text)
	if url != 0 {
		b.entry.Send(sel("setStringValue:"), text)
		b.status.Send(sel("setStringValue:"), text)
	}
	return url
}

func (b *browser) load(raw string) {
	if url := b.setAddress(raw); url != 0 {
		request := class("NSURLRequest").Send(sel("requestWithURL:"), url)
		b.web.Send(sel("loadRequest:"), request)
	}
}

func openURL(url objc.ID) {
	class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openURL:"), url)
}

func (b *browser) addButton(title, symbol, action string, bounds rect, mask uint) {
	button := class("NSButton").Send(sel("buttonWithTitle:target:action:"), nsString(title), b.target, sel(action))
	button.Send(sel("setFrame:"), bounds)
	if symbol != "" {
		image := class("NSImage").Send(sel("imageWithSystemSymbolName:accessibilityDescription:"), nsString(symbol), nsString(title))
		if image != 0 {
			button.Send(sel("setImage:"), image)
			button.Send(sel("setImagePosition:"), uint(1))
			button.Send(sel("setBordered:"), false)
		}
		button.Send(sel("setToolTip:"), nsString(title))
	}
	addView(b.content, button, mask)
}

func label(text string, fontSize float64, bounds rect) objc.ID {
	label := class("NSTextField").Send(sel("labelWithString:"), nsString(text))
	label.Send(sel("setFont:"), class("NSFont").Send(sel("systemFontOfSize:"), fontSize))
	label.Send(sel("setFrame:"), bounds)
	return label
}

func addSeparator(parent objc.ID, y float64, mask uint) {
	line := class("NSBox").Send(sel("alloc")).Send(sel("initWithFrame:"), frame(0, y, windowWidth, 1))
	const separator = 2
	line.Send(sel("setBoxType:"), separator)
	addView(parent, line, mask)
	line.Send(sel("release"))
}

func addView(parent, child objc.ID, mask uint) {
	child.Send(sel("setAutoresizingMask:"), mask)
	parent.Send(sel("addSubview:"), child)
}

func frame(x, y, width, height float64) rect {
	return rect{point{x, y}, size{width, height}}
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func nsString(s string) objc.ID {
	return class("NSString").Send(sel("stringWithUTF8String:"), s)
}
