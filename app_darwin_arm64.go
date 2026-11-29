//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui/internal/appkitbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ActivationPolicy specifies the AppKit Dock, menu and window behavior.
type ActivationPolicy int32

const (
	PolicyDefault ActivationPolicy = iota
	PolicyRegular
	PolicyAccessory
	PolicyProhibited
)

// WindowConfig describes an AppKit window. Window IDs must be unique.
type WindowConfig struct {
	ID             string
	Title          string
	Width, Height  float64
	Root           Viewable
	Render         func() Viewable // If non-nil, used in place of Root.
	HideOnLaunch   bool            // If true, the window is not opened on launch.
	FixedSize      bool            // If true, the window cannot be resized by the user.
	HiddenTitleBar bool
	Utility        bool
	Centered       bool
	RestoreFrame   bool // Save and restore AppKit frames by ID across runs unless Centered.
}

// SettingsConfig describes a fixed-size window opened through Settings…
// or [OpenWindow] with the ID "settings".
type SettingsConfig struct {
	Title         string
	Width, Height float64
	Root          Viewable
	Render        func() Viewable
}

// App describes a native application with windows, a status item, or both.
type App struct {
	Windows  []WindowConfig
	MenuBar  *MenuBarConfig
	Settings *SettingsConfig
	Commands []CommandGroup
	Policy   ActivationPolicy
	// StandardMenus installs the App and Edit menus and the Window menu
	// for a windowed app.
	StandardMenus bool
	// AlternateQuit adds the Option-Command-Q Quit and Close All Windows command.
	AlternateQuit bool
}

var (
	// ErrNoSurface is returned when an App configures neither a window nor a status item.
	ErrNoSurface = errors.New("swiftui: app configures no window or status item")
	// ErrWindowID is returned when an App configures duplicate or empty window IDs.
	ErrWindowID = errors.New("swiftui: app requires unique non-empty window IDs")
	// ErrNoWindow is returned when a window operation targets an unknown window ID.
	ErrNoWindow = errors.New("swiftui: no window with that ID")
	// ErrAppNotRunning is returned when an operation requires an active App run loop.
	ErrAppNotRunning = errors.New("swiftui: app is not running")
	// ErrAppRunning is returned when Run is called while an App is already running.
	ErrAppRunning = errors.New("swiftui: app is already running")
	// ErrMainThread is returned when a main-thread-only operation is called off the macOS main thread.
	ErrMainThread = errors.New("swiftui: operation requires the macOS main thread")
)

const settingsWindowID = "settings"

// Published only while the AppKit loop can service main-queue operations.
// All appRun fields other than done are confined to the main thread.
var (
	runningApp atomic.Pointer[appRun]
	appStarted bool
)

type appRun struct {
	app       objc.ID
	lib       *swiftuibind.Library
	delegate  objc.ID
	configs   map[string]WindowConfig
	windows   map[string]*appWindow
	ids       map[objc.ID]string
	positions map[string]appkitbind.CGPoint
	retiring  []*appWindow
	cleanupID uintptr
	keepOpen  bool
	done      chan struct{}
	err       error
}

type appWindow struct {
	id    objc.ID
	host  *Host
	route *windowRender
}

// Main locks the calling goroutine to its OS thread while body runs.
// Call Main from the program's main goroutine for AppKit operations.
func Main(body func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	body()
}

