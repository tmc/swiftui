//go:build darwin

// Command quicklook-preview displays file metadata and a native Quick Look panel.
// Without a file argument it uses a temporary local text sample.
//
// Usage:
//
//	go run . [file]
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type document struct {
	path, name, kind, size, modified string
}

// Lock during initialization so AppKit runs on the process's first thread.
func init() { runtime.LockOSThread() }

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	doc, cleanup, err := openDocument(args)
	if err != nil {
		return err
	}
	defer cleanup()
	return showDocument(doc)
}

func openDocument(args []string) (document, func(), error) {
	if len(args) > 1 {
		return document{}, nil, fmt.Errorf("usage: quicklook-preview [file]")
	}
	cleanup := func() {}
	var path string
	if len(args) == 1 {
		path = args[0]
	} else {
		dir, err := os.MkdirTemp("", "quicklook-preview-")
		if err != nil {
			return document{}, nil, err
		}
		path = filepath.Join(dir, "Quick Look sample.txt")
		cleanup = func() {
			_ = os.Remove(path)
			_ = os.Remove(dir)
		}
		const sample = "Quick Look Preview\n\nThis local sample opens in the system Quick Look panel.\nPass a file path to preview your own document.\n"
		if err := os.WriteFile(path, []byte(sample), 0o600); err != nil {
			cleanup()
			return document{}, nil, err
		}
	}
	path, err := filepath.Abs(path)
	if err != nil {
		cleanup()
		return document{}, nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		cleanup()
		return document{}, nil, err
	}
	kind := filepath.Ext(path)
	if kind == "" {
		kind = "File"
		if info.IsDir() {
			kind = "Folder"
		}
	}
	return document{
		path: path, name: info.Name(), kind: kind, size: fmtBytes(info.Size()),
		modified: info.ModTime().Format("2006-01-02 15:04"),
	}, cleanup, nil
}

func fmtBytes(n int64) string {
	if n < 1024 {
		return "1 KB"
	}
	size := float64(n) / 1024
	for _, unit := range []string{"KB", "MB"} {
		if size < 1024 {
			return strconv.FormatFloat(size, 'f', 1, 64) + " " + unit
		}
		size /= 1024
	}
	return strconv.FormatFloat(size, 'f', 1, 64) + " GB"
}

type rect struct{ X, Y, Width, Height float64 }
type point struct{ X, Y float64 }

func send(id objc.ID, name string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(name), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func stringObject(s string) objc.ID {
	return send(class("NSString"), "stringWithUTF8String:", s)
}

type previewSession struct {
	app, controller, item, panel, view objc.ID
	closing                            bool
}

func showDocument(doc document) error {
	for _, path := range []string{
		"/System/Library/Frameworks/AppKit.framework/Versions/C/AppKit",
		"/System/Library/Frameworks/QuickLookUI.framework/Versions/A/QuickLookUI",
	} {
		// AppKit and Quick Look keep their ObjC classes registered for the
		// process lifetime. The framework handles deliberately stay open.
		if _, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return fmt.Errorf("open %s: %w", filepath.Base(path), err)
		}
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 0)
	send(app, "finishLaunching")

	window := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		rect{Width: 800, Height: 600}, uint(1|2|4), uint(2), false)
	if window == 0 {
		return fmt.Errorf("create Quick Look window")
	}
	defer send(window, "release")
	send(window, "setReleasedWhenClosed:", false)
	send(window, "setTitle:", stringObject("QuickLook Preview"))

	item := send(class("NSURL"), "fileURLWithPath:", stringObject(doc.path))
	if item == 0 {
		return fmt.Errorf("create URL for %s", doc.path)
	}
	send(item, "retain")
	defer send(item, "release")

	session := &previewSession{app: app, item: item}
	controller, err := session.newController(window)
	if err != nil {
		return err
	}
	defer send(controller, "release")
	send(window, "setWindowController:", controller)
	defer send(window, "setWindowController:", objc.ID(0))
	send(window, "setDelegate:", controller)
	defer send(window, "setDelegate:", objc.ID(0))
	defer session.closePanel()

	content := send(window, "contentView")
	fillWindow(content, controller, doc)
	send(window, "center")
	send(controller, "showWindow:", objc.ID(0))
	send(app, "activateIgnoringOtherApps:", true)
	var previewErr error
	if err := onMainQueue(func() {
		previewErr = session.showPanel()
		if previewErr != nil {
			send(window, "close")
		}
	}); err != nil {
		send(window, "close")
		return err
	}
	send(app, "run")
	return previewErr
}

// Queue presentation after AppKit starts serving the window responder chain.
func onMainQueue(fn func()) error {
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return err
	}
	var dispatch func(uintptr, uintptr, uintptr)
	purego.RegisterLibFunc(&dispatch, purego.RTLD_DEFAULT, "dispatch_async_f")
	callback := purego.NewCallback(func(uintptr) { fn() })
	dispatch(queue, 0, callback)
	return nil
}

