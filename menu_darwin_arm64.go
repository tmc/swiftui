//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"
)

// CommandGroup inserts items in the application menu when AppMenu is true.
// Otherwise the group creates a top-level menu with Title.
type CommandGroup struct {
	Title   string
	AppMenu bool
	Items   []CommandItem
}

// CommandItem describes a menu command, a submenu, or a separator.
type CommandItem struct {
	Kind              string
	Title             string
	ShortcutKey       string
	ShortcutModifiers ShortcutModifier
	SystemAction      string
	Action            func()
	Enabled           func() bool
	Children          []CommandItem
}

// ShortcutModifier is a bit mask of keyboard shortcut modifiers.
// An item with a key and no explicit modifiers uses Command.
type ShortcutModifier uint8

const (
	ShortcutModifierCommand ShortcutModifier = 1 << iota
	ShortcutModifierShift
	ShortcutModifierOption
	ShortcutModifierControl
)

func (m ShortcutModifier) appKitMask() uint {
	if m == 0 {
		m = ShortcutModifierCommand
	}
	var mask uint
	if m&ShortcutModifierCommand != 0 {
		mask |= 1 << 20
	}
	if m&ShortcutModifierShift != 0 {
		mask |= 1 << 17
	}
	if m&ShortcutModifierOption != 0 {
		mask |= 1 << 19
	}
	if m&ShortcutModifierControl != 0 {
		mask |= 1 << 18
	}
	return mask
}

func validateCommands(groups []CommandGroup) error {
	for _, group := range groups {
		if strings.ContainsRune(group.Title, 0) {
			return fmt.Errorf("swiftui: command group title contains NUL")
		}
		if err := validateCommandItems(group.Items); err != nil {
			return err
		}
	}
	return nil
}

func validateCommandItems(items []CommandItem) error {
	for _, item := range items {
		if strings.ContainsRune(item.Title, 0) || strings.ContainsRune(item.ShortcutKey, 0) {
			return fmt.Errorf("swiftui: command title or shortcut contains NUL")
		}
		const allModifiers = ShortcutModifierCommand | ShortcutModifierShift | ShortcutModifierOption | ShortcutModifierControl
		if item.ShortcutModifiers & ^allModifiers != 0 {
			return fmt.Errorf("swiftui: invalid command shortcut modifiers %#x", item.ShortcutModifiers)
		}
		if err := validateCommandItems(item.Children); err != nil {
			return err
		}
	}
	return nil
}

// Native menu objects retain their children. Menu items weakly reference the
// dispatch target, which is owned by this installation. AppKit invokes both
// methods on the main thread, so these routes require no locks.
type commandMenus struct {
	run      *appRun
	target   objc.ID
	priorWin objc.ID
	commands map[uintptr]CommandItem
}

var (
	commandTargets     = make(map[objc.ID]*commandMenus)
	commandTargetClass = sync.OnceValues(registerCommandTarget)
)

func registerCommandTarget() (objc.Class, error) {
	sel := objc.RegisterName
	return objc.RegisterClass("TMCPureSwiftUICommandTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("purePerformCommand:"), Fn: func(target objc.ID, _ objc.SEL, item objc.ID) {
			if menus := commandTargets[target]; menus != nil {
				menus.perform(item)
			}
		}},
		{Cmd: sel("validateMenuItem:"), Fn: func(target objc.ID, _ objc.SEL, item objc.ID) bool {
			menus := commandTargets[target]
			return menus != nil && menus.enabled(item)
		}},
	})
}

func (m *commandMenus) command(item objc.ID) (CommandItem, bool) {
	tag := objc.Send[int](item, objc.RegisterName("tag"))
	command, ok := m.commands[uintptr(tag)]
	return command, ok
}

func (m *commandMenus) enabled(item objc.ID) bool {
	command, ok := m.command(item)
	if !ok || (command.Enabled != nil && !command.Enabled()) {
		return false
	}
	if command.Action != nil {
		return true
	}
	return m.systemTarget(command.SystemAction, item) != 0
}

func (m *commandMenus) perform(item objc.ID) {
	command, ok := m.command(item)
	if !ok || (command.Enabled != nil && !command.Enabled()) {
		return
	}
	if command.Action != nil {
		command.Action()
		return
	}
	if target := m.systemTarget(command.SystemAction, item); target != 0 {
		target.Send(systemSelector(command.SystemAction), item)
	}
}

