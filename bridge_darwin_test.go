package swiftui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const rootBridgeChild = "SWIFTUI_TEST_ROOT_BRIDGE_CHILD"

func TestRootBridgeInitialization(t *testing.T) {
	mode := "eager"
	if stockOnlyBridge {
		mode = "failure"
	} else if lazyBridge {
		mode = "lazy"
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Env = append(os.Environ(), rootBridgeChild+"="+mode)
	output, err := cmd.CombinedOutput()
	t.Logf("%s", output)
	if err != nil {
		t.Fatalf("%s: %v", mode, err)
	}
}

func rootBridgeImages() []string {
	var count func() uint32
	var name func(uint32) string
	purego.RegisterLibFunc(&count, purego.RTLD_DEFAULT, "_dyld_image_count")
	purego.RegisterLibFunc(&name, purego.RTLD_DEFAULT, "_dyld_get_image_name")
	var images []string
	for i, n := uint32(0), count(); i < n; i++ {
		path := name(i)
		base := filepath.Base(path)
		if base == "libSwiftUIBridge.dylib" || strings.HasSuffix(base, "-libSwiftUIBridge.dylib") {
			images = append(images, path)
		}
	}
	return images
}

func checkBridgeDeferred() error {
	if images := rootBridgeImages(); len(images) != 0 || libHandle != 0 || loadErr != nil {
		return fmt.Errorf("root bridge loaded or attempted during native-only work: handle=%#x err=%v images=%v", libHandle, loadErr, images)
	}
	return nil
}

func checkRootBridge(mode string) error {
	if mode == "failure" {
		return checkBridgeFailure()
	}
	if mode == "eager" {
		if libHandle == 0 || len(rootBridgeImages()) != 1 || FontBody.ptr == 0 || FontBody == (Font{}) {
			return fmt.Errorf("untagged compatibility root and fonts were not loaded at import")
		}
		fmt.Println("eager root: bridge and preset font available immediately")
		fmt.Printf("retained ABI diagnostics: %v\n", MissingSymbols())
		return nil
	}
	if err := checkBridgeDeferred(); err != nil {
		return err
	}
	if FontBody == (Font{}) || FontBody.ptr != 0 {
		return fmt.Errorf("lazy root: preset descriptor not deferred")
	}
	fmt.Println("lazy root: no project image at import")
	if err := checkBridgeSound(); err != nil {
		return err
	}
	if err := checkBridgeDeferred(); err != nil {
		return err
	}
	fmt.Println("lazy root: no project image after native sound")

	var start sync.WaitGroup
	start.Add(1)
	var done sync.WaitGroup
	errs := make(chan error, 12)
	diagnostics := make(chan string, 12)
	for i := range 12 {
		done.Add(1)
		go func() {
			defer done.Done()
			start.Wait()
			if i%3 == 0 {
				if err := Err(); err != nil || !Available() {
					errs <- fmt.Errorf("legacy diagnostics not ready: %v", err)
				}
				diagnostics <- fmt.Sprint(MissingSymbols())
				return
			}
			if i%3 == 1 {
				if f := FontBody.materialize(); f.ptr == 0 || f.retained == nil {
					errs <- fmt.Errorf("preset has no native font")
				}
				return
			}
			s := NewIntState(i)
			defer s.Release()
			if s.Get() != i {
				errs <- fmt.Errorf("legacy state %d has value %d", i, s.Get())
			}
		}()
	}
	start.Done()
	done.Wait()
	close(errs)
	close(diagnostics)
	for err := range errs {
		return err
	}
	names := fmt.Sprint(MissingSymbols())
	for result := range diagnostics {
		if result != names {
			return fmt.Errorf("legacy diagnostics differed across first uses: %s versus %s", result, names)
		}
	}
	fmt.Printf("retained ABI diagnostics: %s\n", names)

	if images := rootBridgeImages(); len(images) != 1 {
		return fmt.Errorf("concurrent first use loaded %d project images: %v", len(images), images)
	}
	font := FontBody.materialize()
	if again := FontBody.materialize(); font != again {
		return fmt.Errorf("preset font did not preserve native identity")
	}
	text := Text("lazy root")
	defer text.Release()
	shape := Circle()
	defer shape.Release()
	for _, view := range []View{text.Font(FontBody).View, text.View.Font(FontBody), shape.Font(FontBody).View} {
		defer view.Release()
		if view.Pointer() == 0 {
			return fmt.Errorf("real legacy font modifier returned no view")
		}
	}
	caption := FontCaption2
	caption.Release()
	if caption != (Font{}) || FontCaption2 == (Font{}) {
		return fmt.Errorf("releasing a local preset copy changed its public value semantics")
	}
	fmt.Println("lazy root: concurrent diagnostics, state and preset use published one native bridge")
	return checkBridgeCallback()
}

func checkBridgeCallback() error {
	state := NewIntState(31)
	defer state.Release()
	var seen atomic.Int64
	view := DynamicView(state, func(value int) View {
		seen.Store(int64(value))
		return Text("native callback").View
	})
	defer view.Release()
	file, err := os.CreateTemp("", "swiftui-lazy-*.png")
	if err != nil {
		return err
	}
	file.Close()
	defer os.Remove(file.Name())
	if err := RenderPNG(file.Name(), view, 140, 32, 1); err != nil {
		return err
	}
	if got := seen.Load(); got != 31 {
		return fmt.Errorf("registered Go dynamic callback received %d, want 31", got)
	}
	fmt.Println("lazy root: SwiftUI image rendering invoked the registered Go state builder")
	return nil
}

func checkBridgeSound() error {
	if err := loadAppKit(); err != nil {
		return err
	}
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	PlaySystemSound("swiftui-test-nonexistent-system-sound")
	done := false
	enqueueSystemSound(func() { done = true })
	loop := objc.ID(objc.GetClass("NSRunLoop")).Send(sel("currentRunLoop"))
	for deadline := time.Now().Add(2 * time.Second); !done && time.Now().Before(deadline); {
		date := objc.ID(objc.GetClass("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), float64(0.01))
		loop.Send(sel("runUntilDate:"), date)
	}
	if !done {
		return fmt.Errorf("native sound queue did not drain")
	}
	return nil
}

// Used by the no-payload worktree fixture with no Swift toolchain on PATH.
func checkBridgeFailure() error {
	if lazyBridge {
		if err := checkBridgeDeferred(); err != nil {
			return err
		}
	} else if FontBody != (Font{}) {
		return fmt.Errorf("default unavailable preset did not remain exactly zero")
	}
	err := Err()
	if err == nil || Available() || len(MissingSymbols()) != 0 {
		return fmt.Errorf("unexpected unavailable diagnostics: %v", err)
	}
	if font := FontBody.materialize(); font != (Font{}) {
		return fmt.Errorf("unavailable preset materialized a native object")
	}
	font := FontBody
	font.Release()
	var message any
	func() {
		defer func() { message = recover() }()
		_ = Text("unavailable")
	}()
	if message == nil || !strings.Contains(fmt.Sprint(message), err.Error()+" (symbol SUIText)") {
		return fmt.Errorf("unexpected missing bridge panic: %v", message)
	}
	fmt.Printf("failure (lazy=%t): %v\n", lazyBridge, err)
	return nil
}
