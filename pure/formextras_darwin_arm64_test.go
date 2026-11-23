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

func TestAccessibilityModifiersNative(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		if app == 0 {
			return fmt.Errorf("AppKit did not initialize NSApplication")
		}
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		form := ui.VStack(
			ui.Button("Play", func() {}).
				AccessibilityIdentifier("test.play").
				AccessibilityLabel("Play Recording").
				AccessibilityHint("Starts playback").
				AccessibilityValue("Paused"),
			ui.Button("Hidden", func() {}).
				AccessibilityIdentifier("test.hidden").
				AccessibilityHidden(true),
		).FrameSize(320, 100)
		host, err := ui.NewHost(lib, func() ui.Viewable { return form })
		if err != nil {
			return err
		}
		defer host.Close()
		root, err := hostingView(host)
		if err != nil {
			return err
		}
		win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
			nsRect{0, 0, 320, 100}, uint(1), uint(2), false)
		send(win, "setReleasedWhenClosed:", false)
		defer send(win, "release")
		defer send(win, "close")
		send(win, "setContentView:", root)
		defer send(win, "setContentView:", objc.ID(0))
		send(win, "makeKeyAndOrderFront:", objc.ID(0))
		pumpAppKit()
		// The public AX client requests data from AppKit's main event loop.
		// It needs a worker even when the destination is this same process.
		results := make(chan error, 1)
		go func() { results <- checkFormAccessibility() }()
		deadline := time.After(4 * time.Second)
		for {
			select {
			case err := <-results:
				return err
			case <-deadline:
				return fmt.Errorf("self accessibility query did not finish")
			default:
				pumpAppKit()
			}
		}
	})
}

func checkFormAccessibility() error {
	handle, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(handle)
	var createApplication func(int32) objc.ID
	var isTrusted func() bool
	var trace []string
	var copyAttribute func(objc.ID, objc.ID, *objc.ID) int32
	var createString func(objc.ID, string, uint32) objc.ID
	var release func(objc.ID)
	purego.RegisterLibFunc(&isTrusted, handle, "AXIsProcessTrusted")
	purego.RegisterLibFunc(&createApplication, handle, "AXUIElementCreateApplication")
	purego.RegisterLibFunc(&copyAttribute, handle, "AXUIElementCopyAttributeValue")
	purego.RegisterLibFunc(&createString, purego.RTLD_DEFAULT, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&release, purego.RTLD_DEFAULT, "CFRelease")

	names := make(map[string]objc.ID)
	wantNames := []string{"AXChildren", "AXIdentifier", "AXDescription", "AXHelp", "AXValue", "AXRole", "AXTitle"}
	for _, name := range wantNames {
		const utf8 = 0x08000100
		names[name] = createString(0, name, utf8)
		defer release(names[name])
	}
	copyValue := func(node objc.ID, name string) objc.ID {
		var value objc.ID
		if code := copyAttribute(node, names[name], &value); code != 0 {
			if name == "AXChildren" || name == "AXRole" {
				trace = append(trace, fmt.Sprintf("%s:%d", name, code))
			}
			return 0
		}
		return value
	}
	text := func(node objc.ID, name string) string {
		value := copyValue(node, name)
		if value == 0 {
			return ""
		}
		defer release(value)
		if !objc.Send[bool](value, objc.RegisterName("isKindOfClass:"), class("NSString")) {
			return ""
		}
		return objc.Send[string](value, objc.RegisterName("UTF8String"))
	}
	var found bool
	var visit func(objc.ID, int) error
	visit = func(node objc.ID, depth int) error {
		id := text(node, "AXIdentifier")
		trace = append(trace, fmt.Sprintf("%d:%s id=%q description=%q title=%q", depth, text(node, "AXRole"), id, text(node, "AXDescription"), text(node, "AXTitle")))
		switch id {
		case "test.hidden":
			return fmt.Errorf("hidden button remains accessible")
		case "test.play":
			found = true
			for name, want := range map[string]string{
				"AXDescription": "Play Recording",
				"AXHelp":        "Starts playback",
				"AXValue":       "Paused",
			} {
				if got := text(node, name); got != want {
					return fmt.Errorf("%s = %q, want %q", name, got, want)
				}
			}
		}
		if depth == 8 {
			return nil
		}
		children := copyValue(node, "AXChildren")
		if children != 0 {
			defer release(children)
			for i, n := uint(0), objc.Send[uint](children, objc.RegisterName("count")); i < n; i++ {
				if err := visit(send(children, "objectAtIndex:", i), depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	app := createApplication(int32(os.Getpid()))
	defer release(app)
	// A fresh process may be visible before AppKit registers its AX server.
	ready := time.Now().Add(time.Second)
	for text(app, "AXRole") == "" && time.Now().Before(ready) {
		time.Sleep(25 * time.Millisecond)
	}
	if err := visit(app, 0); err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("self accessibility tree has no test.play button (trusted=%t): %s", isTrusted(), strings.Join(trace, ", "))
	}
	return nil
}
