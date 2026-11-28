//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func CheckSystemSoundLookup() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	if systemSound("Glass") == 0 || systemSound("tmc nonexistent test sound") != 0 {
		return fmt.Errorf("AppKit named sound lookup did not distinguish present and absent")
	}
	PlaySystemSound("tmc nonexistent test sound")
	return nil
}

func ExerciseMenuBarPopover() error {
	state := NewState("Timer")
	content := VStack(Text("Timer"), Button("Reset", func() { state.Set("reset") }))
	var item *statusItem
	var beforeImage objc.ID
	return statusTestRun(func() error {
		return RunMenuBar(MenuBarConfig{Label: "25:00", SystemImage: "timer", Width: 280, OpenOnLaunch: true}, content)
	},
		func() error {
			item = activeStatus.Load()
			if item == nil {
				return fmt.Errorf("status item not active")
			}
			sel := objc.RegisterName
			if policy := objc.Send[int](item.app, sel("activationPolicy")); policy != 1 {
				return fmt.Errorf("status-only activation policy = %d, want accessory", policy)
			}
			if !objc.Send[bool](item.popover, sel("isShown")) || item.popover.Send(sel("contentViewController")) == 0 || item.host == nil {
				bounds, visible := statusAnchor(item.button)
				return fmt.Errorf("populated SwiftUI popover never opened on launch (shown=%v active=%v opening=%v anchorVisible=%v bounds=%+v)",
					objc.Send[bool](item.popover, sel("isShown")),
					objc.Send[bool](item.app, sel("isActive")),
					item.opening, visible, bounds)
			}
			size := objc.Send[swiftuibind.CGSize](item.popover, sel("contentSize"))
			if size.Width != 280 || !(size.Height > 1 && size.Height < 250) {
				return fmt.Errorf("intrinsic popover size = %+v", size)
			}
			beforeImage = item.button.Send(sel("image"))
			if beforeImage == 0 || !objc.Send[bool](beforeImage, sel("isTemplate")) || statusButtonTitle(item.button) != " 25:00" {
				return fmt.Errorf("initial native image or timer label is incorrect")
			}

			go func() {
				UpdateMenuBarLabelStyled("24:59", MenuBarLabelStyle{MonospacedDigits: true, Animate: true})
				UpdateMenuBarStatus("24:58", "bell", MenuBarLabelStyle{MonospacedDigits: true})
			}()
			return nil
		},
		func() error {
			sel := objc.RegisterName
			image := item.button.Send(sel("image"))
			title := item.button.Send(sel("attributedTitle"))
			label := objc.Send[string](title.Send(sel("string")), sel("UTF8String"))
			if image == 0 || image == beforeImage || label != " 24:58" {
				return fmt.Errorf("worker update label/image not applied: label=%q image=%#x", label, image)
			}
			if title.Send(sel("attribute:atIndex:effectiveRange:"), statusFontAttribute(), 1, objc.ID(0)) == 0 {
				return fmt.Errorf("native status title has no monospaced font attribute")
			}
			if !objc.Send[bool](item.popover, sel("isShown")) {
				return fmt.Errorf("popover dismissed during label updates before the native action (active=%v)", objc.Send[bool](item.app, sel("isActive")))
			}
			return sendStatusButtonAction(item)
		},
		func() error {
			sel := objc.RegisterName
			if objc.Send[bool](item.popover, sel("isShown")) {
				return fmt.Errorf("native status action did not close popover")
			}
			return sendStatusButtonAction(item)
		},
		func() error {
			if !objc.Send[bool](item.popover, objc.RegisterName("isShown")) {
				bounds, visible := statusAnchor(item.button)
				return fmt.Errorf("native status action did not reopen popover (active=%v anchorVisible=%v bounds=%+v)",
					objc.Send[bool](item.app, objc.RegisterName("isActive")), visible, bounds)
			}
			UpdateMenuBarStatus("clear image", "", MenuBarLabelStyle{})
			return nil
		},
		func() error {
			if item.button.Send(objc.RegisterName("image")) != 0 || statusButtonTitle(item.button) != " clear image" {
				return fmt.Errorf("empty symbol did not remove image")
			}
			return nil
		},
		func() error { return nil },
	)
}

