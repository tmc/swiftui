//go:build darwin && arm64

package pure

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func ExerciseCommandMenus() error {
	lib, err := swiftui.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	app := sharedApplication()
	sel := objc.RegisterName
	original := app.Send(sel("mainMenu"))
	original.Send(sel("retain"))
	defer original.Send(sel("release"))
	prior := newMenu("Prior menu")
	defer prior.Send(sel("release"))
	app.Send(sel("setMainMenu:"), prior)
	defer app.Send(sel("setMainMenu:"), original)
	oldWindowMenu := app.Send(sel("windowsMenu"))
	oldWindowMenu.Send(sel("retain"))
	defer oldWindowMenu.Send(sel("release"))
	priorWindowMenu := newMenu("Prior Window menu")
	defer priorWindowMenu.Send(sel("release"))
	app.Send(sel("setWindowsMenu:"), priorWindowMenu)
	defer app.Send(sel("setWindowsMenu:"), oldWindowMenu)

	queue, err := purego.Dlsym(purego.RTLD_DEFAULT, "_dispatch_main_q")
	if err != nil {
		return err
	}
	var when func(uint64, int64) uint64
	purego.RegisterLibFunc(&when, purego.RTLD_DEFAULT, "dispatch_time")
	var after func(uint64, uintptr, uintptr, uintptr)
	purego.RegisterLibFunc(&after, purego.RTLD_DEFAULT, "dispatch_after_f")
	appCalls, dynamicCalls := 0, 0
	enabled := false
	var item, target objc.ID
	defer func() {
		item.Send(sel("release"))
		target.Send(sel("release"))
	}()
	var outcome error
	var callback uintptr
	callback = purego.NewCallback(func(phase uintptr) {
		if phase == 0 {
			item, target, outcome = checkCommandMenu(app, &appCalls, &dynamicCalls, &enabled)
			if outcome != nil {
				stopApplicationLoop()
				return
			}
			after(when(0, int64(100*time.Millisecond)), queue, 1, callback)
			return
		}
		run := runningApp.Load()
		if run == nil || len(run.windows) != 0 {
			outcome = fmt.Errorf("command app failed to stay alive without a window")
			stopApplicationLoop()
			return
		}
		appMenu := app.Send(sel("mainMenu")).Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
		appMenu.Send(sel("performActionForItemAtIndex:"), 0)
		if appCalls != 2 {
			outcome = fmt.Errorf("application menu command after close fired %d times, want 2", appCalls)
			stopApplicationLoop()
			return
		}
		last := objc.Send[int](appMenu, sel("numberOfItems")) - 1
		if !strings.HasPrefix(menuTitle(appMenu.Send(sel("itemAtIndex:"), last)), "Quit ") {
			outcome = fmt.Errorf("application menu does not end with Quit")
			stopApplicationLoop()
			return
		}
		appMenu.Send(sel("performActionForItemAtIndex:"), last)
	})
	// Begin the assertion interval once AppKit services the main queue.
	startID, err := queueAppTask(func() {
		after(when(0, int64(500*time.Millisecond)), queue, 0, callback)
	})
	if err != nil {
		return err
	}
	defer mainTasks.Delete(startID)
	err = Run(App{
		Windows:  []WindowConfig{{ID: "main", Title: "Pure Menu Test", Root: Text("menu test")}},
		Settings: &SettingsConfig{Root: Text("settings")},
		Commands: []CommandGroup{
			{Title: "Ignored App Group Title", AppMenu: true, Items: []CommandItem{
				{Title: "App action", Action: func() { appCalls++ }},
				{Kind: "separator"},
			}},
			{Title: "Tools", Items: []CommandItem{
				{Title: "Nested", Children: []CommandItem{
					{Title: "Dynamic action", ShortcutKey: "r", ShortcutModifiers: ShortcutModifierCommand | ShortcutModifierShift, Enabled: func() bool { return enabled }, Action: func() { dynamicCalls++ }},
				}},
				{Title: "Close", SystemAction: "closeWindow", ShortcutKey: "w"},
			}},
		},
	})
	if err != nil || outcome != nil {
		return errors.Join(err, outcome)
	}
	if appCalls != 2 || app.Send(sel("mainMenu")) != prior {
		return fmt.Errorf("application command or prior menu lost across shutdown")
	}
	if app.Send(sel("windowsMenu")) != priorWindowMenu {
		return fmt.Errorf("prior Window menu was not restored")
	}
	if commandTargets[target] != nil || len(commandTargets) != 0 {
		return fmt.Errorf("closed application kept native command routing")
	}
	before := dynamicCalls
	target.Send(sel("purePerformCommand:"), item)
	if dynamicCalls != before {
		return fmt.Errorf("stale command reached retired application")
	}
	return nil
}

