package swiftui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

const filePanelChild = "SWIFTUI_TEST_ROOT_FILE_PANEL_CHILD"

func TestMain(m *testing.M) {
	if mode := os.Getenv(rootBridgeChild); mode != "" {
		runtime.LockOSThread()
		if err := checkRootBridge(mode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if mode := os.Getenv(bareStatusChild); mode != "" {
		runtime.LockOSThread()
		if err := checkBareStatus(mode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if dir := os.Getenv(filePanelChild); dir != "" {
		runtime.LockOSThread()
		if err := checkRootPanelFixture(dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func checkRootPanelFixture(dir string) error {
	if lazyBridge {
		if err := checkBridgeDeferred(); err != nil {
			return err
		}
	}
	if err := checkNativeFilePanels(dir); err != nil {
		return err
	}
	if lazyBridge {
		if err := checkBridgeDeferred(); err != nil {
			return err
		}
		fmt.Println("lazy root: no project image before or after file panels")
	}
	return nil
}

func TestNativeFilePanels(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Env = append(os.Environ(), filePanelChild+"="+t.TempDir())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native file panels: %v\n%s", err, output)
	} else {
		t.Logf("%s", output)
	}
}

func TestPanelStringInput(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"文字\x00ignored", "文字"},
		{"\xff\xff", "\uFFFD\uFFFD"},
		{"\xe1\x80x", "\uFFFDx"},
		{"\xe1\x80", "\uFFFD"},
		{"\xe0\x80", "\uFFFD\uFFFD"},
	} {
		if got := appKitCString(tc.input); got != tc.want {
			t.Errorf("appKitCString(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func checkNativeFilePanels(dir string) error {
	sel := objc.RegisterName
	want := []string{filepath.Join(dir, "first\nline.txt"), filepath.Join(dir, "雨☂.txt")}
	for _, path := range want {
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			return err
		}
	}
	var paths []string
	err := runFilePanel(func() error {
		app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
		const accessory = 1
		if objc.Send[int](app, sel("activationPolicy")) != accessory &&
			!objc.Send[bool](app, sel("setActivationPolicy:"), accessory) {
			return fmt.Errorf("set AppKit panel fixture accessory policy")
		}
		app.Send(sel("finishLaunching"))
		if err := checkPanelDefaults(dir); err != nil {
			return err
		}
		for _, panel := range []objc.ID{newOpenPanel(OpenPanelOptions{Directory: dir}), newSavePanel(SavePanelOptions{Directory: dir, Name: "unsaved.txt"})} {
			if err := cancelNativeFilePanel(panel); err != nil {
				return err
			}
		}
		urls := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
		for _, path := range want {
			url := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), appKitString(path))
			urls.Send(sel("addObject:"), url)
		}
		paths = panelPaths(urls)
		return nil
	})
	if err != nil {
		return err
	}
	runtime.GC()
	if !slices.Equal(paths, want) {
		return fmt.Errorf("decoded paths after pool drain = %q, want %q", paths, want)
	}
	fmt.Printf("main thread: real open/save cancelled before NSApp.run, URL paths copied %q\n", paths)
	if err := checkPanelWorker(); err != nil {
		return err
	}
	fmt.Println("worker: dispatched one native modal to main, cancelled and returned")
	return nil
}

func checkPanelDefaults(dir string) error {
	sel := objc.RegisterName
	get := func(obj objc.ID, getter string) string {
		return objc.Send[string](obj.Send(sel(getter)), sel("UTF8String"))
	}
	open := newOpenPanel(OpenPanelOptions{})
	save := newSavePanel(SavePanelOptions{})
	openTitle, saveName := get(open, "title"), get(save, "nameFieldStringValue")
	custom := newOpenPanel(OpenPanelOptions{
		Title: "Choose\x00ignored", Message: "Select files", Prompt: "Select", Directory: dir,
		AllowsMultiple: true, CanChooseDirectories: true,
	})
	if get(custom, "title") != "Choose" || get(custom, "message") != "Select files" || get(custom, "prompt") != "Select" ||
		!objc.Send[bool](custom, sel("allowsMultipleSelection")) ||
		objc.Send[bool](custom, sel("canChooseFiles")) || !objc.Send[bool](custom, sel("canChooseDirectories")) {
		return fmt.Errorf("native open panel did not apply options")
	}
	info, err := os.Stat(panelURLPath(custom.Send(sel("directoryURL"))))
	if err != nil {
		return err
	}
	want, err := os.Stat(dir)
	if err != nil || !os.SameFile(info, want) {
		return fmt.Errorf("native open panel directory did not address fixture directory: %v", err)
	}
	customSave := newSavePanel(SavePanelOptions{Name: "changed.txt"})
	if got := get(customSave, "nameFieldStringValue"); got != "changed.txt" {
		return fmt.Errorf("native save panel name = %q", got)
	}
	open, save = newOpenPanel(OpenPanelOptions{}), newSavePanel(SavePanelOptions{})
	if get(open, "title") != openTitle || get(save, "nameFieldStringValue") != saveName ||
		objc.Send[bool](open, sel("allowsMultipleSelection")) ||
		!objc.Send[bool](open, sel("canChooseFiles")) || objc.Send[bool](open, sel("canChooseDirectories")) {
		return fmt.Errorf("open/save defaults changed after configured panel")
	}
	return nil
}

func cancelNativeFilePanel(panel objc.ID) error {
	sel := objc.RegisterName
	mode := objc.ID(objc.GetClass("NSArray")).Send(sel("arrayWithObject:"), appKitString("NSModalPanelRunLoopMode"))
	panel.Send(sel("performSelector:withObject:afterDelay:inModes:"),
		sel("cancel:"), objc.ID(0), 0.4, mode)
	defer objc.ID(objc.GetClass("NSObject")).Send(sel("cancelPreviousPerformRequestsWithTarget:"), panel)
	ok, err := panelAccepted(panel)
	if ok || err != nil {
		return fmt.Errorf("file panel cancellation returned approved=%t: %v", ok, err)
	}
	return nil
}

func checkPanelWorker() error {
	fromWorker := errors.New("worker panel completed on main")
	done := make(chan error, 1)
	go func() {
		done <- runFilePanel(func() error {
			onMain, err := appKitMainThread()
			if err != nil || onMain() == 0 {
				return fmt.Errorf("worker panel did not reach main: %v", err)
			}
			if err := cancelNativeFilePanel(newOpenPanel(OpenPanelOptions{})); err != nil {
				return err
			}
			return fromWorker
		})
	}()
	sel := objc.RegisterName
	loop := objc.ID(objc.GetClass("NSRunLoop")).Send(sel("currentRunLoop"))
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			pending := false
			appKitTasks.Range(func(_, _ any) bool {
				pending = true
				return false
			})
			if !errors.Is(err, fromWorker) || pending {
				return fmt.Errorf("worker modal completion = %v, pending route = %t", err, pending)
			}
			return nil
		default:
			until := objc.ID(objc.GetClass("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.025)
			loop.Send(sel("runUntilDate:"), until)
		}
	}
	return fmt.Errorf("worker panel did not return through main queue")
}