// Run opens the configured windows and runs AppKit. Closing the last window
// stops the event loop unless a status item or Commands are configured. These
// applications remain active after the last window closes.
// Call Run from the program's main goroutine, normally via
// [Main]. Windows are created when first shown, and recreated on reopen.
func Run(app App) (err error) {
	configs, launch, err := appWindows(app)
	if err != nil {
		return err
	}
	if err := validateMenuBar(app.MenuBar); err != nil {
		return err
	}
	if err := validateCommands(app.Commands); err != nil {
		return err
	}
	policy, err := nativeActivationPolicy(app.Policy, len(app.Windows) != 0)
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !onAppMainThread() {
		return ErrMainThread
	}
	if appStarted {
		return ErrAppRunning
	}
	appStarted = true
	defer func() { appStarted = false }()

	// Opening SwiftUI also loads AppKit for the class lookups below.
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lib.Close()) }()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	native := sharedApplication()
	if native == 0 {
		return fmt.Errorf("swiftui: get shared AppKit application")
	}
	sel := objc.RegisterName
	oldPolicy := int(appkitbind.ActivationPolicy(native))
	// AppKit can return false when asked to reapply the current policy.
	if policy != oldPolicy {
		if !appkitbind.SetActivationPolicy(native, int64(policy)) {
			return fmt.Errorf("swiftui: set activation policy from %d to %d", oldPolicy, policy)
		}
		defer appkitbind.SetActivationPolicy(native, int64(oldPolicy))
	}
	oldMenu := appkitbind.MainMenu(native)
	oldMenu.Send(sel("retain"))
	defer func() {
		appkitbind.SetMainMenu(native, oldMenu)
		oldMenu.Send(sel("release"))
	}()
	appkitbind.FinishLaunching(native)

	class, err := windowDelegate()
	if err != nil {
		return err
	}
	delegate := objc.ID(class).Send(sel("new"))
	if delegate == 0 {
		return fmt.Errorf("swiftui: create AppKit window delegate")
	}
	defer delegate.Send(sel("release"))
	run := &appRun{
		app:       native,
		lib:       lib,
		delegate:  delegate,
		configs:   configs,
		windows:   make(map[string]*appWindow),
		ids:       make(map[objc.ID]string),
		positions: make(map[string]appkitbind.CGPoint),
		keepOpen:  len(app.Commands) != 0 || app.MenuBar != nil,
		done:      make(chan struct{}),
	}
	defer func() { err = errors.Join(err, run.close()) }()
	for _, id := range launch {
		if _, err := run.open(id, false); err != nil {
			return err
		}
	}
	var status *statusItem
	if app.MenuBar != nil {
		status, err = newStatusItem(native, lib, *app.MenuBar)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, status.close()) }()
	}
	if len(app.Commands) != 0 || app.MenuBar != nil || app.StandardMenus || app.AlternateQuit {
		closeCommands, err := installCommandMenus(run, app)
		if err != nil {
			return err
		}
		defer closeCommands()
	} else if app.Settings != nil {
		if err := installSettingsMenu(native, delegate); err != nil {
			return err
		}
	}
	if policy == 0 {
		native.Send(sel("activateIgnoringOtherApps:"), true)
	}
	if len(launch) > 0 {
		run.windows[launch[0]].id.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	}
	runningApp.Store(run)
	defer func() {
		runningApp.Store(nil)
		close(run.done)
	}()
	if status != nil {
		status.start(app.MenuBar.OpenOnLaunch)
	}
	appkitbind.RunApplication(native)
	return nil
}

// OpenWindow shows the window with id or focuses it if already open.
// It must be called on the macOS main thread during [Run].
func OpenWindow(id string) error {
	run := runningApp.Load()
	if run == nil {
		return ErrAppNotRunning
	}
	if !onAppMainThread() {
		return ErrMainThread
	}
	_, err := run.open(id, true)
	return err
}

func appWindows(app App) (map[string]WindowConfig, []string, error) {
	if len(app.Windows) == 0 && app.MenuBar == nil {
		return nil, nil, ErrNoSurface
	}
	configs := make(map[string]WindowConfig, len(app.Windows)+1)
	launch := make([]string, 0, len(app.Windows))
	for _, win := range app.Windows {
		if win.ID == "" && len(app.Windows) == 1 && app.Settings == nil {
			win.ID = "main"
		}
		if win.ID == "" || strings.ContainsRune(win.ID, 0) || (win.ID == settingsWindowID && app.Settings != nil) {
			return nil, nil, ErrWindowID
		}
		if _, exists := configs[win.ID]; exists {
			return nil, nil, ErrWindowID
		}
		win, err := normalizeWindow(win)
		if err != nil {
			return nil, nil, err
		}
		configs[win.ID] = win
		if !win.HideOnLaunch {
			launch = append(launch, win.ID)
		}
	}
	if s := app.Settings; s != nil {
		win, err := normalizeWindow(WindowConfig{
			ID: settingsWindowID, Title: s.Title, Width: s.Width, Height: s.Height,
			Root: s.Root, Render: s.Render, FixedSize: true,
		})
		if err != nil {
			return nil, nil, err
		}
		configs[win.ID] = win
	}
	return configs, launch, nil
}