func ExerciseCombinedMenuBar() error {
	return statusTestRun(func() error {
		return RunWithMenuBar(
			WindowConfig{Title: "Status owner"}, Text("Window"),
			MenuBarConfig{Label: "Combined", Width: 210, Height: 130}, Text("Popover"),
		)
	},
		func() error {
			item := activeStatus.Load()
			runner := runningApp.Load()
			if item == nil || runner == nil || len(runner.windows) != 1 {
				return fmt.Errorf("combined run missing a native surface")
			}
			sel := objc.RegisterName
			if policy := objc.Send[int](item.app, sel("activationPolicy")); policy != 0 {
				return fmt.Errorf("combined activation policy = %d, want regular", policy)
			}
			if objc.Send[bool](item.popover, sel("isShown")) {
				return fmt.Errorf("combined popover was unexpectedly shown")
			}
			size := objc.Send[swiftuibind.CGSize](item.popover, sel("contentSize"))
			if size != (swiftuibind.CGSize{Width: 210, Height: 130}) {
				return fmt.Errorf("fixed popover size = %+v", size)
			}
			for _, window := range runner.windows {
				window.id.Send(sel("close"))
			}
			return nil
		},
		func() error {
			runner := runningApp.Load()
			item := activeStatus.Load()
			if runner == nil || len(runner.windows) != 0 || item == nil {
				return fmt.Errorf("status item did not keep app running after close")
			}
			return sendStatusButtonAction(item)
		},
		func() error {
			if !objc.Send[bool](activeStatus.Load().popover, objc.RegisterName("isShown")) {
				item := activeStatus.Load()
				bounds, visible := statusAnchor(item.button)
				return fmt.Errorf("status item ceased opening its popover after window close (active=%v opening=%v anchorVisible=%v bounds=%+v)",
					objc.Send[bool](item.app, objc.RegisterName("isActive")),
					item.opening, visible, bounds)
			}
			return nil
		},
	)
}

func ExerciseBareStatusItem() error {
	return statusTestRun(func() error {
		return RunMenuBar(MenuBarConfig{Label: "Bare", OpenOnLaunch: true}, View{})
	}, func() error {
		s := activeStatus.Load()
		if s == nil || s.button == 0 || s.popover != 0 || s.host != nil ||
			s.button.Send(objc.RegisterName("target")) != 0 || statusButtonTitle(s.button) != " Bare" {
			return fmt.Errorf("bare status item unexpectedly hosted a popover or has no button")
		}
		return nil
	})
}

func sendStatusButtonAction(item *statusItem) error {
	sel := objc.RegisterName
	// Route the installed control action through AppKit. performClick: can
	// dismiss a transient popover before the action reaches our target.
	action := objc.Send[objc.SEL](item.button, sel("action"))
	target := item.button.Send(sel("target"))
	if !objc.Send[bool](item.app, sel("sendAction:to:from:"), action, target, item.button) {
		return fmt.Errorf("AppKit did not dispatch the status control's action")
	}
	return nil
}

func statusButtonTitle(button objc.ID) string {
	sel := objc.RegisterName
	return objc.Send[string](button.Send(sel("title")), sel("UTF8String"))
}

var statusTestRoutes = make(map[uintptr]func())
var statusTestCallback = sync.OnceValue(func() uintptr {
	return purego.NewCallback(func(id uintptr) {
		if fn := statusTestRoutes[id]; fn != nil {
			fn()
		}
	})
})

