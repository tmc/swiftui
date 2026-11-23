package swiftui

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func openFilePanel(opts OpenPanelOptions) (paths []string, accepted bool, err error) {
	err = runFilePanel(func() error {
		panel := newOpenPanel(opts)
		if panel == 0 {
			return fmt.Errorf("swiftui: create open panel")
		}
		ok, err := panelAccepted(panel)
		if err != nil || !ok {
			return err
		}
		paths = panelPaths(panel.Send(objc.RegisterName("URLs")))
		if len(paths) == 0 {
			return fmt.Errorf("swiftui: open panel returned no file paths")
		}
		accepted = true
		return nil
	})
	return
}

func saveFilePanel(opts SavePanelOptions) (path string, accepted bool, err error) {
	err = runFilePanel(func() error {
		panel := newSavePanel(opts)
		if panel == 0 {
			return fmt.Errorf("swiftui: create save panel")
		}
		ok, err := panelAccepted(panel)
		if err != nil || !ok {
			return err
		}
		path = panelURLPath(panel.Send(objc.RegisterName("URL")))
		if path == "" {
			return fmt.Errorf("swiftui: save panel returned no file path")
		}
		accepted = true
		return nil
	})
	return
}

// Keep AppKit loaded for its Objective-C classes. This path works without
// resolving any symbols from the SwiftUI bridge.
var loadPanelAppKit = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

var panelMainThread = sync.OnceValues(func() (func() int32, error) {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "pthread_main_np")
	if err != nil {
		return nil, err
	}
	var onMain func() int32
	purego.RegisterFunc(&onMain, addr)
	return onMain, nil
})

var panelDispatchID atomic.Uint64
var panelTasks sync.Map

var panelMainQueue = sync.OnceValues(func() (func(uintptr), error) {
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return nil, err
	}
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "dispatch_async_f")
	if err != nil {
		return nil, err
	}
	var dispatch func(uintptr, uintptr, uintptr)
	purego.RegisterFunc(&dispatch, addr)
	callback := purego.NewCallback(func(id uintptr) {
		if run, ok := panelTasks.LoadAndDelete(id); ok {
			run.(func())()
		}
	})
	return func(id uintptr) { dispatch(queue, id, callback) }, nil
})

func runFilePanel(run func() error) error {
	if err := loadPanelAppKit(); err != nil {
		return err
	}
	onMain, err := panelMainThread()
	if err != nil {
		return err
	}
	modal := func() error {
		sel := objc.RegisterName
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
		defer pool.Send(sel("drain"))
		if objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication")) == 0 {
			return fmt.Errorf("swiftui: get AppKit application for file panel")
		}
		return run()
	}
	runtime.LockOSThread()
	if onMain() != 0 {
		defer runtime.UnlockOSThread()
		return modal()
	}
	runtime.UnlockOSThread()
	dispatch, err := panelMainQueue()
	if err != nil {
		return err
	}
	id := uintptr(panelDispatchID.Add(1))
	done := make(chan error, 1)
	panelTasks.Store(id, func() { done <- modal() })
	dispatch(id)
	return <-done
}

func newOpenPanel(opts OpenPanelOptions) objc.ID {
	panel := objc.ID(objc.GetClass("NSOpenPanel")).Send(objc.RegisterName("openPanel"))
	setPanelOptions(panel, opts.Title, opts.Message, opts.Prompt, opts.Directory)
	panel.Send(objc.RegisterName("setAllowsMultipleSelection:"), opts.AllowsMultiple)
	panel.Send(objc.RegisterName("setCanChooseFiles:"), opts.CanChooseFiles || !opts.CanChooseDirectories)
	panel.Send(objc.RegisterName("setCanChooseDirectories:"), opts.CanChooseDirectories)
	return panel
}

func newSavePanel(opts SavePanelOptions) objc.ID {
	panel := objc.ID(objc.GetClass("NSSavePanel")).Send(objc.RegisterName("savePanel"))
	setPanelOptions(panel, opts.Title, opts.Message, opts.Prompt, opts.Directory)
	setPanelString(panel, "setNameFieldStringValue:", opts.Name)
	return panel
}

func setPanelOptions(panel objc.ID, title, message, prompt, directory string) {
	setPanelString(panel, "setTitle:", title)
	setPanelString(panel, "setMessage:", message)
	setPanelString(panel, "setPrompt:", prompt)
	if directory = panelStringInput(directory); directory != "" {
		url := objc.ID(objc.GetClass("NSURL")).Send(objc.RegisterName("fileURLWithPath:"), panelString(directory))
		panel.Send(objc.RegisterName("setDirectoryURL:"), url)
	}
}

func setPanelString(panel objc.ID, selector, value string) {
	if value = panelStringInput(value); value != "" {
		panel.Send(objc.RegisterName(selector), panelString(value))
	}
}

// Match the former Swift String(cString:) decoding of Go options. An
// ill-formed UTF-8 prefix consumes only the bytes that could begin a rune.
func panelStringInput(s string) string {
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

func panelString(value string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), value)
}

func panelAccepted(panel objc.ID) (bool, error) {
	switch code := objc.Send[int](panel, objc.RegisterName("runModal")); code {
	case 0: // NSModalResponseCancel
		return false, nil
	case 1: // NSModalResponseOK
		return true, nil
	default:
		return false, fmt.Errorf("swiftui: unexpected file panel response %d", code)
	}
}

func panelPaths(urls objc.ID) []string {
	n := objc.Send[uint](urls, objc.RegisterName("count"))
	var paths []string
	for i := range n {
		if path := panelURLPath(urls.Send(objc.RegisterName("objectAtIndex:"), i)); path != "" {
			paths = append(paths, path)
		}
	}
	return paths
}

func panelURLPath(url objc.ID) string {
	if url == 0 || !objc.Send[bool](url, objc.RegisterName("isFileURL")) {
		return ""
	}
	path := url.Send(objc.RegisterName("path"))
	return objc.Send[string](path, objc.RegisterName("UTF8String"))
}