func normalizeWindow(win WindowConfig) (WindowConfig, error) {
	if win.Title == "" {
		win.Title = win.ID
	}
	if strings.ContainsRune(win.Title, 0) {
		return WindowConfig{}, fmt.Errorf("swiftui: window title contains NUL")
	}
	if win.Width == 0 {
		win.Width = 720
	}
	if win.Height == 0 {
		win.Height = 480
	}
	if !validWindowSize(win.Width, win.Height) {
		return WindowConfig{}, fmt.Errorf("swiftui: invalid dimensions for window %q", win.ID)
	}
	if win.Render == nil {
		root := win.Root
		win.Render = func() Viewable { return root }
	}
	return win, nil
}

func validWindowSize(width, height float64) bool {
	return width > 0 && height > 0 && !math.IsInf(width, 0) && !math.IsInf(height, 0)
}

func nativeActivationPolicy(policy ActivationPolicy, hasWindows bool) (int, error) {
	switch policy {
	case PolicyDefault:
		if !hasWindows {
			return 1, nil
		}
		return 0, nil
	case PolicyRegular:
		return 0, nil
	case PolicyAccessory:
		return 1, nil
	case PolicyProhibited:
		return 2, nil
	}
	return 0, fmt.Errorf("swiftui: invalid activation policy %d", policy)
}

func (a *appRun) open(id string, focus bool) (*appWindow, error) {
	config, ok := a.configs[id]
	if !ok {
		return nil, ErrNoWindow
	}
	if win := a.windows[id]; win != nil {
		if focus {
			win.id.Send(objc.RegisterName("makeKeyAndOrderFront:"), objc.ID(0))
		}
		return win, nil
	}

	// SwiftUI can choose a different configuration while detached. Measure
	// the hosting controller only after the window owns it.
	host, err := newHost(a.lib, config.Render, hostDefer)
	if err != nil {
		return nil, err
	}
	route, err := attachWindowRender(host)
	if err != nil {
		return nil, errors.Join(err, host.Close())
	}
	idObj, err := newConfiguredWindow(config, host)
	if err != nil {
		return nil, errors.Join(err, host.Close())
	}
	win := &appWindow{id: idObj, host: host, route: route}
	if err := measureAppWindow(win); err != nil {
		return nil, err
	}
	a.ids[idObj] = id
	a.windows[id] = win
	idObj.Send(objc.RegisterName("setDelegate:"), a.delegate)
	sel := objc.RegisterName
	switch {
	case config.Centered:
		idObj.Send(sel("center"))
	default:
		if point, ok := a.positions[id]; ok {
			appkitbind.SetWindowFrameOrigin(idObj, point)
		} else if !config.RestoreFrame || !objc.Send[bool](idObj, sel("setFrameUsingName:"), windowString(id)) {
			idObj.Send(sel("center"))
		}
	}
	if focus {
		idObj.Send(objc.RegisterName("makeKeyAndOrderFront:"), objc.ID(0))
		a.app.Send(objc.RegisterName("activateIgnoringOtherApps:"), true)
	} else {
		idObj.Send(objc.RegisterName("orderFront:"), objc.ID(0))
	}
	return win, nil
}

func measureAppWindow(win *appWindow) (err error) {
	ok := false
	defer func() {
		if !ok {
			err = errors.Join(err, win.close(true))
		}
	}()
	err = win.host.measureAttached()
	ok = err == nil
	return err
}

func (a *appRun) saveWindowFrame(window objc.ID) {
	if id := a.ids[window]; id != "" {
		if config := a.configs[id]; config.RestoreFrame && !config.Centered {
			window.Send(objc.RegisterName("saveFrameUsingName:"), windowString(id))
		}
	}
}

func (a *appRun) windowWillClose(idObj objc.ID) {
	id, ok := a.ids[idObj]
	if !ok {
		return
	}
	a.saveWindowFrame(idObj)
	frame := appkitbind.WindowFrame(idObj)
	a.positions[id] = frame.Origin
	win := a.windows[id]
	delete(a.windows, id)
	delete(a.ids, idObj)
	win.host.detachWindowRender()

	// Release the native window after AppKit has unwound windowWillClose:.
	a.retiring = append(a.retiring, win)
	if len(a.windows) == 0 && !a.keepOpen {
		stopApplicationLoop()
		return
	}
	if a.cleanupID == 0 {
		var err error
		a.cleanupID, err = queueAppTask(func() {
			a.cleanupID = 0
			a.drainRetiring()
		})
		a.err = errors.Join(a.err, err)
	}
}

