//go:build darwin && arm64

package scenekit_test

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/scenekit"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func send(id objc.ID, sel string, args ...any) objc.ID {
	return objc.Send[objc.ID](id, objc.RegisterName(sel), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func findViews(root objc.ID, name string) []objc.ID {
	var out []objc.ID
	if objc.Send[bool](root, objc.RegisterName("isKindOfClass:"), class(name)) {
		out = append(out, root)
	}
	subs := send(root, "subviews")
	n := objc.Send[uint](subs, objc.RegisterName("count"))
	for i := range n {
		out = append(out, findViews(send(subs, "objectAtIndex:", i), name)...)
	}
	return out
}

var trackedSceneDeallocs atomic.Int32
var trackedSceneClass = sync.OnceValues(func() (objc.Class, error) {
	base := objc.GetClass("SCNScene")
	if base == 0 {
		return 0, fmt.Errorf("SceneKit did not load SCNScene")
	}
	return objc.RegisterClass("TMCPureTrackedScene", base, nil, nil, []objc.MethodDef{{
		Cmd: objc.RegisterName("dealloc"),
		Fn: func(obj objc.ID, cmd objc.SEL) {
			trackedSceneDeallocs.Add(1)
			obj.SendSuper(cmd)
		},
	}})
})

func TestSwiftUISceneViewOptionsAndOwnership(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		_, err = purego.Dlopen("/System/Library/Frameworks/SceneKit.framework/SceneKit", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return err
		}
		send(class("NSApplication"), "sharedApplication")
		if v, err := scenekit.NewView(0); v != nil || err == nil {
			return fmt.Errorf("nil SceneKit scene accepted: %v, %v", v, err)
		}
		for _, options := range []scenekit.SceneViewOption{0, 31} {
			if err := checkSceneView(options); err != nil {
				return fmt.Errorf("SceneView options %d: %w", options, err)
			}
		}
		return nil
	})
}

func checkSceneView(options scenekit.SceneViewOption) error {
	sceneClass, err := trackedSceneClass()
	if err != nil {
		return err
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer func() {
		if pool != 0 {
			send(pool, "drain")
		}
	}()
	before := trackedSceneDeallocs.Load()
	scene := send(objc.ID(sceneClass), "new")
	if scene == 0 {
		return fmt.Errorf("could not create tracked SCNScene")
	}
	var v *scenekit.SceneView
	if options == 0 {
		v, err = scenekit.NewView(scene)
	} else {
		v, err = scenekit.NewViewWithOptions(scene, options)
	}
	send(scene, "release")
	if err != nil {
		return err
	}
	defer v.Close()

	show := true
	host, err := swiftui.NewHost(func() swiftui.Viewable {
		if show {
			return swiftui.VStack(swiftui.Text("SceneKit"), v.View())
		}
		return swiftui.Text("Unmounted")
	})
	if err != nil {
		return err
	}
	defer host.Close()
	root, err := host.NSView()
	if err != nil {
		return err
	}
	views := findViews(root, "SCNView")
	if len(views) != 1 {
		return fmt.Errorf("found %d SCNViews, want one", len(views))
	}
	native := views[0]
	if got := send(native, "scene"); got != scene {
		return fmt.Errorf("native scene = %x, want %x", got, scene)
	}
	for _, prop := range []string{"allowsCameraControl", "rendersContinuously", "autoenablesDefaultLighting", "isJitteringEnabled", "isTemporalAntialiasingEnabled"} {
		if got := objc.Send[bool](native, objc.RegisterName(prop)); got != (options != 0) {
			return fmt.Errorf("%s = %v, options = %d", prop, got, options)
		}
	}
	if got := objc.Send[int](native, objc.RegisterName("preferredFramesPerSecond")); got != 60 {
		return fmt.Errorf("preferredFramesPerSecond = %d, want 60", got)
	}
	if got := objc.Send[int](native, objc.RegisterName("antialiasingMode")); got != 2 {
		return fmt.Errorf("antialiasingMode = %d, want multisampling4X (2)", got)
	}
	if err := host.Render(); err != nil {
		return err
	}
	if !slices.Contains(findViews(root, "SCNView"), native) || send(native, "scene") != scene {
		return fmt.Errorf("SwiftUI render changed native scene identity")
	}
	if err := v.Close(); err != nil {
		return err
	}
	if got := send(native, "scene"); got != scene {
		return fmt.Errorf("closing the Go owner prematurely released the hosted scene")
	}
	show = false
	if err := host.Render(); err != nil {
		return err
	}
	if err := host.Close(); err != nil {
		return err
	}
	send(pool, "drain")
	pool = 0
	// SceneKit can finish a submitted render asynchronously during teardown.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && trackedSceneDeallocs.Load() == before {
		tickPool := send(class("NSAutoreleasePool"), "new")
		tick := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.02)
		send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", tick)
		send(tickPool, "drain")
	}
	if got := trackedSceneDeallocs.Load() - before; got != 1 {
		return fmt.Errorf("scene deallocation count = %d, want one", got)
	}
	return nil
}
