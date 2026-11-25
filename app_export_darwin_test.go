//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func ProbeAppMainInactive() error {
	return runOnAppMain(func() { panic("unexpected main dispatch") })
}

// ExerciseAppLifecycle runs native checks in AppKit's event loop on the main
// thread. An independent verifier calls it through the test main harness.
func ExerciseAppLifecycle() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	app := sharedApplication()
	sel := objc.RegisterName
	oldPolicy := objc.Send[int](app, sel("activationPolicy"))
	originalMenu := app.Send(sel("mainMenu"))
	originalMenu.Send(sel("retain"))
	defer originalMenu.Send(sel("release"))
	oldMenu := objc.ID(objc.GetClass("NSMenu")).Send(sel("new"))
	defer oldMenu.Send(sel("release"))
	app.Send(sel("setMainMenu:"), oldMenu)
	defer app.Send(sel("setMainMenu:"), originalMenu)
	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return err
	}
	var when func(uint64, int64) uint64
	purego.RegisterLibFunc(&when, purego.RTLD_DEFAULT, "dispatch_time")
	var after func(uint64, uintptr, uintptr, uintptr)
	purego.RegisterLibFunc(&after, purego.RTLD_DEFAULT, "dispatch_after_f")

	var outcome error
	var renderCount int
	backgroundResult := make(chan error, 1)
	callback := purego.NewCallback(func(uintptr) {
		run := runningApp.Load()
		if run == nil {
			outcome = fmt.Errorf("Run did not publish active app")
			stopApplicationLoop()
			return
		}
		if err := checkActiveWindows(run, func() int { return renderCount }); err != nil {
			outcome = err
			stopApplicationLoop()
			return
		}
		go func() {
			var callbackErr error
			if err := OpenWindow("main"); !errors.Is(err, ErrMainThread) {
				callbackErr = fmt.Errorf("background OpenWindow = %v", err)
			}
			err := runOnAppMain(func() {
				if !onAppMainThread() {
					callbackErr = fmt.Errorf("background action did not enter main")
				}
				for _, win := range run.windows {
					win.id.Send(sel("close"))
				}
			})
			backgroundResult <- errors.Join(callbackErr, err)
		}()
	})
	// Begin the assertion interval once AppKit services the main queue.
	startID, err := queueAppTask(func() {
		after(when(0, int64(500*time.Millisecond)), queue, 0, callback)
	})
	if err != nil {
		return err
	}
	defer mainTasks.Delete(startID)

	hidden, fixed := false, false
	err = Run(App{
		Windows: []WindowConfig{
			{ID: "main", Title: "Pure Lifecycle Main", Root: Text("main")},
			{ID: "fixed", Title: "Pure Lifecycle Fixed", Width: 260, Height: 180, Resizable: &fixed, HiddenTitleBar: true, Root: Text("fixed")},
			{ID: "tools", Title: "Pure Lifecycle Tools", Utility: true, OpenOnLaunch: &hidden, Render: func() Viewable {
				renderCount++
				return Text("tools")
			}},
		},
		Settings: &SettingsConfig{Root: Text("settings")},
	})
	if err != nil || outcome != nil {
		return errors.Join(err, outcome)
	}
	select {
	case err := <-backgroundResult:
		if err != nil {
			return err
		}
	case <-time.After(time.Second):
		return fmt.Errorf("background main call was stranded")
	}
	if runningApp.Load() != nil || !errors.Is(OpenWindow("main"), ErrAppNotRunning) {
		return fmt.Errorf("app remained active after last window closed")
	}
	if app.Send(sel("mainMenu")) != oldMenu {
		return fmt.Errorf("prior main menu was not restored: got %#x, want %#x", app.Send(sel("mainMenu")), oldMenu)
	}
	if objc.Send[int](app, sel("activationPolicy")) != oldPolicy {
		return fmt.Errorf("prior activation policy was not restored")
	}
	return nil
}