func (s *previewSession) newController(window objc.ID) (objc.ID, error) {
	sel := objc.RegisterName
	typ, err := objc.RegisterClass("TMCQuickLookPreviewWindowController", objc.GetClass("NSWindowController"),
		nil, nil, []objc.MethodDef{
			{Cmd: sel("openPreview:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
				if err := s.showPanel(); err != nil {
					log.Print(err)
				}
			}},
			{Cmd: sel("windowWillClose:"), Fn: func(_ objc.ID, _ objc.SEL, notice objc.ID) {
				if send(notice, "object") == s.panel {
					send(s.view, "setPreviewItem:", objc.ID(0))
					return
				}
				s.closePanel()
				send(s.app, "stop:", objc.ID(0))
				// Wake AppKit's event loop if it is waiting after stop:.
				event := send(class("NSEvent"), "otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:",
					uint(15), point{}, uint(0), float64(0), 0, objc.ID(0), int16(0), 0, 0)
				if event != 0 {
					send(s.app, "postEvent:atStart:", event, true)
				}
			}},
		})
	if err != nil {
		return 0, fmt.Errorf("register preview window controller: %w", err)
	}
	s.controller = send(send(objc.ID(typ), "alloc"), "initWithWindow:", window)
	if s.controller == 0 {
		return 0, fmt.Errorf("create preview window controller")
	}
	return s.controller, nil
}

func (s *previewSession) showPanel() error {
	if s.closing {
		return fmt.Errorf("Quick Look session is closing")
	}
	if s.panel == 0 {
		const width, height = 800, 540
		frame := rect{Width: width, Height: height}
		panel := send(send(class("NSPanel"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, uint(1|2|8), uint(2), false)
		if panel == 0 {
			return fmt.Errorf("create native Quick Look panel")
		}
		view := send(send(class("QLPreviewView"), "alloc"), "initWithFrame:", frame)
		if view == 0 {
			send(panel, "release")
			return fmt.Errorf("create native Quick Look view")
		}
		// Keep one native preview view across preview-window dismissals.
		// QLPreviewView.close is permanent and belongs to session teardown.
		send(view, "setShouldCloseWithWindow:", false)
		s.panel, s.view = panel, view
		send(panel, "setReleasedWhenClosed:", false)
		send(panel, "setDelegate:", s.controller)
		send(panel, "setTitle:", send(s.item, "lastPathComponent"))
		send(panel, "setContentView:", view)
		send(panel, "center")
	}
	send(s.view, "setPreviewItem:", s.item)
	send(s.panel, "makeKeyAndOrderFront:", objc.ID(0))
	return nil
}

func (s *previewSession) closePanel() {
	if s.closing {
		return
	}
	s.closing = true
	if s.panel != 0 {
		send(s.panel, "setDelegate:", objc.ID(0))
		send(s.view, "setPreviewItem:", objc.ID(0))
		send(s.view, "close")
		send(s.panel, "close")
		send(s.view, "release")
		send(s.panel, "release")
		s.view, s.panel = 0, 0
	}
}

func fillWindow(view, controller objc.ID, doc document) {
	label := func(text string, frame rect, size float64, bold bool) {
		field := send(class("NSTextField"), "labelWithString:", stringObject(text))
		font := "systemFontOfSize:"
		if bold {
			font = "boldSystemFontOfSize:"
		}
		send(field, "setFont:", send(class("NSFont"), font, size))
		send(field, "setFrame:", frame)
		send(field, "setLineBreakMode:", int(5)) // NSLineBreakByTruncatingMiddle
		send(view, "addSubview:", field)
	}

	label("File Preview", rect{28, 535, 732, 34}, 26, true)
	label("Selection", rect{28, 458, 238, 25}, 17, true)
	for i, row := range [][2]string{{"Name", doc.name}, {"Type", doc.kind}, {"Size", doc.size}, {"Modified", doc.modified}} {
		y := 412 - float64(i)*36
		label(row[0], rect{28, y, 80, 23}, 13, false)
		label(row[1], rect{111, y, 175, 23}, 13, true)
	}
	label("Preview", rect{321, 458, 450, 25}, 17, true)
	label(doc.name, rect{321, 374, 450, 35}, 24, true)
	label(doc.path, rect{321, 344, 450, 24}, 12, false)
	button := send(class("NSButton"), "buttonWithTitle:target:action:", stringObject("Open Quick Look"),
		controller, objc.RegisterName("openPreview:"))
	send(button, "setFrame:", rect{321, 285, 154, 34})
	send(view, "addSubview:", button)
}
