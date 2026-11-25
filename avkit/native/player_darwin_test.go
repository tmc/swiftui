//go:build darwin

package native

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-mainWork:
			work()
		case status := <-done:
			os.Exit(status)
		}
	}
}

func fixtureURL(t *testing.T) string {
	t.Helper()
	path := os.Getenv("AVKIT_TEST_MEDIA")
	if path == "" {
		path = filepath.Join(t.TempDir(), "silent PCM.wav")
		const rate = 8000
		data := make([]byte, 44+rate*2*2)
		copy(data, "RIFF")
		binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
		copy(data[8:], "WAVEfmt ")
		binary.LittleEndian.PutUint32(data[16:], 16)
		binary.LittleEndian.PutUint16(data[20:], 1)
		binary.LittleEndian.PutUint16(data[22:], 1)
		binary.LittleEndian.PutUint32(data[24:], rate)
		binary.LittleEndian.PutUint32(data[28:], rate*2)
		binary.LittleEndian.PutUint16(data[32:], 2)
		binary.LittleEndian.PutUint16(data[34:], 16)
		copy(data[36:], "data")
		binary.LittleEndian.PutUint32(data[40:], uint32(len(data)-44))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return (&url.URL{Scheme: "file", Path: absolute}).String()
}

func TestPlayerOwnership(t *testing.T) {
	if err := (*Player)(nil).Close(); err != nil {
		t.Fatalf("off-main (*Player)(nil).Close() = %v, want nil", err)
	}
	if err := (&Player{}).Close(); err != nil {
		t.Fatalf("off-main (&Player{}).Close() = %v, want nil", err)
	}
	source := fixtureURL(t)
	if p, err := Open(source); p != nil || !errors.Is(err, ErrMainThread) {
		t.Fatalf("off-main Open = %v, %v", p, err)
	}
	result := make(chan error, 1)
	mainWork <- func() { result <- verifyPlayer(source) }
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

type mediaTime struct {
	Value int64
	Scale int32
	Flags uint32
	Epoch int64
}

func verifyPlayer(source string) error {
	if err := loadAVKit(); err != nil {
		return err
	}
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer func() { pool.Send(sel("drain")) }()
	if p, err := Open("relative/path"); p != nil || err == nil {
		return fmt.Errorf("relative video URL = %v, %v", p, err)
	}
	p, err := Open(source)
	if err != nil {
		return err
	}
	defer p.Close()
	var initWeak func(*objc.ID, objc.ID) objc.ID
	var loadWeak func(*objc.ID) objc.ID
	var destroyWeak func(*objc.ID)
	purego.RegisterLibFunc(&initWeak, purego.RTLD_DEFAULT, "objc_initWeak")
	purego.RegisterLibFunc(&loadWeak, purego.RTLD_DEFAULT, "objc_loadWeakRetained")
	purego.RegisterLibFunc(&destroyWeak, purego.RTLD_DEFAULT, "objc_destroyWeak")
	var weakView, weakPlayer objc.ID
	var pin runtime.Pinner
	pin.Pin(&weakView)
	pin.Pin(&weakPlayer)
	defer pin.Unpin()
	container := class("NSView").Send(sel("new"))
	defer func() { container.Send(sel("release")) }()
	var view, player objc.ID
	if err := p.WithNSView(func(id objc.ID) error {
		view, player = id, id.Send(sel("player"))
		if player == 0 || !objc.Send[bool](view, sel("isKindOfClass:"), objc.GetClass("AVPlayerView")) ||
			objc.Send[int](view, sel("controlsStyle")) != 1 || !objc.Send[bool](view, sel("showsFullScreenToggleButton")) {
			return fmt.Errorf("AVKit view did not expose an inline player and full-screen control")
		}
		if err := p.Close(); !errors.Is(err, ErrInUse) {
			return fmt.Errorf("close while borrowed = %v", err)
		}
		initWeak(&weakView, view)
		initWeak(&weakPlayer, player)
		container.Send(sel("addSubview:"), id)
		return nil
	}); err != nil {
		return err
	}
	defer destroyWeak(&weakView)
	defer destroyWeak(&weakPlayer)
	heldPlayer := loadWeak(&weakPlayer)
	defer func() { heldPlayer.Send(sel("release")) }()
	if heldPlayer != player {
		return fmt.Errorf("live native player weak slot = %#x, want %#x", heldPlayer, player)
	}
	if err := p.Play(); err != nil {
		return err
	}
	if err := waitForPlayback(heldPlayer); err != nil {
		return err
	}
	if err := p.Pause(); err != nil {
		return err
	}
	if got := objc.Send[float32](heldPlayer, sel("rate")); got != 0 {
		return fmt.Errorf("paused player rate = %g", got)
	}
	closeErr := p.Close()
	itemAfterClose := heldPlayer.Send(sel("currentItem"))
	rateAfterClose := objc.Send[float32](heldPlayer, sel("rate"))
	heldPlayer.Send(sel("release"))
	heldPlayer = 0
	if closeErr != nil {
		return closeErr
	}
	if itemAfterClose != 0 || rateAfterClose != 0 {
		return fmt.Errorf("closed player still has a media item or playback rate")
	}
	alias := *p
	if err := alias.Play(); !errors.Is(err, ErrClosed) {
		return fmt.Errorf("play through a closed alias = %v", err)
	}
	if err := alias.Close(); err != nil {
		return err
	}
	attached := loadWeak(&weakView)
	attachedPlayer := attached.Send(sel("player"))
	attached.Send(sel("release"))
	if attached != view || attachedPlayer != 0 {
		return fmt.Errorf("container-owned view after close = (%#x, %#x)", attached, attachedPlayer)
	}
	container.Send(sel("release"))
	container = 0
	pool.Send(sel("drain"))
	pool = 0
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		nativePlayer, nativeView := loadWeak(&weakPlayer), loadWeak(&weakView)
		nativePlayer.Send(sel("release"))
		nativeView.Send(sel("release"))
		if nativePlayer == 0 && nativeView == 0 {
			return nil
		}
		runLoopStep()
	}
	return fmt.Errorf("AVKit player or view survived closing its owner")
}

func waitForPlayback(player objc.ID) error {
	for deadline := time.Now().Add(6 * time.Second); time.Now().Before(deadline); {
		if objc.Send[int](player.Send(sel("currentItem")), sel("status")) == 2 {
			return fmt.Errorf("AVPlayer could not open the local fixture")
		}
		current := objc.Send[mediaTime](player, sel("currentTime"))
		if current.Value > 0 && current.Scale > 0 {
			return nil
		}
		runLoopStep()
	}
	return fmt.Errorf("local AVKit playback did not advance")
}

func runLoopStep() {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	until := class("NSDate").Send(sel("dateWithTimeIntervalSinceNow:"), 0.025)
	class("NSRunLoop").Send(sel("currentRunLoop")).Send(sel("runUntilDate:"), until)
}
