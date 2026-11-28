//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// MenuBarConfig describes an AppKit status item and its optional popover.
type MenuBarConfig struct {
	Label        string
	SystemImage  string
	Width        float64 // Zero uses the default width.
	Height       float64 // Nonpositive sizes fit the hosted content.
	OpenOnLaunch bool
	Content      Viewable
}

// MenuBarLabelStyle controls the status label's digit spacing and animation.
type MenuBarLabelStyle struct {
	MonospacedDigits bool
	Animate          bool
}

// UpdateMenuBarLabel queues a text update on AppKit's main thread.
// It has no effect when a status item is inactive.
func UpdateMenuBarLabel(label string) {
	UpdateMenuBarLabelStyled(label, MenuBarLabelStyle{})
}

// UpdateMenuBarLabelStyled queues a styled text update.
func UpdateMenuBarLabelStyled(label string, style MenuBarLabelStyle) {
	queueStatusUpdate(label, nil, style)
}

// UpdateMenuBarStatus queues an update to the status label and symbol image.
// An empty or unknown symbol removes the image.
func UpdateMenuBarStatus(label, systemImage string, style MenuBarLabelStyle) {
	queueStatusUpdate(label, &systemImage, style)
}

func queueStatusUpdate(label string, image *string, style MenuBarLabelStyle) {
	if item := activeStatus.Load(); item != nil {
		item.post(func() { item.update(statusCString(label), image, style) })
	}
}

func statusCString(s string) string {
	text, _, _ := strings.Cut(s, "\x00")
	return text
}

// PlaySystemSound plays a named system sound. Unknown sounds are ignored.
// During Run, playback is scheduled on the AppKit main thread.
func PlaySystemSound(name string) {
	name = statusCString(name)
	play := func() {
		sel := objc.RegisterName
		if sound := systemSound(name); sound != 0 {
			objc.Send[bool](sound, sel("play"))
		}
	}
	if item := activeStatus.Load(); item != nil {
		item.post(play)
		return
	}
	if onAppMainThread() {
		play()
		return
	}
	if run := runningApp.Load(); run != nil {
		go func() {
			_ = runOnAppMain(func() {
				if runningApp.Load() == run {
					play()
				}
			})
		}()
	}
}

func systemSound(name string) objc.ID {
	class := objc.ID(objc.GetClass("NSSound"))
	if class == 0 || name == "" {
		return 0
	}
	return class.Send(objc.RegisterName("soundNamed:"), windowString(name))
}

func validateMenuBar(config *MenuBarConfig) error {
	if config == nil {
		return nil
	}
	if strings.ContainsRune(config.Label, 0) || strings.ContainsRune(config.SystemImage, 0) {
		return fmt.Errorf("swiftui: status label or symbol contains NUL")
	}
	if config.Width < 0 || math.IsNaN(config.Width) || math.IsInf(config.Width, 0) ||
		math.IsNaN(config.Height) || math.IsInf(config.Height, 0) {
		return fmt.Errorf("swiftui: invalid status popover dimensions")
	}
	return nil
}

// View and target access are main-thread only. Pending routes are shared by
// worker-side updates and teardown. A route holds no native ownership.
type statusItem struct {
	app            objc.ID
	bar            objc.ID
	item           objc.ID
	button         objc.ID
	target         objc.ID
	popover        objc.ID
	host           *Host
	render         *windowRender
	opening        bool
	anchorTimer    objc.ID
	anchorDeadline time.Time

	mu      sync.Mutex
	closed  bool
	pending map[uintptr]struct{}
}

var (
	activeStatus      atomic.Pointer[statusItem]
	statusTargets     = make(map[objc.ID]*statusItem)
	statusTargetClass = sync.OnceValues(registerStatusTarget)
	// popoverBehavior defaults to NSPopoverBehaviorTransient (1).
	// Tests may override it to avoid auto-dismissal from unrelated desktop focus changes.
	popoverBehavior atomic.Int64
)

func init() {
	popoverBehavior.Store(1)
}

func registerStatusTarget() (objc.Class, error) {
	sel := objc.RegisterName
	return objc.RegisterClass("TMCPureSwiftUIStatusTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("pureToggleStatusPopover:"), Fn: func(target objc.ID, _ objc.SEL, _ objc.ID) {
			if item := statusTargets[target]; item != nil {
				shown := appkitbind.PopoverIsShown(item.popover) || item.opening
				item.post(func() { item.setPopoverShown(!shown) })
			}
		}},
		{Cmd: sel("pureStatusAppActive:"), Fn: func(target objc.ID, _ objc.SEL, _ objc.ID) {
			if item := statusTargets[target]; item != nil && item.opening {
				item.post(item.openWhenActive)
			}
		}},
		{Cmd: sel("pureStatusAnchorTimer:"), Fn: func(target objc.ID, _ objc.SEL, timer objc.ID) {
			if item := statusTargets[target]; item != nil && item.anchorTimer == timer {
				item.checkAnchor()
			}
		}},
	})
}

