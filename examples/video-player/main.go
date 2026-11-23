//go:build darwin

// Command video-player displays an AVPlayer in a native AppKit window.
//
// Usage:
//
//	go run . [url]
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const defaultURL = "https://devstreaming-cdn.apple.com/videos/streaming/examples/img_bipbop_adv_example_ts/master.m3u8"

type point struct{ X, Y float64 }
type size struct{ Width, Height float64 }
type rect struct {
	Origin point
	Size   size
}

const (
	viewWidthSizable  = 1 << 1
	viewMinYMargin    = 1 << 3
	viewHeightSizable = 1 << 4
	viewMinXMargin    = 1
)

var sel = objc.RegisterName

func init() { runtime.LockOSThread() }

func main() {
	url := defaultURL
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	if err := run(url); err != nil {
		log.Fatal(err)
	}
}

func run(url string) error {
	if err := loadFrameworks(); err != nil {
		return err
	}
	pool := newObject("NSAutoreleasePool")
	defer pool.Send(sel("drain"))

	app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	if app == 0 {
		return fmt.Errorf("get native application")
	}
	const regular = 0
	if objc.Send[int](app, sel("activationPolicy")) != regular &&
		!objc.Send[bool](app, sel("setActivationPolicy:"), regular) {
		return fmt.Errorf("set regular AppKit activation policy")
	}
	class, err := objc.RegisterClass("TMCVideoPlayerDemoDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"),
		Fn:  func(objc.ID, objc.SEL, objc.ID) bool { return true },
	}})
	if err != nil {
		return err
	}
	delegate := objc.ID(class).Send(sel("new"))
	defer delegate.Send(sel("release"))
	app.Send(sel("setDelegate:"), delegate)
	defer app.Send(sel("setDelegate:"), objc.ID(0))
	app.Send(sel("finishLaunching"))

	window, player, err := newPlaybackWindow(url)
	if err != nil {
		return err
	}
	defer window.Send(sel("release"))
	window.Send(sel("center"))
	window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	app.Send(sel("activateIgnoringOtherApps:"), true)
	player.Send(sel("play"))
	app.Send(sel("run"))
	return nil
}

func loadFrameworks() error {
	for _, name := range []string{"AppKit", "AVKit"} {
		image := "/System/Library/Frameworks/" + name + ".framework/" + name
		if _, err := purego.Dlopen(image, purego.RTLD_LAZY|purego.RTLD_LOCAL); err != nil {
			return fmt.Errorf("load %s: %w", name, err)
		}
	}
	return nil
}

