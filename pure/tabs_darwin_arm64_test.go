//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestTabViewNativeSelection(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		version := ui.NewState(0)
		host, err := ui.NewHost(lib, func() ui.Viewable {
			return ui.TabView(
				ui.Text("First page").TabItem("First", "1.circle"),
				ui.Textf("Second page %d", version.Get()).TabItem("Second", "2.circle"),
			).FrameSize(320, 150)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 320, 150}, uint(1), uint(2), false)
		send(win, "setTitle:", send(class("NSString"), "stringWithUTF8String:", "Pure Tabs Test"))
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentView:", view)
		defer send(win, "setContentView:", objc.ID(0))
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		pumpAppKit()
		if err := checkNativeTab("First page", ""); err != nil {
			return err
		}
		if err := checkNativeTab("", "Second"); err != nil {
			return err
		}
		if err := checkNativeTab("Second page 0", ""); err != nil {
			return err
		}
		version.Set(1)
		if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
			return fmt.Errorf("tab rerender = (%v, %v)", rendered, err)
		}
		return checkNativeTab("Second page 1", "")
	})
}

func checkNativeTab(want, press string) error {
	done := make(chan error, 1)
	go func() { done <- nativeTabTree(want, press) }()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case err := <-done:
			return err
		case <-deadline:
			return fmt.Errorf("self accessibility query did not complete")
		default:
			pumpAppKit()
		}
	}
}

func nativeTabTree(want, press string) error {
	system, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(system)
	var newApp func(int32) objc.ID
	var attr func(objc.ID, objc.ID, *objc.ID) int32
	var action func(objc.ID, objc.ID) int32
	var stringRef func(objc.ID, string, uint32) objc.ID
	var release func(objc.ID)
	purego.RegisterLibFunc(&newApp, system, "AXUIElementCreateApplication")
	purego.RegisterLibFunc(&attr, system, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&action, system, "AXUIElementPerformAction")
	purego.RegisterLibFunc(&stringRef, purego.RTLD_DEFAULT, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CFRelease")
	keys := make(map[string]objc.ID)
	for _, name := range []string{"AXChildren", "AXRole", "AXTitle", "AXValue", "AXDescription", "AXPress"} {
		const utf8 = 0x08000100
		keys[name] = stringRef(0, name, utf8)
		defer release(keys[name])
	}
	get := func(element objc.ID, key string) objc.ID {
		var out objc.ID
		if attr(element, keys[key], &out) != 0 {
			return 0
		}
		return out
	}
	text := func(element objc.ID, key string) string {
		value := get(element, key)
		if value == 0 {
			return ""
		}
		defer release(value)
		if !objc.Send[bool](value, objc.RegisterName("isKindOfClass:"), class("NSString")) {
			return ""
		}
		return objc.Send[string](value, objc.RegisterName("UTF8String"))
	}

	var rows []string
	sawPage := want == ""
	var pressed bool
	var visit func(objc.ID, int)
	visit = func(element objc.ID, depth int) {
		row := []string{text(element, "AXTitle"), text(element, "AXDescription"), text(element, "AXValue")}
		role := text(element, "AXRole")
		rows = append(rows, role+" "+strings.Join(row, "/"))
		for _, value := range row {
			if value == want {
				sawPage = true
			}
			if !pressed && press != "" && value == press {
				pressed = action(element, keys["AXPress"]) == 0
			}
		}
		if depth == 12 {
			return
		}
		children := get(element, "AXChildren")
		if children == 0 {
			return
		}
		defer release(children)
		for i, n := uint(0), objc.Send[uint](children, objc.RegisterName("count")); i < n; i++ {
			visit(send(children, "objectAtIndex:", i), depth+1)
		}
	}
	app := newApp(int32(os.Getpid()))
	defer release(app)
	visit(app, 0)
	if !sawPage || press != "" && !pressed {
		return fmt.Errorf("tab tree found %q=%t and pressed %q=%t: %v", want, sawPage, press, pressed, rows)
	}
	return nil
}
