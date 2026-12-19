//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/hosttest"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

type nsRect struct{ X, Y, W, H float64 }

func send(id objc.ID, sel string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(sel), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

// findViews returns the views of class name in the subview tree of root, in
// depth-first order.
func findViews(root objc.ID, name string) []objc.ID {
	var out []objc.ID
	if objc.Send[bool](root, objc.RegisterName("isKindOfClass:"), class(name)) {
		out = append(out, root)
	}
	subs := send(root, "subviews")
	n := objc.Send[uint](subs, objc.RegisterName("count"))
	for i := range n {
		out = append(out, findViews(send(subs, "objectAtIndex:", i), name)...)
	}
	return out
}

// hostingView returns the view of host's NSHostingController.
func hostingView(host *ui.Host) (objc.ID, error) {
	return ui.HostController(host).SwiftValue().As(func(p unsafe.Pointer) (objc.ID, error) {
		return send(objc.ID(*(*uintptr)(p)), "view"), nil
	})
}

func TestHostPreservesIdentityAcrossRenders(t *testing.T) {
	runOnMain(t, func() error {
		send(class("NSApplication"), "sharedApplication")
		frame := ui.NewState(0)
		name := ui.NewState("hello")
		bodies := 0
		host, err := ui.NewHost(func() ui.Viewable {
			bodies++
			rows := make([]int, 40)
			return ui.VStack(
				ui.Textf("render %d", frame.Get()),
				ui.TextField("Name", name.Binding()),
				ui.ScrollView(ui.ForEach(rows, func(int) ui.Viewable {
					return ui.Text("row").Padding(4)
				})).FrameSize(200, 100),
			).Padding(8)
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		view, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 300, 300}, uint(0), uint(2), true)
		send(win, "setReleasedWhenClosed:", false)
		send(win, "setContentView:", view)
		defer func() {
			send(win, "close")
			send(win, "release")
		}()
		if err := host.Render(); err != nil {
			return fmt.Errorf("Render: %w", err)
		}

		fields := findViews(view, "NSTextField")
		scrolls := findViews(view, "NSScrollView")
		if len(fields) == 0 || len(scrolls) == 0 {
			return fmt.Errorf("found %d NSTextField and %d NSScrollView views, want >0 of each", len(fields), len(scrolls))
		}
		var field objc.ID
		for _, f := range fields {
			if objc.Send[bool](f, objc.RegisterName("isEditable")) {
				field = f
			}
		}
		if field == 0 {
			return fmt.Errorf("no editable NSTextField among %d", len(fields))
		}
		scroll := scrolls[0]
		if !objc.Send[bool](win, objc.RegisterName("makeFirstResponder:"), field) {
			return fmt.Errorf("makeFirstResponder(NSTextField) failed")
		}
		editor := send(win, "firstResponder")
		if send(field, "currentEditor") == 0 {
			return fmt.Errorf("NSTextField has no field editor after makeFirstResponder")
		}
		clip := send(scroll, "contentView")
		send(clip, "scrollToPoint:", swiftuibind.CGPoint{X: 0, Y: 60})
		send(scroll, "reflectScrolledClipView:", clip)
		offset := objc.Send[nsRect](clip, objc.RegisterName("bounds")).Y
		if offset == 0 {
			return fmt.Errorf("NSScrollView did not scroll")
		}

		const edited = "native edit"
		replaceFieldText(editor, edited)
		if got := name.Get(); got != edited {
			return fmt.Errorf("native TextField wrote %q, want %q", got, edited)
		}
		if !host.Dirty() {
			return fmt.Errorf("native TextField edit did not invalidate the host")
		}

		for i := 1; i <= 5; i++ {
			before := bodies
			frame.Set(i)
			if rendered, err := host.RenderIfDirty(); !rendered || err != nil {
				return fmt.Errorf("RenderIfDirty(%d) = (%v, %v), want (true, nil)", i, rendered, err)
			}
			if bodies != before+1 {
				return fmt.Errorf("render %d: %d body evaluations, want 1", i, bodies-before)
			}
			if v, _ := hostingView(host); v != view {
				return fmt.Errorf("render %d: hosting view %#x, want %#x", i, v, view)
			}
			if fs := findViews(view, "NSTextField"); !contains(fs, field) {
				return fmt.Errorf("render %d: NSTextField %#x replaced", i, field)
			}
			if !contains(findViews(view, "NSScrollView"), scroll) {
				return fmt.Errorf("render %d: NSScrollView %#x replaced", i, scroll)
			}
			if r := send(win, "firstResponder"); r != editor || send(field, "currentEditor") == 0 {
				return fmt.Errorf("render %d: first responder %#x, want field editor %#x", i, r, editor)
			}
			if y := objc.Send[nsRect](clip, objc.RegisterName("bounds")).Y; y != offset {
				return fmt.Errorf("render %d: scroll offset %v, want %v", i, y, offset)
			}
		}
		send(win, "makeFirstResponder:", objc.ID(0))
		const updated = "Go update"
		name.Set(updated)
		if rendered, err := host.RenderIfDirty(); !rendered || err != nil {
			return fmt.Errorf("render Go TextField update = (%v, %v)", rendered, err)
		}
		value := send(field, "stringValue")
		if got := objc.Send[string](value, objc.RegisterName("UTF8String")); got != updated {
			return fmt.Errorf("native TextField after Go update = %q, want %q", got, updated)
		}
		return nil
	})
}

func replaceFieldText(editor objc.ID, text string) {
	send(editor, "selectAll:", objc.ID(0))
	send(editor, "insertText:", send(class("NSString"), "stringWithUTF8String:", text))
}

func TestHostToggleTwoWay(t *testing.T) {
	runOnMain(t, func() error {
		enabled := ui.NewState(false)
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.Toggle("Enabled", enabled.Binding())
		})
		if err != nil {
			return err
		}
		defer host.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		hosttest.EnableAccessibility()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 240, 100}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		send(win, "setContentView:", view)
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		defer func() {
			send(win, "close")
			send(win, "release")
		}()
		pumpAppKit()
		if err := host.Render(); err != nil {
			return err
		}
		toggles := func() []objc.ID {
			return append(findViews(view, "NSButton"), findViews(view, "NSSwitch")...)
		}
		controls := toggles()
		if len(controls) == 0 {
			return checkAXBinding(view, host, "AXCheckBox", 0, 1, 0,
				func(el objc.ID) bool { return objc.Send[bool](el, objc.RegisterName("accessibilityPerformPress")) },
				func() bool { return enabled.Get() }, func() { enabled.Set(false) })
		}
		if len(controls) != 1 {
			return fmt.Errorf("Toggle contains %d native controls, want 1", len(controls))
		}
		toggle := controls[0]
		toggleState := func() int { return objc.Send[int](toggle, objc.RegisterName("state")) }
		if got := toggleState(); got != 0 {
			return fmt.Errorf("initial Toggle state = %d, want 0", got)
		}
		bounds := objc.Send[nsRect](toggle, objc.RegisterName("bounds"))
		point := swiftuibind.CGPoint{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}
		location := objc.Send[swiftuibind.CGPoint](toggle, objc.RegisterName("convertPoint:toView:"), point, objc.ID(0))
		if !clickInWindow(win, location) {
			return fmt.Errorf("could not create native Toggle mouse events")
		}
		pumpAppKit()
		if !enabled.Get() || !host.Dirty() {
			return fmt.Errorf("native Toggle state=%d wrote Go state=%t (dirty=%t), want 1, true, and invalidation", toggleState(), enabled.Get(), host.Dirty())
		}
		enabled.Set(false)
		if _, err := host.RenderIfDirty(); err != nil {
			return err
		}
		if !contains(toggles(), toggle) {
			return fmt.Errorf("native Toggle replaced during render")
		}
		if got := toggleState(); got != 0 {
			return fmt.Errorf("Toggle state after Go reset = %d, want 0", got)
		}
		return nil
	})
}

