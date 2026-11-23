//go:build !hellopure

package main

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	s "github.com/tmc/swiftui/examples/hello-world/internal/stackbind"
)

type ownedView interface {
	s.SwiftValue
	Close() error
}

type helloScope struct {
	lib    *s.Library
	values []ownedView
	err    error
}

func (sc *helloScope) keep(v ownedView, err error) ownedView {
	if err != nil {
		if sc.err == nil {
			sc.err = err
		}
		return nil
	}
	if v != nil {
		sc.values = append(sc.values, v)
	}
	return v
}

func (sc *helloScope) close() error {
	var err error
	for i := len(sc.values) - 1; i >= 0; i-- {
		err = errors.Join(err, sc.values[i].Close())
	}
	sc.values = nil
	return err
}

type helloView func(*helloScope) ownedView
type helloViewable = helloView

type helloColor [4]float64
type helloFont func(*s.Library) *s.Font
type helloWeight func(*s.Library) *s.FontWeight

var (
	helloLargeTitle helloFont   = func(l *s.Library) *s.Font { return l.Font().LargeTitle() }
	helloBody       helloFont   = func(l *s.Library) *s.Font { return l.Font().Body() }
	helloCaption    helloFont   = func(l *s.Library) *s.Font { return l.Font().Caption() }
	helloBold       helloWeight = func(l *s.Library) *s.FontWeight { return l.FontWeight().Bold() }
)

func helloRGBA(r, g, b, a float64) helloColor { return helloColor{r, g, b, a} }

func (c helloColor) swift(sc *helloScope) *s.Color {
	value := sc.lib.Color().NewRedGreenBlueOpacity(s.ColorSpaceSRGB, c[0], c[1], c[2], c[3])
	sc.keep(value, sc.lib.Err())
	return value
}

func helloText(text string) helloView {
	return func(sc *helloScope) ownedView {
		v := sc.lib.Text().NewVerbatim(text)
		return sc.keep(v, sc.lib.Err())
	}
}

func helloSpacer() helloView {
	return func(sc *helloScope) ownedView {
		v := sc.lib.Spacer().NewMinLength(nil)
		return sc.keep(v, sc.lib.Err())
	}
}

func helloLabel(text, symbol string) helloView {
	return func(sc *helloScope) ownedView {
		key := sc.lib.LocalizedStringKey().NewLiteral(text)
		if sc.keep(key, sc.lib.Err()) == nil {
			return nil
		}
		value := sc.lib.LabelTextImage().NewSystemImage(key, symbol)
		return sc.keep(value, sc.lib.Err())
	}
}

func helloCircle(diameter float64, c helloColor) helloView {
	return func(sc *helloScope) ownedView {
		circle := sc.lib.Circle().New()
		if sc.keep(circle, sc.lib.Err()) == nil {
			return nil
		}
		painted, err := s.ForegroundStyle(sc.lib, circle, c.swift(sc))
		if sc.keep(painted, err) == nil {
			return nil
		}
		center := sc.lib.Alignment().Center()
		if sc.keep(center, sc.lib.Err()) == nil {
			return nil
		}
		value, err := s.Frame(sc.lib, painted, &diameter, &diameter, center)
		return sc.keep(value, err)
	}
}

func helloLargeImage(symbol string, c helloColor) helloView {
	return func(sc *helloScope) ownedView {
		img := sc.lib.Image().NewSystemName(symbol)
		if sc.keep(img, sc.lib.Err()) == nil {
			return nil
		}
		painted, err := s.ForegroundStyle(sc.lib, img, c.swift(sc))
		if sc.keep(painted, err) == nil {
			return nil
		}
		value, err := s.ApplyImageScale(sc.lib, painted, s.ImageScaleLarge)
		return sc.keep(value, err)
	}
}

func (v helloView) Font(f helloFont) helloView {
	return func(sc *helloScope) ownedView {
		text, font := v(sc), f(sc.lib)
		if sc.keep(font, sc.lib.Err()) == nil {
			return nil
		}
		value, err := s.ApplyFont(sc.lib, text, font)
		return sc.keep(value, err)
	}
}
func (v helloView) FontWeight(w helloWeight) helloView {
	return func(sc *helloScope) ownedView {
		text, weight := v(sc), w(sc.lib)
		if sc.keep(weight, sc.lib.Err()) == nil {
			return nil
		}
		value, err := s.ApplyWeight(sc.lib, text, weight)
		return sc.keep(value, err)
	}
}
func (v helloView) ForegroundStyle(c helloColor) helloView {
	return func(sc *helloScope) ownedView {
		value, err := s.ForegroundStyle(sc.lib, v(sc), c.swift(sc))
		return sc.keep(value, err)
	}
}
func (v helloView) Padding(n float64) helloView {
	return func(sc *helloScope) ownedView {
		value, err := s.Padding(sc.lib, v(sc), n)
		return sc.keep(value, err)
	}
}
func helloSecondaryCentered(v helloView) helloView {
	return func(sc *helloScope) ownedView {
		text, style := v(sc), sc.lib.Hierarchy().Secondary()
		if sc.keep(style, sc.lib.Err()) == nil {
			return nil
		}
		styled, err := s.ForegroundStyle(sc.lib, text, style)
		if sc.keep(styled, err) == nil {
			return nil
		}
		value, err := s.ApplyTextAlignment(sc.lib, styled, s.TextAlignmentCenter)
		return sc.keep(value, err)
	}
}