// systemSelector enumerates public responder actions accepted by CommandItem.
func systemSelector(name string) objc.SEL {
	var selector string
	switch name {
	case "undo", "redo":
		selector = name
	case "cut", "copy", "paste", "selectAll":
		selector = name + ":"
	case "closeWindow":
		selector = "performClose:"
	case "minimizeWindow":
		selector = "performMiniaturize:"
	case "zoomWindow":
		selector = "performZoom:"
	case "bringAllToFront":
		selector = "arrangeInFront:"
	default:
		return 0
	}
	return objc.RegisterName(selector)
}

func (m *commandMenus) systemTarget(name string, item objc.ID) objc.ID {
	sel := objc.RegisterName
	switch name {
	case "closeWindow", "minimizeWindow", "zoomWindow":
		for _, selector := range []string{"keyWindow", "mainWindow"} {
			window := m.run.app.Send(sel(selector))
			if _, ok := m.run.ids[window]; ok {
				return window
			}
		}
		for _, win := range m.run.windows {
			if objc.Send[bool](win.id, sel("isVisible")) {
				return win.id
			}
		}
		return 0
	case "bringAllToFront":
		return m.run.app
	default:
		action := systemSelector(name)
		if action == 0 {
			return 0
		}
		return m.run.app.Send(sel("targetForAction:to:from:"), action, objc.ID(0), item)
	}
}

func newMenu(title string) objc.ID {
	return objc.ID(objc.GetClass("NSMenu")).Send(objc.RegisterName("alloc")).Send(
		objc.RegisterName("initWithTitle:"), windowString(title),
	)
}

func newMenuItem(title string, action objc.SEL, key string) objc.ID {
	return objc.ID(objc.GetClass("NSMenuItem")).Send(objc.RegisterName("alloc")).Send(
		objc.RegisterName("initWithTitle:action:keyEquivalent:"), windowString(title), action, windowString(key),
	)
}

func addSubmenu(menu, submenu objc.ID, title string) error {
	sel := objc.RegisterName
	item := newMenuItem(title, 0, "")
	if item == 0 {
		return fmt.Errorf("swiftui: create submenu item %q", title)
	}
	defer item.Send(sel("release"))
	item.Send(sel("setSubmenu:"), submenu)
	menu.Send(sel("addItem:"), item)
	return nil
}

func addSeparator(menu objc.ID) {
	sel := objc.RegisterName
	item := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("separatorItem"))
	menu.Send(sel("addItem:"), item)
}

func (m *commandMenus) add(menu objc.ID, items []CommandItem) error {
	for _, item := range items {
		if item.Kind == "separator" || item.Title == "" {
			addSeparator(menu)
			continue
		}
		if err := m.addItem(menu, item); err != nil {
			return err
		}
	}
	return nil
}

func (m *commandMenus) addItem(menu objc.ID, command CommandItem) error {
	sel := objc.RegisterName
	var action objc.SEL
	switch {
	case len(command.Children) != 0:
	case command.Action != nil:
		action = sel("purePerformCommand:")
	case command.Enabled != nil || isWindowAction(command.SystemAction):
		action = sel("purePerformCommand:")
	default:
		action = systemSelector(command.SystemAction)
	}
	item := newMenuItem(command.Title, action, command.ShortcutKey)
	if item == 0 {
		return fmt.Errorf("swiftui: create command item %q", command.Title)
	}
	defer item.Send(sel("release"))

	if len(command.Children) != 0 {
		submenu := newMenu(command.Title)
		if submenu == 0 {
			return fmt.Errorf("swiftui: create command submenu %q", command.Title)
		}
		defer submenu.Send(sel("release"))
		if err := m.add(submenu, command.Children); err != nil {
			return err
		}
		item.Send(sel("setSubmenu:"), submenu)
	} else if action == sel("purePerformCommand:") {
		token, err := newDispatchID()
		if err != nil {
			return err
		}
		m.commands[token] = command
		item.Send(sel("setTag:"), int(token))
		item.Send(sel("setTarget:"), m.target)
	}
	if command.ShortcutKey != "" {
		item.Send(sel("setKeyEquivalentModifierMask:"), command.ShortcutModifiers.appKitMask())
	}
	menu.Send(sel("addItem:"), item)
	return nil
}

func isWindowAction(name string) bool {
	switch name {
	case "closeWindow", "minimizeWindow", "zoomWindow", "bringAllToFront":
		return true
	}
	return false
}