// statusTestRun gives AppKit time to handle queued native updates between
// assertions. The final phase quits through the real application menu.
func statusTestRun(runApp func() error, steps ...func() error) error {
	const applicationDefined = 0 // NSPopoverBehaviorApplicationDefined
	oldBehavior := popoverBehavior.Swap(applicationDefined)
	defer popoverBehavior.Store(oldBehavior)

	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return err
	}
	var when func(uint64, int64) uint64
	purego.RegisterLibFunc(&when, purego.RTLD_DEFAULT, "dispatch_time")
	var after func(uint64, uintptr, uintptr, uintptr)
	purego.RegisterLibFunc(&after, purego.RTLD_DEFAULT, "dispatch_after_f")

	id, err := newDispatchID()
	if err != nil {
		return err
	}
	var outcome error
	var item *statusItem
	var phase int
	statusTestRoutes[id] = func() {
		s := activeStatus.Load()
		if s == nil {
			outcome = fmt.Errorf("status state missing")
			stopApplicationLoop()
			return
		}
		if s.opening {
			after(when(0, int64(25*time.Millisecond)), queue, id, statusTestCallback())
			return
		}
		item = s
		outcome = steps[phase]()
		phase++
		if outcome != nil {
			stopApplicationLoop()
			return
		}
		if phase == len(steps) {
			sel := objc.RegisterName
			appMenu := s.app.Send(sel("mainMenu")).Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
			appMenu.Send(sel("performActionForItemAtIndex:"), objc.Send[int](appMenu, sel("numberOfItems"))-1)
			return
		}
		after(when(0, int64(600*time.Millisecond)), queue, id, statusTestCallback())
	}
	defer delete(statusTestRoutes, id)
	// Start the observation period on the main queue. Loading frameworks
	// and constructing AppKit surfaces can take longer than the interval
	// before Run starts servicing this queue.
	startID, err := queueAppTask(func() {
		after(when(0, int64(500*time.Millisecond)), queue, id, statusTestCallback())
	})
	if err != nil {
		return err
	}
	defer mainTasks.Delete(startID)
	err = runApp()
	if err != nil || outcome != nil {
		return errors.Join(err, outcome)
	}
	if phase != len(steps) || activeStatus.Load() != nil || !item.closed || len(item.pending) != 0 || len(statusTargets) != 0 {
		return fmt.Errorf("status loop stopped early or retained callback state after Quit")
	}
	return nil
}

func ProbeIntrinsicStatusSize() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	if app := sharedApplication(); app == 0 {
		return fmt.Errorf("get AppKit for headless sizing")
	}
	s := &statusItem{pending: make(map[uintptr]struct{})}
	defer s.close()
	if err := s.buildPopover(lib, MenuBarConfig{Width: 280, Content: VStack(Text("Timer"), Text("Controls"))}); err != nil {
		return err
	}
	sel := objc.RegisterName
	const transient = 1 // NSPopoverBehaviorTransient
	if got := objc.Send[int64](s.popover, sel("behavior")); got != transient {
		return fmt.Errorf("default popover behavior = %d, want transient (%d)", got, transient)
	}
	size := objc.Send[swiftuibind.CGSize](s.popover, sel("contentSize"))
	fitting, err := s.host.FittingSize()
	if err != nil {
		return err
	}
	if size.Width != 280 || size.Height < 2 || fitting.Width != 280 || fitting.Height < 2 {
		return fmt.Errorf("headless intrinsic popover size=%+v fitting=%+v", size, fitting)
	}
	return nil
}

func ProbeStatusQueueTeardown() error {
	first := &statusItem{pending: make(map[uintptr]struct{})}
	activeStatus.Store(first)
	stale := false
	first.post(func() { stale = true })
	var oldID uintptr
	for id := range first.pending {
		oldID = id
	}
	posted := make(chan struct{})
	go func() {
		defer close(posted)
		for range 32 {
			first.post(func() { stale = true })
		}
	}()
	if err := first.close(); err != nil {
		return err
	}
	<-posted
	if oldID == 0 {
		return fmt.Errorf("status callback was not scheduled")
	}
	second := &statusItem{pending: make(map[uintptr]struct{})}
	activeStatus.Store(second)
	defer second.close()
	ran := false
	second.post(func() { ran = true })
	var newID uintptr
	for id := range second.pending {
		newID = id
	}
	dispatchMain(oldID)
	if stale || ran || newID <= oldID {
		return fmt.Errorf("retired status callback reached a host or reused an ID")
	}
	dispatchMain(newID)
	if !ran {
		return fmt.Errorf("live status task did not run")
	}
	return nil
}