func newStatusItem(app objc.ID, lib *swiftuibind.Library, config MenuBarConfig) (_ *statusItem, err error) {
	s := &statusItem{app: app, pending: make(map[uintptr]struct{})}
	ready := false
	defer func() {
		if !ready {
			err = errors.Join(err, s.close())
		}
	}()
	sel := objc.RegisterName
	s.bar = appkitbind.SystemStatusBar()
	const variableLength = -1.0 // NSVariableStatusItemLength
	s.item = appkitbind.StatusItemWithLength(s.bar, variableLength)
	if s.item == 0 {
		return nil, fmt.Errorf("swiftui: create AppKit status item")
	}
	s.item.Send(sel("retain"))
	s.button = appkitbind.StatusItemButton(s.item)
	if s.button == 0 {
		return nil, fmt.Errorf("swiftui: AppKit status item returned no button")
	}
	s.update(config.Label, &config.SystemImage, MenuBarLabelStyle{})

	if config.Content != nil && !config.Content.view().IsEmpty() {
		if err := s.buildPopover(lib, config); err != nil {
			return nil, err
		}
		class, err := statusTargetClass()
		if err != nil {
			return nil, err
		}
		s.target = objc.ID(class).Send(sel("new"))
		if s.target == 0 {
			return nil, fmt.Errorf("swiftui: create AppKit status item target")
		}
		statusTargets[s.target] = s
		s.button.Send(sel("setTarget:"), s.target)
		s.button.Send(sel("setAction:"), sel("pureToggleStatusPopover:"))
		const downEvents = 1<<1 | 1<<3 // left and right mouse down
		s.button.Send(sel("sendActionOn:"), uint(downEvents))
	}
	ready = true
	return s, nil
}

func (s *statusItem) buildPopover(lib *swiftuibind.Library, config MenuBarConfig) error {
	width := config.Width
	if width == 0 {
		width = 320
	}
	height := config.Height
	opts := FrameOptions{Width: width, Alignment: AlignCenter}
	if height > 0 {
		opts.Height = height
	}
	view := config.Content.view().Frame(opts)
	host, err := newHostWithLib(lib, func() Viewable { return view })
	if err != nil {
		return err
	}
	s.host = host
	route, err := attachWindowRender(host)
	if err != nil {
		return err
	}
	s.render = route
	if opts.Height == 0 {
		options := lib.NSHostingSizingOptions().PreferredContentSize()
		if options == nil {
			return errors.Join(fmt.Errorf("swiftui: create popover sizing options"), lib.Err())
		}
		defer options.Close()
		if err := host.controller().SetSizingOptions(options); err != nil {
			return err
		}
		size, err := host.FittingSize()
		if err != nil {
			return err
		}
		if math.IsNaN(size.Height) || math.IsInf(size.Height, 0) {
			return fmt.Errorf("swiftui: invalid popover fitting height %g", size.Height)
		}
		height = max(1, size.Height)
	}
	controller, err := host.controller().SwiftValue().As(func(ptr unsafe.Pointer) (objc.ID, error) {
		return *(*objc.ID)(ptr), nil
	})
	if err != nil {
		return err
	}

	sel := objc.RegisterName
	s.popover = objc.ID(objc.GetClass("NSPopover")).Send(sel("new"))
	if s.popover == 0 {
		return fmt.Errorf("swiftui: create AppKit status popover")
	}
	appkitbind.SetPopoverBehavior(s.popover, popoverBehavior.Load())
	appkitbind.SetPopoverContentViewController(s.popover, controller)
	appkitbind.SetPopoverContentSize(s.popover, appkitbind.CGSize{Width: width, Height: height})
	return nil
}

func (s *statusItem) start(open bool) {
	activeStatus.Store(s)
	if !open || s.popover == 0 {
		return
	}
	s.armOpening()
	s.post(s.openWhenActive)
}

func (s *statusItem) armOpening() {
	if s.opening {
		return
	}
	s.opening = true
	s.anchorDeadline = time.Now().Add(2 * time.Second)
	sel := objc.RegisterName
	notificationCenter().Send(
		sel("addObserver:selector:name:object:"), s.target, sel("pureStatusAppActive:"),
		windowString("NSApplicationDidBecomeActiveNotification"), s.app,
	)
}