func installCommandMenus(run *appRun, app App) (cleanup func(), err error) {
	class, err := commandTargetClass()
	if err != nil {
		return nil, err
	}
	sel := objc.RegisterName
	target := objc.ID(class).Send(sel("new"))
	if target == 0 {
		return nil, fmt.Errorf("swiftui: create AppKit command target")
	}
	menus := &commandMenus{
		run:      run,
		target:   target,
		priorWin: run.app.Send(sel("windowsMenu")),
		commands: make(map[uintptr]CommandItem),
	}
	menus.priorWin.Send(sel("retain"))
	commandTargets[target] = menus
	defer func() {
		if err != nil {
			menus.close()
		}
	}()

	info := objc.ID(objc.GetClass("NSProcessInfo")).Send(sel("processInfo"))
	name := objc.Send[string](info.Send(sel("processName")), sel("UTF8String"))
	mainMenu, appMenu := newMenu(name), newMenu(name)
	defer mainMenu.Send(sel("release"))
	defer appMenu.Send(sel("release"))
	if mainMenu == 0 || appMenu == 0 {
		return nil, fmt.Errorf("swiftui: create AppKit application menu")
	}
	if err := addSubmenu(mainMenu, appMenu, name); err != nil {
		return nil, err
	}
	hasEdit, hasWindow := false, false
	for _, group := range app.Commands {
		if group.AppMenu {
			if err := menus.add(appMenu, group.Items); err != nil {
				return nil, err
			}
			continue
		}
		hasEdit = hasEdit || strings.EqualFold(group.Title, "Edit")
		hasWindow = hasWindow || strings.EqualFold(group.Title, "Window")
		if err := menus.addTopLevel(mainMenu, group.Title, group.Items, false); err != nil {
			return nil, err
		}
	}
	if app.Settings != nil {
		item := newMenuItem("Settings…", sel("pureOpenSettings:"), ",")
		if item == 0 {
			return nil, fmt.Errorf("swiftui: create AppKit Settings command")
		}
		defer item.Send(sel("release"))
		item.Send(sel("setTarget:"), run.delegate)
		appMenu.Send(sel("addItem:"), item)
		addSeparator(appMenu)
	}
	if err := menus.addItem(appMenu, CommandItem{
		Title: "Quit " + name, ShortcutKey: "q", Action: run.quit,
	}); err != nil {
		return nil, err
	}
	if app.AlternateQuit {
		if err := menus.addItem(appMenu, CommandItem{
			Title: "Quit and Close All Windows", ShortcutKey: "q",
			ShortcutModifiers: ShortcutModifierCommand | ShortcutModifierOption,
			Action:            run.quitAndCloseWindows,
		}); err != nil {
			return nil, err
		}
		count := objc.Send[int](appMenu, sel("numberOfItems"))
		appMenu.Send(sel("itemAtIndex:"), count-1).Send(sel("setAlternate:"), true)
	}
	if !hasEdit {
		if err := menus.addTopLevel(mainMenu, "Edit", []CommandItem{
			{Title: "Undo", SystemAction: "undo", ShortcutKey: "z"},
			{Title: "Redo", SystemAction: "redo", ShortcutKey: "z", ShortcutModifiers: ShortcutModifierCommand | ShortcutModifierShift},
			{Kind: "separator"},
			{Title: "Cut", SystemAction: "cut", ShortcutKey: "x"},
			{Title: "Copy", SystemAction: "copy", ShortcutKey: "c"},
			{Title: "Paste", SystemAction: "paste", ShortcutKey: "v"},
			{Title: "Select All", SystemAction: "selectAll", ShortcutKey: "a"},
		}, false); err != nil {
			return nil, err
		}
	}
	if len(app.Windows) != 0 && !hasWindow {
		if err := menus.addTopLevel(mainMenu, "Window", []CommandItem{
			{Title: "Minimize", SystemAction: "minimizeWindow", ShortcutKey: "m"},
			{Title: "Zoom", SystemAction: "zoomWindow"},
			{Kind: "separator"},
			{Title: "Bring All to Front", SystemAction: "bringAllToFront"},
		}, true); err != nil {
			return nil, err
		}
	}
	run.app.Send(sel("setMainMenu:"), mainMenu)
	return menus.close, nil
}

func (m *commandMenus) addTopLevel(mainMenu objc.ID, title string, items []CommandItem, windows bool) error {
	menu := newMenu(title)
	if menu == 0 {
		return fmt.Errorf("swiftui: create AppKit menu %q", title)
	}
	defer menu.Send(objc.RegisterName("release"))
	if err := m.add(menu, items); err != nil {
		return err
	}
	if err := addSubmenu(mainMenu, menu, title); err != nil {
		return err
	}
	if windows {
		m.run.app.Send(objc.RegisterName("setWindowsMenu:"), menu)
	}
	return nil
}

func (m *commandMenus) close() {
	delete(commandTargets, m.target)
	sel := objc.RegisterName
	m.run.app.Send(sel("setWindowsMenu:"), m.priorWin)
	m.priorWin.Send(sel("release"))
	m.target.Send(sel("release"))
}