func ExerciseMenuBarPolicyRestoration() (err error) {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	app := sharedApplication()
	sel := objc.RegisterName
	const accessory = 1
	policy := func() int { return objc.Send[int](app, sel("activationPolicy")) }
	if old := policy(); old != accessory {
		if !objc.Send[bool](app, sel("setActivationPolicy:"), accessory) {
			return fmt.Errorf("switch fixture to accessory activation policy from %d", old)
		}
		defer func() {
			if !objc.Send[bool](app, sel("setActivationPolicy:"), old) {
				err = errors.Join(err, fmt.Errorf("restore fixture activation policy %d", old))
			}
		}()
	}
	for _, run := range []func() error{ExerciseBareStatusItem, ExerciseCombinedMenuBar, ExerciseBareStatusItem} {
		if err := run(); err != nil {
			return err
		}
		if got := policy(); got != accessory {
			return fmt.Errorf("restored activation policy = %d, want accessory", got)
		}
	}
	return nil
}

// ExerciseMenuBarDelayedAnchor keeps the native positioning view hidden
// across application activation, then reveals it while Run is still active.
func ExerciseMenuBarDelayedAnchor() error {
	sel := objc.RegisterName
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return err
	}
	var when func(uint64, int64) uint64
	purego.RegisterLibFunc(&when, purego.RTLD_DEFAULT, "dispatch_time")
	var after func(uint64, uintptr, uintptr, uintptr)
	purego.RegisterLibFunc(&after, purego.RTLD_DEFAULT, "dispatch_after_f")
	token, err := newDispatchID()
	if err != nil {
		return err
	}
	defer delete(statusTestRoutes, token)

	var fixtureErr error
	var item *statusItem
	var active time.Time
	var revealed bool
	statusTestRoutes[token] = func() {
		if !objc.Send[bool](item.app, sel("isActive")) {
			after(when(0, int64(10*time.Millisecond)), queue, token, statusTestCallback())
			return
		}
		if active.IsZero() {
			active = time.Now()
		}
		if time.Since(active) < 100*time.Millisecond {
			after(when(0, int64(10*time.Millisecond)), queue, token, statusTestCallback())
			return
		}
		if !item.opening || objc.Send[bool](item.popover, sel("isShown")) {
			fixtureErr = fmt.Errorf("popover launch did not wait for its hidden positioning view")
		}
		item.button.Send(sel("setHidden:"), false)
		revealed = true
	}

	return statusTestRun(func() error {
		hideID, err := queueAppTask(func() {
			item = activeStatus.Load()
			if item == nil {
				fixtureErr = fmt.Errorf("status item missing before hiding the positioning view")
				return
			}
			item.button.Send(sel("setHidden:"), true)
			after(when(0, int64(10*time.Millisecond)), queue, token, statusTestCallback())
		})
		if err != nil {
			return err
		}
		defer mainTasks.Delete(hideID)
		return RunMenuBar(MenuBarConfig{Label: "Delayed anchor", OpenOnLaunch: true}, Text("Popover"))
	}, func() error {
		if fixtureErr != nil {
			return fixtureErr
		}
		if !revealed || !objc.Send[bool](item.popover, sel("isShown")) {
			return fmt.Errorf("popover launch did not finish after showing the positioning view")
		}
		return nil
	})
}

func ProbeStatusDoubleClose() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	app := sharedApplication()
	if app == 0 {
		return fmt.Errorf("get AppKit for status double-close probe")
	}
	s, err := newStatusItem(app, lib, MenuBarConfig{
		Label:   "DoubleClose",
		Width:   200,
		Content: Text("Popover"),
	})
	if err != nil {
		return err
	}
	if s.item == 0 || s.button == 0 || s.target == 0 || s.popover == 0 || s.host == nil {
		_ = s.close()
		return fmt.Errorf("statusItem missing native handles before close: item=%#x button=%#x target=%#x popover=%#x host=%v",
			s.item, s.button, s.target, s.popover, s.host != nil)
	}
	if err := s.close(); err != nil {
		return fmt.Errorf("first close: %w", err)
	}
	if !s.closed || s.item != 0 || s.button != 0 || s.target != 0 || s.popover != 0 || s.host != nil || s.render != nil {
		return fmt.Errorf("handles not zeroed after first close: closed=%v item=%#x button=%#x target=%#x popover=%#x",
			s.closed, s.item, s.button, s.target, s.popover)
	}
	if err := s.close(); err != nil {
		return fmt.Errorf("second close: %w", err)
	}
	if len(statusTargets) != 0 {
		return fmt.Errorf("statusTargets retained %d entries after double close", len(statusTargets))
	}
	return nil
}
