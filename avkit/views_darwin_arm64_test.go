//go:build darwin && arm64

package avkit_test

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/avkit"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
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

type nsRect struct{ X, Y, W, H float64 }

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

func pumpAppKit() {
	deadline := send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.1)
	send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", deadline)
}

type avkitTime struct {
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

func TestVideoPlayerEmpty(t *testing.T) {
	runOnMain(t, func() error {
		player, err := avkit.NewVideoPlayer(0)
		if err != nil {
			return err
		}
		defer player.Close()
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		s := viewcore.NewScope(lib)
		defer s.Close()
		if _, err := viewcore.MaterializeView(s, swiftui.ZStack(player.View()).FrameSize(320, 200)); err != nil {
			return err
		}
		if err := player.Close(); err != nil {
			return err
		}
		if _, err := viewcore.MaterializeView(s, swiftui.ZStack(player.View()).FrameSize(320, 200)); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("materializing closed player returned %v", err)
		}
		return nil
	})
}

func TestVideoPlayerNativePlayback(t *testing.T) {
	const child = "SWIFTUI_TEST_AVKIT_PLAYBACK_CHILD"
	if os.Getenv(child) == "" {
		bin, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, "-test.run=^TestVideoPlayerNativePlayback$", "-test.v", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("fresh VideoPlayer process: %v\n%s", err, out)
		}
		return
	}
	data, err := base64.StdEncoding.DecodeString(avkitBlueMP4)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "blue.mp4")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	runOnMain(t, func() error { return testVideoNative(path) })
}

func testVideoNative(path string) error {
	foundation, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(foundation)
	// Load SwiftUI (and AppKit) before class lookups, following the window host.
	bindings, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer bindings.Close()
	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", int(1))
	send(app, "finishLaunching")
	base := swiftclosure.EscapingContextsLive()
	pool := send(class("NSAutoreleasePool"), "new")
	url := send(class("NSURL"), "fileURLWithPath:", send(class("NSString"), "stringWithUTF8String:", path))
	player := send(send(class("AVPlayer"), "alloc"), "initWithURL:", url)
	if player == 0 {
		send(pool, "drain")
		return fmt.Errorf("create native AVPlayer from fixture")
	}
	// The caller has loaded AVFoundation but no AVKit. Assert that neither
	// player construction nor the SwiftUI host silently warmed the image.
	const rtldNoLoad = 0x10 // Darwin RTLD_NOLOAD
	const avkitPath = "/System/Library/Frameworks/AVKit.framework/AVKit"
	if handle, err := purego.Dlopen(avkitPath, purego.RTLD_NOW|rtldNoLoad); err == nil {
		purego.Dlclose(handle)
		send(player, "release")
		send(pool, "drain")
		return fmt.Errorf("AVKit was loaded before mounting the player")
	}
	live, closeWeak := weakAVObject(player)
	defer closeWeak()
	err = exerciseVideoView(player)
	send(pool, "drain")
	if err != nil {
		return err
	}
	if !waitForVideo(func() bool { return !live() && swiftclosure.EscapingContextsLive() == base }) {
		return fmt.Errorf("teardown left AVPlayer alive=%t, Swift callback contexts=%d (want %d)", live(), swiftclosure.EscapingContextsLive(), base)
	}
	return nil
}

