package swiftui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const bareStatusChild = "SWIFTUI_TEST_BARE_STATUS_CHILD"

func TestBareStatusLifecycle(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var receipts [2]string
	for i, mode := range []string{"legacy", "native"} {
		if stockOnlyBridge && mode == "legacy" {
			continue
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		cmd := exec.CommandContext(ctx, bin)
		cmd.Env = append(os.Environ(), bareStatusChild+"="+mode)
		output, err := cmd.CombinedOutput()
		cancel()
		t.Logf("%s: %s", mode, output)
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		for _, line := range strings.Split(string(output), "\n") {
			if strings.HasPrefix(line, "status:") {
				receipts[i] = line
			}
		}
	}
	if receipts[1] == "" || (!stockOnlyBridge && receipts[0] != receipts[1]) {
		t.Fatalf("legacy/native receipts differ: %q", receipts)
	}
}

func checkBareStatus(mode string) error {
	if err := loadAppKit(); err != nil {
		return err
	}
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))

	// Observe the same real AppKit status item in both runtimes. The hook is
	// restored before this private fixture process exits.
	var getMethod func(objc.Class, objc.SEL) uintptr
	var getImpl func(uintptr) objc.IMP
	var setImpl func(uintptr, objc.IMP) objc.IMP
	purego.RegisterLibFunc(&getMethod, purego.RTLD_DEFAULT, "class_getInstanceMethod")
	purego.RegisterLibFunc(&getImpl, purego.RTLD_DEFAULT, "method_getImplementation")
	purego.RegisterLibFunc(&setImpl, purego.RTLD_DEFAULT, "method_setImplementation")
	method := getMethod(objc.GetClass("NSStatusItem"), sel("button"))
	if method == 0 {
		return fmt.Errorf("no NSStatusItem.button method")
	}
	old := getImpl(method)
	var getButton func(objc.ID, objc.SEL) objc.ID
	purego.RegisterFunc(&getButton, uintptr(old))
	var button objc.ID
	hook := objc.NewIMP(func(item objc.ID, cmd objc.SEL) objc.ID {
		b := getButton(item, cmd)
		if button == 0 && b != 0 {
			button = b.Send(sel("retain"))
		}
		return b
	})
	setImpl(method, hook)
	defer setImpl(method, old)
	defer func() { button.Send(sel("release")) }()

	if (!lazyBridge || mode == "legacy") && !errors.Is(OpenWindow("unknown"), ErrAppNotRunning) {
		return fmt.Errorf("OpenWindow before Run did not report ErrAppNotRunning")
	}
	if mode == "native" {
		if lazyBridge {
			if err := checkBridgeDeferred(); err != nil {
				return err
			}
		}
		_SUIRunApp = func(int32, uintptr, *byte, float64, float64, int32, *byte, *byte, uintptr, float64, float64, int32) {
			panic("native runner entered SUIRunApp")
		}
		_SUIOpenSceneWindow = func(*byte) int32 { panic("native runner entered SUIOpenSceneWindow") }
		_SUIUpdateMenuBarLabel = func(*byte) { panic("native runner entered SUIUpdateMenuBarLabel") }
		_SUIUpdateMenuBarLabelStyled = func(*byte, int32, int32) { panic("native runner entered SUIUpdateMenuBarLabelStyled") }
		_SUIUpdateMenuBarStatus = func(*byte, *byte, int32, int32) { panic("native runner entered SUIUpdateMenuBarStatus") }
	}

	type readback struct {
		Label, Symbol  string
		Template, Font bool
	}
	read := func() readback {
		text := func(id objc.ID) string { return objc.Send[string](id, sel("UTF8String")) }
		title := button.Send(sel("attributedTitle"))
		image := button.Send(sel("image"))
		return readback{
			Label:    text(button.Send(sel("title"))),
			Symbol:   text(image.Send(sel("accessibilityDescription"))),
			Template: objc.Send[bool](image, sel("isTemplate")),
			Font:     text(title.Send(sel("string"))) == " 12:34" && title.Send(sel("attribute:atIndex:effectiveRange:"), bareStatusFontAttribute(), uint(0), uintptr(0)) != 0,
		}
	}
	var result error
	var states []readback
	done := make(chan struct{})
	startWorker := make(chan struct{})
	update := func() error {
		if !errors.Is(OpenWindow("unknown"), ErrNoWindow) {
			return fmt.Errorf("OpenWindow while running did not report ErrNoWindow")
		}
		if button == 0 {
			return fmt.Errorf("fixture did not see an NSStatusBarButton")
		}
		app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
		menu := app.Send(sel("mainMenu"))
		if objc.Send[int](app, sel("activationPolicy")) != 1 ||
			objc.Send[int](menu, sel("numberOfItems")) != 2 ||
			objc.Send[bool](app.Send(sel("delegate")), sel("applicationShouldTerminateAfterLastWindowClosed:"), app) {
			return fmt.Errorf("unexpected status application policy, menus or delegate")
		}
		states = append(states, read())
		close(startWorker)
		return nil
	}
	stop := func(err error) {
		result = errors.Join(result, err)
		app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
		app.Send(sel("stop:"), objc.ID(0))
		// AppKit notices stop only after handling an NSEvent.
		type point struct{ X, Y float64 }
		event := objc.ID(objc.GetClass("NSEvent")).Send(sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
			uint(15), point{}, uint(0), float64(0), int(0), objc.ID(0), int16(0), int(0), int(0))
		app.Send(sel("postEvent:atStart:"), event, true)
		close(done)
	}

	if _, err := postAppKitMain(func() {
		if err := update(); err != nil {
			stop(err)
		}
	}); err != nil {
		return err
	}
	go func() {
		select {
		case <-done:
			return
		case <-startWorker:
		}
		UpdateMenuBarLabel("plain\x00ignored")
		_, _ = postAppKitMain(func() {
			states = append(states, read())
			UpdateMenuBarLabelStyled("12:34", MenuBarLabelStyle{MonospacedDigits: true, Animate: true})
			_, _ = postAppKitMain(func() {
				states = append(states, read())
				UpdateMenuBarStatus("clear", "", MenuBarLabelStyle{})
				_, _ = postAppKitMain(func() {
					states = append(states, read())
					stop(nil)
				})
			})
		})
	}()

	config := MenuBarConfig{Label: "日本語", SystemImage: "star"}
	if mode == "native" {
		if err := RunMenuBar(config, View{}); err != nil {
			return err
		}
		if lazyBridge {
			if err := checkBridgeDeferred(); err != nil {
				return err
			}
			fmt.Println("lazy root: no project image after bare status app")
		}

		if stockOnlyBridge {
			if activeBareStatus.Load() != nil || OpenWindow("unknown") != Err() {
				return fmt.Errorf("stock-only application retained status route after stop")
			}
			if err := RunMenuBar(config, View{ptr: 1}); err != Err() {
				return fmt.Errorf("stock-only application accepted a raw popover: %v", err)
			}
		} else {
			if activeBareStatus.Load() != nil || !errors.Is(OpenWindow("unknown"), ErrAppNotRunning) {
				return fmt.Errorf("native application retained status route after stop")
			}
			legacyCalled := false
			_SUIRunApp = func(_ int32, _ uintptr, _ *byte, _, _ float64, _ int32, _, _ *byte, content uintptr, _, _ float64, _ int32) {
				legacyCalled = content == 1
			}
			if err := RunMenuBar(config, View{ptr: 1}); err != nil || !legacyCalled {
				return fmt.Errorf("nonempty popover did not retain raw bridge routing: %v", err)
			}
		}
	} else {
		appState.mu.Lock()
		appState.running = true
		appState.mu.Unlock()
		if err := runAppSimple(App{MenuBar: &config}); err != nil {
			return err
		}
	}
	if result != nil {
		return result
	}
	want := []readback{
		{" 日本語", "日本語", true, false},
		{" plain", "日本語", true, false},
		{" 12:34", "日本語", true, true},
		{" clear", "", false, false},
	}
	if !reflect.DeepEqual(states, want) {
		return fmt.Errorf("status readback = %+v, want %+v", states, want)
	}
	fmt.Printf("status: %+v\n", states)
	return nil
}