func newPlaybackWindow(rawURL string) (window, player objc.ID, err error) {
	if rawURL == "" || strings.ContainsRune(rawURL, 0) {
		return 0, 0, fmt.Errorf("invalid video URL %q", rawURL)
	}
	url := objc.ID(objc.GetClass("NSURL")).Send(sel("URLWithString:"), nsString(rawURL))
	if url == 0 || url.Send(sel("scheme")) == 0 {
		return 0, 0, fmt.Errorf("invalid video URL %q", rawURL)
	}
	player = objc.ID(objc.GetClass("AVPlayer")).Send(sel("playerWithURL:"), url)
	if player == 0 {
		return 0, 0, fmt.Errorf("create AVPlayer for %q", rawURL)
	}

	// Titled, closable, miniaturizable, resizable, with buffered backing.
	window = objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")).Send(
		sel("initWithContentRect:styleMask:backing:defer:"),
		frame(0, 0, 800, 600), uint(15), uint(2), true,
	)
	if window == 0 {
		return 0, 0, fmt.Errorf("create video player window")
	}
	window.Send(sel("setTitle:"), nsString("Video Player"))
	window.Send(sel("setReleasedWhenClosed:"), false)
	window.Send(sel("setContentMinSize:"), size{640, 460})
	content := window.Send(sel("contentView"))

	title := label("Playback Demo", 21, true, frame(20, 548, 480, 32))
	addSubview(content, title, viewWidthSizable|viewMinYMargin)
	status := label("▶ Streaming", 12, false, frame(682, 551, 98, 24))
	status.Send(sel("setTextColor:"), objc.ID(objc.GetClass("NSColor")).Send(sel("systemGreenColor")))
	addSubview(content, status, viewMinXMargin|viewMinYMargin)
	detail := label("AVPlayer with native AVKit controls and live playback.", 13, false, frame(20, 520, 760, 24))
	detail.Send(sel("setTextColor:"), objc.ID(objc.GetClass("NSColor")).Send(sel("secondaryLabelColor")))
	addSubview(content, detail, viewWidthSizable|viewMinYMargin)

	box := newView("NSBox", frame(20, 88, 760, 420))
	box.Send(sel("setTitle:"), nsString("Player"))
	video := newView("AVPlayerView", frame(0, 0, 720, 400))
	if video == 0 {
		box.Send(sel("release"))
		window.Send(sel("release"))
		return 0, 0, fmt.Errorf("create native AVPlayerView")
	}
	video.Send(sel("setPlayer:"), player)
	const inlineControls = 1
	video.Send(sel("setControlsStyle:"), int(inlineControls))
	video.Send(sel("setShowsFullScreenToggleButton:"), true)
	video.Send(sel("setAutoresizingMask:"), uint(viewWidthSizable|viewHeightSizable))
	box.Send(sel("setContentView:"), video)
	video.Send(sel("release"))
	addSubview(content, box, viewWidthSizable|viewHeightSizable)
	box.Send(sel("release"))

	source := rawURL
	if i := strings.LastIndexByte(source, '/'); i >= 0 && i < len(source)-1 {
		source = source[i+1:]
	}
	cards := newView("NSStackView", frame(20, 16, 760, 60))
	cards.Send(sel("setOrientation:"), int(0)) // NSUserInterfaceLayoutOrientationHorizontal
	cards.Send(sel("setSpacing:"), float64(12))
	const fillEqually = 1
	cards.Send(sel("setDistribution:"), int(fillEqually))
	for _, card := range []struct{ title, value string }{
		{"Source", source},
		{"Transport", "Native AVKit controls"},
		{"Mode", "Autoplay on launch"},
	} {
		border := newView("NSBox", frame(0, 0, 240, 60))
		border.Send(sel("setTitle:"), nsString(card.title))
		field := label(card.value, 12, false, frame(4, 4, 216, 22))
		addSubview(border.Send(sel("contentView")), field, viewWidthSizable)
		cards.Send(sel("addArrangedSubview:"), border)
		border.Send(sel("heightAnchor")).Send(sel("constraintEqualToConstant:"), float64(58)).
			Send(sel("setActive:"), true)
		border.Send(sel("release"))
	}
	addSubview(content, cards, viewWidthSizable)
	cards.Send(sel("release"))
	return window, player, nil
}

func newObject(name string) objc.ID {
	return objc.ID(objc.GetClass(name)).Send(sel("new"))
}

func newView(name string, bounds rect) objc.ID {
	return objc.ID(objc.GetClass(name)).Send(sel("alloc")).Send(sel("initWithFrame:"), bounds)
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
}

func frame(x, y, width, height float64) rect {
	return rect{point{x, y}, size{width, height}}
}

func label(text string, points float64, bold bool, bounds rect) objc.ID {
	field := objc.ID(objc.GetClass("NSTextField")).Send(sel("labelWithString:"), nsString(text))
	fontSelector := "systemFontOfSize:"
	if bold {
		fontSelector = "boldSystemFontOfSize:"
	}
	font := objc.ID(objc.GetClass("NSFont")).Send(sel(fontSelector), points)
	field.Send(sel("setFont:"), font)
	field.Send(sel("setFrame:"), bounds)
	field.Send(sel("setLineBreakMode:"), int(4)) // NSLineBreakByTruncatingTail
	return field
}

func addSubview(parent, child objc.ID, mask uint) {
	child.Send(sel("setAutoresizingMask:"), mask)
	parent.Send(sel("addSubview:"), child)
}
