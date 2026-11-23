//go:build !hellopure

package main

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
)

func installHelloMenus(app, window objc.ID) error {
	sel := objc.RegisterName
	nsString := func(s string) objc.ID {
		return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
	}
	process := objc.ID(objc.GetClass("NSProcessInfo")).Send(sel("processInfo"))
	name := objc.Send[string](process.Send(sel("processName")), sel("UTF8String"))
	newMenu := func(title string) objc.ID {
		return objc.ID(objc.GetClass("NSMenu")).Send(sel("alloc")).Send(sel("initWithTitle:"), nsString(title))
	}
	menu := newMenu(name)
	if menu == 0 {
		return fmt.Errorf("create AppKit menu")
	}
	defer menu.Send(sel("release"))

	const shiftModifier = 1 << 17
	const optionModifier = 1 << 19
	const commandModifier = 1 << 20
	type command struct {
		title, action, key string
		extras             uint
		target             objc.ID
		alternate          bool
	}
	groups := []struct {
		title string
		items []command
	}{
		{name, []command{
			{title: "Quit " + name, action: "performClose:", key: "q", target: window},
			{title: "Quit and Close All Windows", action: "performClose:", key: "q", extras: optionModifier, target: window, alternate: true},
		}},
		{"Edit", []command{
			{title: "Undo", action: "undo:", key: "z"},
			{title: "Redo", action: "redo:", key: "z", extras: shiftModifier},
			{},
			{title: "Cut", action: "cut:", key: "x"},
			{title: "Copy", action: "copy:", key: "c"},
			{title: "Paste", action: "paste:", key: "v"},
			{title: "Select All", action: "selectAll:", key: "a"},
		}},
		{"Window", []command{
			{title: "Minimize", action: "performMiniaturize:", key: "m"},
			{title: "Zoom", action: "performZoom:"},
			{},
			{title: "Bring All to Front", action: "arrangeInFront:"},
		}},
	}
	var windows objc.ID
	for _, group := range groups {
		submenu := newMenu(group.title)
		holder := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("new"))
		defer submenu.Send(sel("release"))
		defer holder.Send(sel("release"))
		if submenu == 0 || holder == 0 {
			return fmt.Errorf("create AppKit submenu %q", group.title)
		}
		holder.Send(sel("setSubmenu:"), submenu)
		for _, c := range group.items {
			if c.title == "" {
				separator := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("separatorItem"))
				submenu.Send(sel("addItem:"), separator)
				continue
			}
			item := objc.ID(objc.GetClass("NSMenuItem")).Send(sel("alloc")).Send(sel("initWithTitle:action:keyEquivalent:"), nsString(c.title), sel(c.action), nsString(c.key))
			if item == 0 {
				return fmt.Errorf("create AppKit menu item %q", c.title)
			}
			defer item.Send(sel("release"))
			item.Send(sel("setTarget:"), c.target)
			item.Send(sel("setKeyEquivalentModifierMask:"), uint(commandModifier)|c.extras)
			if c.alternate {
				item.Send(sel("setAlternate:"), true)
			}
			submenu.Send(sel("addItem:"), item)
		}
		menu.Send(sel("addItem:"), holder)
		if group.title == "Window" {
			windows = submenu
		}
	}
	app.Send(sel("setWindowsMenu:"), windows)
	app.Send(sel("setMainMenu:"), menu)
	return nil
}