func (s *statusItem) startAnchorTimer() {
	if s.anchorTimer != 0 {
		return
	}
	sel := objc.RegisterName
	s.anchorTimer = objc.ID(objc.GetClass("NSTimer")).Send(
		sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"),
		0.016, s.target, sel("pureStatusAnchorTimer:"), objc.ID(0), true,
	)
}

func notificationCenter() objc.ID {
	return objc.ID(objc.GetClass("NSNotificationCenter")).Send(objc.RegisterName("defaultCenter"))
}

func (s *statusItem) openWhenActive() {
	if !s.opening {
		return
	}
	sel := objc.RegisterName
	if !appkitbind.ApplicationIsActive(s.app) {
		// AppKit can reject a popover anchored to a status item until
		// the accessory app finishes becoming active.
		s.app.Send(sel("activateIgnoringOtherApps:"), true)
		s.startAnchorTimer()
		return
	}
	s.checkAnchor()
}

func (s *statusItem) checkAnchor() {
	if !s.opening {
		return
	}
	sel := objc.RegisterName
	expired := !s.anchorDeadline.IsZero() && time.Now().After(s.anchorDeadline)
	if !appkitbind.ApplicationIsActive(s.app) && !expired {
		s.app.Send(sel("activateIgnoringOtherApps:"), true)
		s.startAnchorTimer()
		return
	}
	if bounds, visible := statusAnchor(s.button); visible {
		s.stopOpening()
		s.showPopover(bounds)
		return
	}
	if expired {
		s.stopOpening()
		return
	}
	// A status item's window can exist before AppKit lays out the
	// button. NSPopover refuses a positioning rectangle outside its
	// visible rect. Wait for that rect before making the show call.
	s.startAnchorTimer()
}

func (s *statusItem) stopOpening() {
	if !s.opening {
		return
	}
	s.opening = false
	s.anchorDeadline = time.Time{}
	sel := objc.RegisterName
	s.anchorTimer.Send(sel("invalidate"))
	s.anchorTimer = 0
	notificationCenter().Send(sel("removeObserver:"), s.target)
}

func statusAnchor(button objc.ID) (windowFrame, bool) {
	sel := objc.RegisterName
	if !appkitbind.WindowIsVisible(button.Send(sel("window"))) ||
		objc.Send[bool](button, sel("isHiddenOrHasHiddenAncestor")) {
		return windowFrame{}, false
	}
	bounds := objc.Send[windowFrame](button, sel("bounds"))
	visible := objc.Send[windowFrame](button, sel("visibleRect"))
	x := max(bounds.Origin.X, visible.Origin.X)
	y := max(bounds.Origin.Y, visible.Origin.Y)
	w := min(bounds.Origin.X+bounds.Size.Width, visible.Origin.X+visible.Size.Width) - x
	h := min(bounds.Origin.Y+bounds.Size.Height, visible.Origin.Y+visible.Size.Height) - y
	if w <= 0 || h <= 0 {
		return windowFrame{}, false
	}
	bounds.Origin.X, bounds.Origin.Y = x, y
	bounds.Size.Width, bounds.Size.Height = w, h
	return bounds, true
}

func (s *statusItem) setPopoverShown(show bool) {
	if s.popover == 0 {
		return
	}
	if !show {
		s.stopOpening()
		if appkitbind.PopoverIsShown(s.popover) {
			appkitbind.PerformClosePopover(s.popover, 0)
		}
		return
	}
	if appkitbind.PopoverIsShown(s.popover) {
		return
	}
	if appkitbind.ApplicationIsActive(s.app) {
		if bounds, visible := statusAnchor(s.button); visible {
			s.stopOpening()
			s.showPopover(bounds)
			return
		}
	}
	s.armOpening()
	s.openWhenActive()
}

func (s *statusItem) showPopover(bounds windowFrame) {
	sel := objc.RegisterName
	const minY = 1 // NSRectEdgeMinY
	appkitbind.ShowPopover(s.popover, bounds, s.button, minY)
	s.popover.Send(sel("contentViewController")).Send(sel("view")).Send(sel("window")).Send(sel("makeKeyWindow"))
}

func (s *statusItem) post(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	var id uintptr
	id, err := queueAppTask(func() {
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
		if activeStatus.Load() == s {
			fn()
		}
	})
	if err == nil {
		s.pending[id] = struct{}{}
	}
}