func (a *appRun) quit() {
	for _, window := range a.windows {
		a.saveWindowFrame(window.id)
	}
	stopApplicationLoop()
}

func (a *appRun) quitAndCloseWindows() {
	for _, window := range a.windows {
		window.id.Send(objc.RegisterName("close"))
	}
	stopApplicationLoop()
}

func (a *appRun) drainRetiring() {
	for _, win := range a.retiring {
		a.err = errors.Join(a.err, win.close(false))
	}
	a.retiring = nil
}

func (a *appRun) close() error {
	if a.cleanupID != 0 {
		mainTasks.Delete(a.cleanupID)
	}
	a.drainRetiring()
	for _, win := range a.windows {
		a.err = errors.Join(a.err, win.close(true))
	}
	return a.err
}

func (w *appWindow) close(open bool) error {
	sel := objc.RegisterName
	w.id.Send(sel("setDelegate:"), objc.ID(0))
	w.id.Send(sel("setContentViewController:"), objc.ID(0))
	if open {
		w.id.Send(sel("close"))
	}
	w.id.Send(sel("release"))
	return errors.Join(w.route.err, w.host.Err(), w.host.Close())
}

func installSettingsMenu(app, delegate objc.ID) error {
	sel := objc.RegisterName
	menu := objc.ID(objc.GetClass("NSMenu")).Send(sel("new"))
	appItem := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("new"))
	submenu := objc.ID(objc.GetClass("NSMenu")).Send(sel("new"))
	item := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("alloc")).Send(
		sel("initWithTitle:action:keyEquivalent:"), windowString("Settings…"),
		sel("pureOpenSettings:"), windowString(","),
	)
	defer menu.Send(sel("release"))
	defer appItem.Send(sel("release"))
	defer submenu.Send(sel("release"))
	defer item.Send(sel("release"))
	if menu == 0 || appItem == 0 || submenu == 0 || item == 0 {
		return fmt.Errorf("swiftui: create AppKit Settings menu")
	}
	const command = 1 << 20 // NSEventModifierFlagCommand
	item.Send(sel("setKeyEquivalentModifierMask:"), uint(command))
	item.Send(sel("setTarget:"), delegate)
	submenu.Send(sel("addItem:"), item)
	appItem.Send(sel("setSubmenu:"), submenu)
	menu.Send(sel("addItem:"), appItem)
	app.Send(sel("setMainMenu:"), menu)
	return nil
}

var mainThreadCheck = sync.OnceValue(func() func() int32 {
	var pthreadMain func() int32
	purego.RegisterLibFunc(&pthreadMain, purego.RTLD_DEFAULT, "pthread_main_np")
	return pthreadMain
})

func onAppMainThread() bool {
	return mainThreadCheck()() != 0
}

// RunOnMain runs fn on the main thread of the running [App] and waits for
// it to return. It calls fn directly when already on the main thread.
// Use it for AppKit work started from other goroutines, such as
// accessibility requests aimed at the app's own windows, which AppKit
// services only on the main thread. It returns [ErrAppNotRunning] if no
// App is running.
func RunOnMain(fn func()) error {
	return runOnAppMain(fn)
}

// runOnAppMain invokes fn inline on the main thread. A background caller
// needs an active Run and is released if the AppKit event loop stops.
func runOnAppMain(fn func()) error {
	if onAppMainThread() {
		fn()
		return nil
	}
	run := runningApp.Load()
	if run == nil {
		return ErrAppNotRunning
	}
	done := make(chan struct{})
	id, err := queueAppTask(func() {
		if runningApp.Load() == run {
			fn()
			close(done)
		}
	})
	if err != nil {
		return err
	}
	defer mainTasks.Delete(id)
	select {
	case <-done:
		return nil
	case <-run.done:
		select {
		case <-done:
			return nil
		default:
			return ErrAppNotRunning
		}
	}
}