func (sc *helloScope) tuple(children []helloView) *s.TupleView[*s.SwiftOpaqueValue] {
	parts := make([]s.SwiftValue, len(children))
	for i, child := range children {
		parts[i] = child(sc)
		if sc.err != nil {
			return nil
		}
	}
	tuple, err := sc.lib.MakeTuple(parts...)
	if sc.keep(tuple, err) == nil {
		return nil
	}
	content, err := s.NewTupleViewFields(sc.lib, tuple)
	sc.keep(content, err)
	return content
}
func helloZStack(children ...helloView) helloView {
	return func(sc *helloScope) ownedView {
		content := sc.tuple(children)
		if content == nil {
			return nil
		}
		center := sc.lib.Alignment().Center()
		if sc.keep(center, sc.lib.Err()) == nil {
			return nil
		}
		value, err := s.NewZStackAlignmentContent(sc.lib.ZStack(), center, s.ValueBuilder[*s.TupleView[*s.SwiftOpaqueValue]]{Fallback: content})
		return sc.keep(value, err)
	}
}
func helloVStack(spacing float64, children ...helloView) helloView {
	return func(sc *helloScope) ownedView {
		content := sc.tuple(children)
		if content == nil {
			return nil
		}
		center := sc.lib.HorizontalAlignment().Center()
		if sc.keep(center, sc.lib.Err()) == nil {
			return nil
		}
		value, err := s.NewVStackAlignmentSpacingContent(sc.lib.VStack(), center, &spacing, s.ValueBuilder[*s.TupleView[*s.SwiftOpaqueValue]]{Fallback: content})
		return sc.keep(value, err)
	}
}

func newHelloHost(lib *s.Library, root helloView) (host *s.HostView, err error) {
	sc := helloScope{lib: lib}
	defer func() {
		err = errors.Join(err, sc.close())
		if err != nil && host != nil {
			err = errors.Join(err, host.Close())
			host = nil
		}
	}()
	built := root(&sc)
	if sc.err != nil {
		return nil, sc.err
	}
	value, err := built.SwiftValue().Clone()
	if err != nil {
		return nil, err
	}
	defer value.Close()
	concrete, err := lib.HelloRoot().AdoptSwiftValue(value)
	if err != nil {
		return nil, err
	}
	anyView, err := lib.AnyView().New(concrete)
	if err != nil {
		return nil, err
	}
	defer anyView.Close()
	return lib.HostView().NewRootView(anyView)
}

func runHello(root helloView) error {
	lib, err := s.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	host, err := newHelloHost(lib, root)
	if err != nil {
		return err
	}
	defer host.Close()
	return host.SwiftValue().Borrow(func(ptr unsafe.Pointer) error {
		view := *(*objc.ID)(ptr)
		if view == 0 {
			return fmt.Errorf("SwiftUI returned no hosting view")
		}
		return runHelloWindow(view)
	})
}

func runHelloWindow(view objc.ID) error {
	sel := objc.RegisterName
	app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	if app == 0 {
		return fmt.Errorf("create AppKit application")
	}
	app.Send(sel("setActivationPolicy:"), 0)
	app.Send(sel("finishLaunching"))

	delegateClass, err := objc.RegisterClass("TMCHelloStockWindowDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("windowWillClose:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			app.Send(sel("stop:"), objc.ID(0))
			event := objc.ID(objc.GetClass("NSEvent")).Send(sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"), uint(15), struct{ X, Y float64 }{}, uint(0), float64(0), 0, objc.ID(0), int16(0), 0, 0)
			if event != 0 {
				app.Send(sel("postEvent:atStart:"), event, true)
			}
		}},
	})
	if err != nil {
		return err
	}
	delegate := objc.ID(delegateClass).Send(sel("new"))
	if delegate == 0 {
		return fmt.Errorf("create AppKit window delegate")
	}
	defer delegate.Send(sel("release"))

	type size struct{ Width, Height float64 }
	type rect struct{ X, Y, Width, Height float64 }
	win := objc.ID(objc.GetClass("NSWindow")).Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		rect{Width: helloWidth, Height: helloHeight}, uint(15), uint(2), false)
	if win == 0 {
		return fmt.Errorf("create AppKit window")
	}
	defer win.Send(sel("release"))
	win.Send(sel("setReleasedWhenClosed:"), false)
	title := objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), helloTitle)
	win.Send(sel("setTitle:"), title)
	win.Send(sel("setDelegate:"), delegate)
	defer win.Send(sel("setDelegate:"), objc.ID(0))
	// Keep the window's configured size independent of SwiftUI's intrinsic size.
	bounds := rect{Width: helloWidth, Height: helloHeight}
	container := objc.ID(objc.GetClass("NSView")).Send(sel("alloc")).Send(sel("initWithFrame:"), bounds)
	if container == 0 {
		return fmt.Errorf("create AppKit content view")
	}
	defer container.Send(sel("release"))
	view.Send(sel("setFrame:"), bounds)
	const widthAndHeightSizable = 1<<1 | 1<<4
	view.Send(sel("setAutoresizingMask:"), uint(widthAndHeightSizable))
	container.Send(sel("addSubview:"), view)
	win.Send(sel("setContentView:"), container)
	var setSize func(objc.ID, objc.SEL, size)
	purego.RegisterLibFunc(&setSize, purego.RTLD_DEFAULT, "objc_msgSend")
	setSize(win, sel("setContentSize:"), size{helloWidth, helloHeight})
	if err := installHelloMenus(app, win); err != nil {
		return err
	}
	defer app.Send(sel("setMainMenu:"), objc.ID(0))
	defer app.Send(sel("setWindowsMenu:"), objc.ID(0))
	win.Send(sel("center"))
	win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	if objc.Send[bool](app, sel("respondsToSelector:"), sel("activate")) {
		app.Send(sel("activate"))
	} else {
		app.Send(sel("activateIgnoringOtherApps:"), true)
	}
	app.Send(sel("run"))
	return nil
}