func (s *statusItem) update(label string, symbol *string, style MenuBarLabelStyle) {
	sel := objc.RegisterName
	if style.Animate {
		animateStatusAlpha(s.button, 0.65, 0.08)
	}
	if symbol != nil {
		var image objc.ID
		if name := statusCString(*symbol); name != "" {
			image = appkitbind.SystemSymbolImage(windowString(name), windowString(label))
			appkitbind.SetImageTemplate(image, true)
		}
		s.button.Send(sel("setImage:"), image)
		const imageLeft = 2 // NSImageLeft
		s.button.Send(sel("setImagePosition:"), uint(imageLeft))
	}
	s.button.Send(sel("setAttributedTitle:"), attributedStatusLabel("", objc.ID(0)))
	s.button.Send(sel("setTitle:"), windowString(" "+label))
	if style.MonospacedDigits {
		fontClass := objc.ID(objc.GetClass("NSFont"))
		size := objc.Send[float64](fontClass, sel("systemFontSize"))
		font := fontClass.Send(sel("monospacedDigitSystemFontOfSize:weight:"), size, float64(0))
		if title := attributedStatusLabel(" "+label, font); title != 0 {
			s.button.Send(sel("setAttributedTitle:"), title)
		}
	}
	if style.Animate {
		animateStatusAlpha(s.button, 1, 0.12)
	}
}

var statusFontAttribute = sync.OnceValue(func() objc.ID {
	address, err := purego.Dlsym(purego.RTLD_DEFAULT, "NSFontAttributeName")
	if err != nil {
		return 0
	}
	// The exported variable holds an NSString pointer in the AppKit image.
	return *(*objc.ID)(*(*unsafe.Pointer)(unsafe.Pointer(&address)))
})

func attributedStatusLabel(label string, font objc.ID) objc.ID {
	sel := objc.RegisterName
	var attributes objc.ID
	if font != 0 {
		key := statusFontAttribute()
		if key == 0 {
			return 0
		}
		attributes = objc.ID(objc.GetClass("NSDictionary")).Send(sel("dictionaryWithObject:forKey:"), font, key)
	}
	title := objc.ID(objc.GetClass("NSAttributedString")).Send(sel("alloc")).Send(
		sel("initWithString:attributes:"), windowString(label), attributes,
	)
	return title.Send(sel("autorelease"))
}

func animateStatusAlpha(button objc.ID, alpha, duration float64) {
	sel := objc.RegisterName
	class := objc.ID(objc.GetClass("NSAnimationContext"))
	class.Send(sel("beginGrouping"))
	class.Send(sel("currentContext")).Send(sel("setDuration:"), duration)
	button.Send(sel("animator")).Send(sel("setAlphaValue:"), alpha)
	class.Send(sel("endGrouping"))
}

func (s *statusItem) close() error {
	activeStatus.CompareAndSwap(s, nil)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	for id := range s.pending {
		mainTasks.Delete(id)
	}
	s.pending = nil
	s.mu.Unlock()
	sel := objc.RegisterName
	if s.target != 0 {
		delete(statusTargets, s.target)
	}
	s.stopOpening()
	if s.button != 0 {
		s.button.Send(sel("setTarget:"), objc.ID(0))
		s.button.Send(sel("setAction:"), objc.SEL(0))
		s.button = 0
	}
	if s.target != 0 {
		s.target.Send(sel("release"))
		s.target = 0
	}
	if s.popover != 0 {
		appkitbind.ClosePopover(s.popover)
		appkitbind.SetPopoverContentViewController(s.popover, 0)
		s.popover.Send(sel("release"))
		s.popover = 0
	}
	if s.item != 0 {
		appkitbind.RemoveStatusItem(s.bar, s.item)
		s.item.Send(sel("release"))
		s.item = 0
	}
	var err error
	if s.render != nil {
		err = s.render.err
		s.render = nil
	}
	if s.host != nil {
		err = errors.Join(err, s.host.Err(), s.host.Close())
		s.host = nil
	}
	return err
}

// RunMenuBar runs a status-only app. Use nil content for a bare status item.
func RunMenuBar(config MenuBarConfig, content Viewable) error {
	config.Content = content
	return Run(App{MenuBar: &config})
}

// RunWithMenuBar opens a window and installs a status item with optional
// popover content. The status item remains active when the window closes.
func RunWithMenuBar(window WindowConfig, content Viewable, config MenuBarConfig, menuContent Viewable) error {
	window.Root = content
	config.Content = menuContent
	return Run(App{Windows: []WindowConfig{window}, MenuBar: &config})
}
