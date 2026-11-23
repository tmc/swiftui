//go:build darwin

// Package native provides owned AppKit AVKit player views for macOS.
package native

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	// ErrMainThread reports an operation outside the AppKit main thread.
	ErrMainThread = errors.New("AVKit must run on the macOS main thread")
	// ErrClosed reports a zero or closed player.
	ErrClosed = errors.New("AVKit player is closed")
	// ErrInUse reports that Close was called inside a WithNSView callback.
	ErrInUse = errors.New("AVKit player view is borrowed")
)

var isMain = sync.OnceValues(func() (func() int32, error) {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		return nil, err
	}
	var mainThread func() int32
	purego.RegisterFunc(&mainThread, addr)
	return mainThread, nil
})

func requireMain() error {
	check, err := isMain()
	if err != nil {
		return fmt.Errorf("check AVKit thread: %w", err)
	}
	if check() == 0 {
		return ErrMainThread
	}
	return nil
}

var loadAVKit = sync.OnceValue(func() error {
	const path = "/System/Library/Frameworks/AVKit.framework/AVKit"
	// The stock framework's Objective-C classes stay registered.
	_, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	return err
})

// Player owns an AVPlayer and its AppKit AVPlayerView. Call its methods on
// the macOS main thread and call Close when finished. Copies share one owner.
type Player struct{ s *state }

type state struct {
	player, view objc.ID
	borrows      int
}

type rect struct{ X, Y, Width, Height float64 }

var sel = objc.RegisterName

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

// Open creates a paused player for an absolute media URL, including a file URL.
// Its AppKit view has native inline controls and a full-screen button. Open
// does not create a window or wait for the media to load.
func Open(rawURL string) (*Player, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return nil, err
	}
	if rawURL == "" || !utf8.ValidString(rawURL) || strings.ContainsRune(rawURL, 0) {
		return nil, fmt.Errorf("invalid video URL %q", rawURL)
	}
	if err := loadAVKit(); err != nil {
		return nil, fmt.Errorf("load AVKit: %w", err)
	}
	text := class("NSString").Send(sel("alloc")).Send(sel("initWithUTF8String:"), rawURL)
	if text == 0 {
		return nil, fmt.Errorf("create video URL string")
	}
	defer text.Send(sel("release"))
	url := class("NSURL").Send(sel("alloc")).Send(sel("initWithString:"), text)
	defer url.Send(sel("release"))
	if url == 0 || url.Send(sel("scheme")) == 0 {
		return nil, fmt.Errorf("invalid video URL %q", rawURL)
	}
	player := class("AVPlayer").Send(sel("alloc")).Send(sel("initWithURL:"), url)
	if player == 0 {
		return nil, fmt.Errorf("create AVPlayer for %q", rawURL)
	}
	view := class("AVPlayerView").Send(sel("alloc")).Send(sel("initWithFrame:"), rect{})
	if view == 0 {
		player.Send(sel("release"))
		return nil, fmt.Errorf("create AVPlayerView")
	}
	const inline = 1
	view.Send(sel("setPlayer:"), player)
	view.Send(sel("setControlsStyle:"), inline)
	view.Send(sel("setShowsFullScreenToggleButton:"), true)
	return &Player{&state{player: player, view: view}}, nil
}

// WithNSView borrows the native AVPlayerView during fn. An AppKit container
// can retain it when attaching it. Close still stops and detaches the player.
func (p *Player) WithNSView(fn func(objc.ID) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return err
	}
	if p == nil || p.s == nil || p.s.view == 0 {
		return ErrClosed
	}
	if fn == nil {
		return fmt.Errorf("borrow AVKit view: nil callback")
	}
	p.s.borrows++
	defer func() { p.s.borrows-- }()
	return fn(p.s.view)
}

// Play requests playback.
func (p *Player) Play() error { return p.transport("play") }

// Pause stops advancing playback without replacing the item.
func (p *Player) Pause() error { return p.transport("pause") }

func (p *Player) transport(action string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return err
	}
	if p == nil || p.s == nil || p.s.player == 0 {
		return ErrClosed
	}
	p.s.player.Send(sel(action))
	return nil
}

// Close pauses playback, clears the media item and releases both objects.
// It is idempotent and must be called on the macOS main thread.
func (p *Player) Close() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return err
	}
	if p == nil || p.s == nil {
		return nil
	}
	s := p.s
	if s.borrows != 0 {
		return ErrInUse
	}
	player, view := s.player, s.view
	s.player, s.view = 0, 0
	if player != 0 {
		player.Send(sel("pause"))
		view.Send(sel("setPlayer:"), objc.ID(0))
		player.Send(sel("replaceCurrentItemWithPlayerItem:"), objc.ID(0))
		view.Send(sel("release"))
		player.Send(sel("release"))
	}
	return nil
}