func exerciseVideoView(player objc.ID) (err error) {
	var marker objc.ID
	overlay, err := swiftui.NewNativeView(swiftui.NativeViewCallbacks[objc.ID]{
		Make: func() (objc.ID, error) {
			marker = send(class("NSView"), "new")
			return marker, nil
		},
		Dismantle: func(objc.ID) { marker = 0 },
	})
	if err != nil {
		send(player, "release")
		return err
	}
	defer func() { err = errors.Join(err, overlay.Close()) }()
	video, err := avkit.NewVideoPlayerWithOverlay(player, swiftui.ZStack(overlay).FrameSize(40, 20))
	send(player, "release") // all subsequent calls borrow the wrapper's retained player
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, video.Close()) }()
	show := swiftui.NewState(true)
	host, err := swiftui.NewHost(func() swiftui.Viewable {
		if show.Get() {
			return swiftui.ZStack(video.View()).FrameSize(320, 200)
		}
		return swiftui.Empty().FrameSize(320, 200)
	})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, host.Close()) }()
	root, err := host.NSView()
	if err != nil {
		return err
	}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		nsRect{0, 0, 320, 200}, uint(1), uint(2), false)
	send(win, "setReleasedWhenClosed:", false)
	defer send(win, "release")
	defer send(win, "close")
	send(win, "setContentView:", root)
	defer send(win, "setContentView:", objc.ID(0))
	send(win, "makeKeyAndOrderFront:", objc.ID(0))
	send(player, "play")

	var native objc.ID
	ready := waitForVideo(func() bool {
		views := findViews(root, "AVPlayerView")
		if len(views) != 1 {
			return false
		}
		native = views[0]
		t := currentVideoTime(player)
		return marker != 0 && objc.Send[bool](native, objc.RegisterName("isReadyForDisplay")) && t > 0.2
	})
	if !ready {
		return fmt.Errorf("local video did not display/progress: native=%#x marker=%#x time=%g", native, marker, currentVideoTime(player))
	}
	if got := send(native, "player"); got != player {
		return fmt.Errorf("native AVPlayerView player changed")
	}
	if style := objc.Send[int](native, objc.RegisterName("controlsStyle")); style != 1 {
		return fmt.Errorf("native controls style = %d, want inline", style)
	}
	if err := checkVideoOverlay(native, marker); err != nil {
		return err
	}

	send(player, "pause")
	if !waitForVideo(func() bool { return objc.Send[float32](player, objc.RegisterName("rate")) == 0 }) {
		return fmt.Errorf("AVPlayer did not pause")
	}
	paused := currentVideoTime(player)
	pumpAppKit()
	if got := currentVideoTime(player); math.Abs(got-paused) > 0.04 {
		return fmt.Errorf("paused AVPlayer progressed: %g to %g", paused, got)
	}
	if err := video.Close(); err != nil {
		return err
	}
	if send(native, "player") != player {
		return fmt.Errorf("Close released native mount’s ownership")
	}
	show.Set(false)
	if rendered, err := host.RenderIfDirty(); err != nil || !rendered {
		return fmt.Errorf("unmount render = (%v, %v)", rendered, err)
	}
	if !waitForVideo(func() bool { return marker == 0 && len(findViews(root, "AVPlayerView")) == 0 }) {
		return fmt.Errorf("dismantle left a native player or overlay attached")
	}
	return nil
}

func checkVideoOverlay(playerView, marker objc.ID) error {
	container := send(playerView, "contentOverlayView")
	found := false
	for parent := send(marker, "superview"); parent != 0; parent = send(parent, "superview") {
		if parent == container {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("SwiftUI overlay is outside AVKit contentOverlayView")
	}
	video := objc.Send[nsRect](playerView, objc.RegisterName("videoBounds"))
	markerBounds := objc.Send[nsRect](marker, objc.RegisterName("bounds"))
	markerRect := objc.Send[nsRect](marker, objc.RegisterName("convertRect:toView:"), markerBounds, playerView)
	if video.W <= 0 || video.H <= 0 || math.Abs(markerRect.X+markerRect.W/2-(video.X+video.W/2)) > 1 ||
		math.Abs(markerRect.Y+markerRect.H/2-(video.Y+video.H/2)) > 1 ||
		math.Abs(markerRect.W-40) > 1 || math.Abs(markerRect.H-20) > 1 {
		return fmt.Errorf("overlay marker %+v is not a centered 40x20 view over video %+v", markerRect, video)
	}
	return nil
}

func currentVideoTime(player objc.ID) float64 {
	t := objc.Send[avkitTime](player, objc.RegisterName("currentTime"))
	if t.Timescale <= 0 {
		return 0
	}
	return float64(t.Value) / float64(t.Timescale)
}

func waitForVideo(condition func() bool) bool {
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			return false
		}
		pool := send(class("NSAutoreleasePool"), "new")
		pumpAppKit()
		send(pool, "drain")
	}
	return true
}

func weakAVObject(id objc.ID) (live func() bool, close func()) {
	// A native weak slot observes AVPlayer deallocation without retaining it.
	var alloc func(uintptr) uintptr
	var free func(uintptr)
	var initWeak func(uintptr, objc.ID) objc.ID
	var loadWeakRetained func(uintptr) objc.ID
	var destroyWeak func(uintptr)
	purego.RegisterLibFunc(&alloc, purego.RTLD_DEFAULT, "malloc")
	purego.RegisterLibFunc(&free, purego.RTLD_DEFAULT, "free")
	purego.RegisterLibFunc(&initWeak, purego.RTLD_DEFAULT, "objc_initWeak")
	purego.RegisterLibFunc(&loadWeakRetained, purego.RTLD_DEFAULT, "objc_loadWeakRetained")
	purego.RegisterLibFunc(&destroyWeak, purego.RTLD_DEFAULT, "objc_destroyWeak")
	slot := alloc(8)
	initWeak(slot, id)
	return func() bool {
			obj := loadWeakRetained(slot)
			send(obj, "release")
			return obj != 0
		}, func() {
			destroyWeak(slot)
			free(slot)
		}
}