func checkActiveWindows(run *appRun, renderCount func() int) error {
	sel := objc.RegisterName
	if err := OpenWindow("missing"); !errors.Is(err, ErrNoWindow) {
		return fmt.Errorf("OpenWindow unknown ID = %v", err)
	}
	if err := Run(App{Windows: []WindowConfig{{Root: Text("nested")}}}); !errors.Is(err, ErrAppRunning) {
		return fmt.Errorf("nested Run = %v", err)
	}
	main, fixed := run.windows["main"], run.windows["fixed"]
	if main == nil || fixed == nil || !objc.Send[bool](main.id, sel("isVisible")) || !objc.Send[bool](fixed.id, sel("isVisible")) {
		return fmt.Errorf("ordinary launch windows are not visible")
	}
	if got := run.app.Send(sel("keyWindow")); got != main.id {
		return fmt.Errorf("initial key window = %#x, want %#x", got, main.id)
	}
	if run.windows["tools"] != nil || run.windows[settingsWindowID] != nil || renderCount() != 0 {
		return fmt.Errorf("deferred windows were created at startup")
	}
	style := objc.Send[uint](fixed.id, sel("styleMask"))
	if style&(1<<3) != 0 || style&(1<<15) == 0 || objc.Send[int](fixed.id, sel("titleVisibility")) != 1 {
		return fmt.Errorf("fixed hidden-title window style = %#x", style)
	}
	want := swiftuibind.CGSize{Width: 260, Height: 180}
	frame := objc.Send[windowFrame](fixed.id, sel("frame"))
	content := objc.Send[windowFrame](fixed.id, sel("contentRectForFrameRect:"), frame)
	if content.Size != want {
		return fmt.Errorf("fixed content size = %+v, want %+v", content.Size, want)
	}
	for range 5 {
		if err := OpenWindow("fixed"); err != nil {
			return err
		}
		if run.windows["fixed"] != fixed {
			return fmt.Errorf("OpenWindow replaced an open window")
		}
	}

	if err := OpenWindow("tools"); err != nil {
		return err
	}
	tools := run.windows["tools"]
	if renderCount() == 0 || !objc.Send[bool](tools.id, sel("isFloatingPanel")) || !objc.Send[bool](tools.id, sel("hidesOnDeactivate")) || objc.Send[int](tools.id, sel("level")) <= objc.Send[int](main.id, sel("level")) {
		return fmt.Errorf("deferred utility panel options were not applied")
	}
	firstRenderCount := renderCount()
	token := tools.host.windowRenderID
	tools.id.Send(sel("close"))
	dispatchMain(token)
	if run.windows["tools"] != nil || tools.host.windowRenderID != 0 {
		return fmt.Errorf("closed utility window retained its route")
	}
	if err := OpenWindow("tools"); err != nil {
		return err
	}
	if run.windows["tools"].id == tools.id || renderCount() <= firstRenderCount {
		return fmt.Errorf("reopen did not recreate the window and its hosted content")
	}

	menu := run.app.Send(sel("mainMenu")).Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
	item := menu.Send(sel("itemAtIndex:"), 0)
	if got := objc.Send[string](item.Send(sel("keyEquivalent")), sel("UTF8String")); got != "," {
		return fmt.Errorf("Settings shortcut = %q", got)
	}
	menu.Send(sel("performActionForItemAtIndex:"), 0)
	settings := run.windows[settingsWindowID]
	if settings == nil {
		return fmt.Errorf("Settings menu did not open native window")
	}
	if err := OpenWindow("settings"); err != nil || run.windows[settingsWindowID] != settings {
		return fmt.Errorf("Settings alias did not focus existing window: %w", err)
	}
	return nil
}

// ExerciseAppInitialRenderFailure checks that an initial error or panic
// removes the window and its render route before Run returns.
func ExerciseAppInitialRenderFailure() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	app := sharedApplication()
	sel := objc.RegisterName
	windows := func() uint {
		pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
		defer pool.Send(sel("drain"))
		return objc.Send[uint](app.Send(sel("windows")), sel("count"))
	}
	routes := func() int {
		n := 0
		windowRenders.Range(func(_, _ any) bool { n++; return true })
		return n
	}
	want := errors.New("initial render failure")
	for _, panics := range []bool{false, true} {
		beforeWindows, beforeRoutes := windows(), routes()
		config := WindowConfig{
			Title: "Failed Initial Render",
			Render: func() Viewable {
				if panics {
					panic(want)
				}
				return View{build: func(*Scope) (swiftuibind.View, error) {
					return nil, want
				}}
			},
		}
		run := &appRun{app: app, lib: lib, configs: map[string]WindowConfig{"main": config}}
		if err := func() (err error) {
			pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
			defer pool.Send(sel("drain"))
			defer func() {
				if got := recover(); got != nil {
					if panics && got == want {
						err = nil
						return
					}
					err = fmt.Errorf("initial render panic = %v", got)
				}
			}()
			_, err = run.open("main", false)
			if !panics && errors.Is(err, want) {
				return nil
			}
			return fmt.Errorf("initial render returned %v, expected panic=%v", err, panics)
		}(); err != nil {
			return err
		}
		if windows() != beforeWindows || routes() != beforeRoutes {
			return fmt.Errorf("failed initial render (panic=%v): windows %d -> %d, render routes %d -> %d", panics, beforeWindows, windows(), beforeRoutes, routes())
		}
	}
	return nil
}