func checkCommandMenu(app objc.ID, appCalls, dynamicCalls *int, enabled *bool) (item, target objc.ID, err error) {
	sel := objc.RegisterName
	mainMenu := app.Send(sel("mainMenu"))
	appMenu := mainMenu.Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
	tools := mainMenu.Send(sel("itemAtIndex:"), 1).Send(sel("submenu"))
	if menuTitle(tools) != "Tools" ||
		menuTitle(mainMenu.Send(sel("itemAtIndex:"), 2).Send(sel("submenu"))) != "Edit" ||
		menuTitle(mainMenu.Send(sel("itemAtIndex:"), 3).Send(sel("submenu"))) != "Window" ||
		app.Send(sel("windowsMenu")) != mainMenu.Send(sel("itemAtIndex:"), 3).Send(sel("submenu")) {
		return 0, 0, fmt.Errorf("top-level AppKit menu order differs")
	}
	if menuTitle(appMenu.Send(sel("itemAtIndex:"), 0)) != "App action" ||
		!objc.Send[bool](appMenu.Send(sel("itemAtIndex:"), 1), sel("isSeparatorItem")) ||
		menuTitle(appMenu.Send(sel("itemAtIndex:"), 2)) != "Settings…" {
		return 0, 0, fmt.Errorf("custom AppMenu items did not precede standard commands")
	}
	appMenu.Send(sel("performActionForItemAtIndex:"), 0)
	if *appCalls != 1 {
		return 0, 0, fmt.Errorf("application menu command fired %d times", *appCalls)
	}

	submenu := tools.Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
	item = submenu.Send(sel("itemAtIndex:"), 0)
	target = item.Send(sel("target"))
	if key := objc.Send[string](item.Send(sel("keyEquivalent")), sel("UTF8String")); key != "r" {
		return 0, 0, fmt.Errorf("shortcut key = %q", key)
	}
	if flags := objc.Send[uint](item, sel("keyEquivalentModifierMask")); flags != 1<<20|1<<17 {
		return 0, 0, fmt.Errorf("shortcut modifiers = %#x", flags)
	}
	submenu.Send(sel("update"))
	if objc.Send[bool](item, sel("isEnabled")) {
		return 0, 0, fmt.Errorf("AppKit accepted disabled command")
	}
	submenu.Send(sel("performActionForItemAtIndex:"), 0)
	if *dynamicCalls != 0 {
		return 0, 0, fmt.Errorf("disabled command fired")
	}
	*enabled = true
	submenu.Send(sel("update"))
	if !objc.Send[bool](item, sel("isEnabled")) {
		return 0, 0, fmt.Errorf("AppKit did not revalidate enabled command")
	}
	submenu.Send(sel("performActionForItemAtIndex:"), 0)
	if *dynamicCalls != 1 {
		return 0, 0, fmt.Errorf("enabled native command fired %d times", *dynamicCalls)
	}
	const keyDown, keyR = 10, 15
	event := objc.ID(objc.GetClass("NSEvent")).Send(
		sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
		uint(keyDown), swiftui.CGPoint{}, uint(1<<20|1<<17), float64(0), 0, objc.ID(0),
		windowString("R"), windowString("r"), false, uint16(keyR),
	)
	if event == 0 || !objc.Send[bool](mainMenu, sel("performKeyEquivalent:"), event) || *dynamicCalls != 2 {
		return 0, 0, fmt.Errorf("native Command-Shift-R did not dispatch, count %d", *dynamicCalls)
	}
	closeItem := tools.Send(sel("itemAtIndex:"), 1)
	if flags := objc.Send[uint](closeItem, sel("keyEquivalentModifierMask")); flags != 1<<20 {
		return 0, 0, fmt.Errorf("default shortcut modifiers = %#x", flags)
	}
	tools.Send(sel("performActionForItemAtIndex:"), 1)
	if len(runningApp.Load().windows) != 0 {
		return 0, 0, fmt.Errorf("system closeWindow did not close the owned window")
	}
	item.Send(sel("retain"))
	target.Send(sel("retain"))
	return item, target, nil
}

func menuTitle(object objc.ID) string {
	return objc.Send[string](object.Send(objc.RegisterName("title")), objc.RegisterName("UTF8String"))
}
