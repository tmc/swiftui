//go:build darwin

// Package native owns AppKit Quick Look preview views. Applications can
// attach them to their existing AppKit windows and supply their own event loop.
package native

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	// ErrMainThread reports an operation outside the AppKit main thread.
	ErrMainThread = errors.New("Quick Look must run on the macOS main thread")
	// ErrClosed reports a zero or closed preview.
	ErrClosed = errors.New("Quick Look preview is closed")
	// ErrInUse reports that Close was called inside a WithNSView callback.
	ErrInUse = errors.New("Quick Look preview is borrowed")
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
		return fmt.Errorf("check Quick Look thread: %w", err)
	}
	if check() == 0 {
		return ErrMainThread
	}
	return nil
}

var loadQuickLook = sync.OnceValue(func() error {
	const path = "/System/Library/Frameworks/QuickLookUI.framework/Versions/A/QuickLookUI"
	// Quick Look keeps its native classes registered for the lifetime of
	// the process. Keep the image mapped for every live preview.
	_, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	return err
})

// Preview owns a Quick Look view and the local file URL it displays. Call
// its methods on the macOS main thread and call Close when finished. Copies
// of a Preview share its ownership and close state.
type Preview struct{ s *state }

type state struct {
	item, view objc.ID
	borrows    int
}

type rect struct{ X, Y, Width, Height float64 }

var sel = objc.RegisterName

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

// Open creates an active Quick Look view for an existing path. It does not
// create or show a window. The caller must keep the file accessible until Close.
func Open(path string) (*Preview, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return nil, err
	}
	if path == "" || !utf8.ValidString(path) || strings.ContainsRune(path, 0) {
		return nil, fmt.Errorf("invalid Quick Look path %q", path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve Quick Look path: %w", err)
	}
	if _, err := os.Stat(absolute); err != nil {
		return nil, fmt.Errorf("stat Quick Look path: %w", err)
	}
	if err := loadQuickLook(); err != nil {
		return nil, fmt.Errorf("load Quick Look UI: %w", err)
	}

	text := class("NSString").Send(sel("alloc")).Send(sel("initWithUTF8String:"), absolute)
	if text == 0 {
		return nil, fmt.Errorf("create Quick Look file path")
	}
	defer text.Send(sel("release"))
	item := class("NSURL").Send(sel("alloc")).Send(sel("initFileURLWithPath:"), text)
	if item == 0 {
		return nil, fmt.Errorf("create Quick Look file URL")
	}
	view := class("QLPreviewView").Send(sel("alloc")).Send(sel("initWithFrame:"), rect{})
	if view == 0 {
		item.Send(sel("release"))
		return nil, fmt.Errorf("create Quick Look preview view")
	}
	view.Send(sel("setShouldCloseWithWindow:"), false)
	view.Send(sel("setPreviewItem:"), item)
	return &Preview{&state{item: item, view: view}}, nil
}

// WithNSView borrows the native NSView during fn. AppKit containers can
// retain it when attaching it. Close still ends previewing.
func (p *Preview) WithNSView(fn func(objc.ID) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := requireMain(); err != nil {
		return err
	}
	if p == nil || p.s == nil || p.s.view == 0 {
		return ErrClosed
	}
	if fn == nil {
		return fmt.Errorf("borrow Quick Look view: nil callback")
	}
	p.s.borrows++
	defer func() { p.s.borrows-- }()
	return fn(p.s.view)
}

// SetActive sets or clears the preview item. A suspended preview can be
// reactivated with the same file, for example when reopening a panel.
func (p *Preview) SetActive(active bool) error {
	return p.WithNSView(func(view objc.ID) error {
		var item objc.ID
		if active {
			item = p.s.item
		}
		view.Send(sel("setPreviewItem:"), item)
		return nil
	})
}

// Close clears the preview item and releases the owned native objects.
// It is idempotent and must be called on the macOS main thread.
func (p *Preview) Close() error {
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
	item, view := s.item, s.view
	s.item, s.view = 0, 0
	if view != 0 {
		view.Send(sel("setPreviewItem:"), objc.ID(0))
		view.Send(sel("close"))
		view.Send(sel("release"))
		item.Send(sel("release"))
	}
	return nil
}