func pumpAppKit() {
	deadline := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.1)
	send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", deadline)
}

func clickInWindow(win objc.ID, location swiftuibind.CGPoint) bool {
	const mouseDown, mouseUp = uint(1), uint(2)
	number := objc.Send[int](win, objc.RegisterName("windowNumber"))
	now := objc.Send[float64](send(class("NSProcessInfo"), "processInfo"), objc.RegisterName("systemUptime"))
	mouseEvent := func(kind uint, timestamp float64) objc.ID {
		return send(class("NSEvent"), "mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:",
			kind, location, uint(0), timestamp, number, objc.ID(0), int(0), int(1), float32(1))
	}
	down, up := mouseEvent(mouseDown, now), mouseEvent(mouseUp, now+0.01)
	if down == 0 || up == 0 {
		return false
	}
	send(win, "sendEvent:", down)
	send(win, "sendEvent:", up)
	return true
}

func TestHostSliderTwoWay(t *testing.T) {
	runOnMain(t, func() error {
		volume := ui.NewState(0.25)
		host, err := ui.NewHost(func() ui.Viewable {
			return ui.Slider("Volume", volume.Binding(), 0, 1)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		hosttest.EnableAccessibility()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		sliders := findViews(view, "NSSlider")
		if len(sliders) == 0 {
			win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
				nsRect{0, 0, 240, 100}, uint(1), uint(2), false)
			send(win, "setReleasedWhenClosed:", false)
			send(win, "setContentView:", view)
			send(win, "makeKeyAndOrderFront:", objc.ID(0))
			defer func() {
				send(win, "close")
				send(win, "release")
			}()
			pumpAppKit()
			if err := host.Render(); err != nil {
				return err
			}

			return checkAXBinding(view, host, "AXSlider", 0.25, 0.75, 0.5,
				func(el objc.ID) bool {
					send(el, "setAccessibilityValue:", send(class("NSNumber"), "numberWithDouble:", 0.75))
					return true
				},
				func() bool { return volume.Get() == 0.75 }, func() { volume.Set(0.5) })
		}
		if len(sliders) != 1 {
			return fmt.Errorf("Slider contains %d NSSliders, want 1", len(sliders))
		}
		slider := sliders[0]
		sliderValue := func() float64 { return objc.Send[float64](slider, objc.RegisterName("doubleValue")) }
		if got := sliderValue(); got != 0.25 {
			return fmt.Errorf("initial Slider value = %g, want 0.25", got)
		}
		send(slider, "setDoubleValue:", 0.75)
		if !sendControlAction(slider) {
			return fmt.Errorf("native Slider action was not delivered")
		}
		if got := volume.Get(); got != 0.75 || !host.Dirty() {
			return fmt.Errorf("native Slider wrote %g (dirty=%t), want 0.75 and invalidation", got, host.Dirty())
		}
		volume.Set(0.5)
		if _, err := host.RenderIfDirty(); err != nil {
			return err
		}
		if !contains(findViews(view, "NSSlider"), slider) {
			return fmt.Errorf("native Slider replaced during render")
		}
		if got := sliderValue(); got != 0.5 {
			return fmt.Errorf("Slider value after Go update = %g, want 0.5", got)
		}
		return nil
	})
}

func sendControlAction(control objc.ID) bool {
	action := objc.Send[objc.SEL](control, objc.RegisterName("action"))
	return action != 0 && objc.Send[bool](control, objc.RegisterName("sendAction:to:"), action, send(control, "target"))
}

func contains(ids []objc.ID, id objc.ID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func TestHostRenderSoak(t *testing.T) {
	const (
		renders  = 1000
		perFrame = 2 // escaping closures in one frame: Button and OnAppear
	)
	runOnMain(t, func() error {
		type sample struct {
			live, contexts, goroutines int
			heap                       uint64
		}
		measure := func() sample {
			runtime.GC()
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			return sample{
				live:       swiftclosure.EscapingLive(),
				contexts:   swiftclosure.EscapingContextsLive(),
				goroutines: runtime.NumGoroutine(),
				heap:       ms.HeapAlloc,
			}
		}
		// A closed host's last frame stays reachable from AppKit's
		// autorelease pool until it drains. Warm up AppKit inside a
		// drained pool so the baseline holds no leftover frame.
		wpool := send(send(class("NSAutoreleasePool"), "alloc"), "init")
		warmup, err := ui.NewHost(func() ui.Viewable { return ui.Button("Tap", func() {}) })
		if err != nil {
			send(wpool, "drain")
			return fmt.Errorf("NewHost(warmup): %w", err)
		}
		if err := warmup.Close(); err != nil {
			send(wpool, "drain")
			return fmt.Errorf("Close(warmup): %w", err)
		}
		send(wpool, "drain")
		base := measure()

		// Drain everything AppKit autoreleases while the host lives.
		outer := send(send(class("NSAutoreleasePool"), "alloc"), "init")
		n := ui.NewState(0)
		bodies := 0
		host, err := ui.NewHost(func() ui.Viewable {
			bodies++
			i := n.Get()
			return ui.VStack(
				ui.Textf("render %d", i),
				ui.Button("Tap", func() { n.Set(-i) }),
			).OnAppear(func() {})
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		start := time.Now()
		var warm sample
		for i := 1; i <= renders; i++ {
			pool := send(send(class("NSAutoreleasePool"), "alloc"), "init")
			n.Set(i)
			_, err := host.RenderIfDirty()
			send(pool, "drain")
			if err != nil {
				_ = host.Close()
				return fmt.Errorf("render %d: %w", i, err)
			}
			if i == 100 {
				warm = measure()
			}
		}
		elapsed := time.Since(start)
		end := measure()
		err = host.Close()
		send(outer, "drain")
		if err != nil {
			return fmt.Errorf("Close: %w", err)
		}
		closed := measure()
		t.Logf("%d renders in %v; base=%+v warm=%+v end=%+v closed=%+v", renders, elapsed, base, warm, end, closed)

		if bodies < renders {
			return fmt.Errorf("%d body evaluations, want >= %d", bodies, renders)
		}
		// Swift owns each frame's closures and frees them when SwiftUI drops
		// the frame, so only the current frame's closures are alive.
		for _, s := range []struct {
			name string
			s    sample
		}{{"render 100", warm}, {"last render", end}} {
			if s.s.live-base.live > perFrame || s.s.contexts-base.contexts > perFrame {
				return fmt.Errorf("after %s: %d live closures, %d live contexts; want <= %d more than before NewHost (%d, %d)",
					s.name, s.s.live, s.s.contexts, perFrame, base.live, base.contexts)
			}
		}
		if closed.live != base.live || closed.contexts != base.contexts {
			return fmt.Errorf("after Close: %d live closures, %d live contexts; want %d, %d",
				closed.live, closed.contexts, base.live, base.contexts)
		}
		if closed.goroutines > base.goroutines {
			return fmt.Errorf("goroutines leaked: %d -> %d", base.goroutines, closed.goroutines)
		}
		if grow := int64(end.heap) - int64(warm.heap); grow > 8<<20 {
			return fmt.Errorf("heap grew %d bytes from render 100 to %d", grow, renders)
		}
		return nil
	})
}

func TestHostRenderPanicInView(t *testing.T) {
	runOnMain(t, func() error {
		fail := ui.NewState(false)
		host, err := ui.NewHost(func() ui.Viewable {
			if !fail.Get() {
				return ui.Text("ok")
			}
			return ui.VStack(ui.SwiftView(func(*ui.Scope) (swiftuibind.View, error) {
				panic("boom in view")
			}))
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		fail.Set(true)
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = host.Render()
		}()
		if recovered != "boom in view" {
			return fmt.Errorf("recovered = %v, want %q", recovered, "boom in view")
		}
		fail.Set(false)
		if err := host.Render(); err != nil {
			return fmt.Errorf("Render after panic: %w", err)
		}
		return nil
	})
}

// SwiftUI can draw a control itself without an AppKit control subview.
func checkAXBinding(view objc.ID, host *ui.Host, role string, initial, edited, reset float64, edit func(objc.ID) bool, written func() bool, update func()) error {
	// The first query starts SwiftUI's lazy accessibility layout.
	control, err := hosttest.Control(view, role)
	for deadline := time.Now().Add(2 * time.Second); err != nil && time.Now().Before(deadline); {
		send(view, "layoutSubtreeIfNeeded")
		pumpAppKit()
		control, err = hosttest.Control(view, role)
	}
	if err != nil {
		return err
	}
	check := func(want float64) error {
		el, err := hosttest.Control(view, role)
		if err != nil {
			return err
		}
		if el != control {
			return fmt.Errorf("%s replaced during render", role)
		}
		n := send(el, "accessibilityValue")
		if n == 0 {
			return fmt.Errorf("%s missing value", role)
		}
		if got := objc.Send[float64](n, objc.RegisterName("doubleValue")); got != want {
			return fmt.Errorf("%s value = %g, want %g", role, got, want)
		}
		return nil
	}
	if err := check(initial); err != nil {
		return err
	}
	if !edit(control) {
		return fmt.Errorf("%s action failed", role)
	}
	pumpAppKit()
	if !written() || !host.Dirty() {
		return fmt.Errorf("%s edit did not update Go state and invalidate host", role)
	}
	render := func(want float64) error {
		if ok, err := host.RenderIfDirty(); err != nil || !ok {
			return fmt.Errorf("%s render: rendered=%v err=%v", role, ok, err)
		}
		pumpAppKit()
		return check(want)
	}
	if err := render(edited); err != nil {
		return err
	}
	update()
	return render(reset)
}
