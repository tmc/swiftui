//go:build darwin && arm64 && !legacy

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	ui "github.com/tmc/swiftui/pure"
)

func init() { runtime.LockOSThread() }

func TestMain(m *testing.M) {
	if err := testTimerRender(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func testTimerRender() error {
	dir, err := os.MkdirTemp("", "swiftui-timer")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	timer := newTimer()
	defer timer.halt()
	var idle, previous image.Image
	for _, step := range []struct {
		name string
		act  func()
	}{
		{"idle", func() {}},
		{"started", timer.start},
		{"ticked", func() { timer.tick(timer.stop) }},
		{"stopped", timer.halt},
		{"reset", timer.reset},
	} {
		step.act()
		path := filepath.Join(dir, step.name+".png")
		if err := ui.RenderPNG(path, timer.render(), 380, 430, 1); err != nil {
			return fmt.Errorf("render %s: %w", step.name, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		decoded, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		if decoded.Bounds() != image.Rect(0, 0, 380, 430) {
			return fmt.Errorf("%s: unexpected bounds %v", step.name, decoded.Bounds())
		}
		switch step.name {
		case "idle":
			idle = decoded
			if _, _, _, alpha := decoded.At(190, 205).RGBA(); alpha == 0 {
				return fmt.Errorf("center of timer face is transparent")
			}
		case "reset":
			if timer.state.Get() != (timerState{}) {
				return fmt.Errorf("reset did not clear timer state")
			}
			if !sameRendering(idle, decoded) {
				return fmt.Errorf("reset timer did not restore initial rendering")
			}
		default:
			if sameRendering(previous, decoded) || sameRendering(idle, decoded) {
				return fmt.Errorf("%s timer did not change rendering", step.name)
			}
		}
		previous = decoded
	}
	return nil
}

func sameRendering(a, b image.Image) bool {
	// Native antialiasing can vary by one 8-bit channel step between renders.
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			ca := color.NRGBAModel.Convert(a.At(x, y)).(color.NRGBA)
			cb := color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA)
			if channelDelta(ca.R, cb.R) > 1 || channelDelta(ca.G, cb.G) > 1 ||
				channelDelta(ca.B, cb.B) > 1 || channelDelta(ca.A, cb.A) > 1 {
				return false
			}
		}
	}
	return true
}

func channelDelta(a, b uint8) uint8 {
	return max(a, b) - min(a, b)
}

func TestRapidRestartDiscardsStaleTicks(t *testing.T) {
	timer := newTimer()
	defer timer.halt()
	timer.start()
	old := timer.stop
	timer.start()
	if timer.stop != old {
		t.Fatal("duplicate start replaced active ticker")
	}
	timer.tick(old)
	timer.halt()
	timer.start()
	timer.tick(old)
	timer.tick(timer.stop)
	if got := timer.state.Get(); got != (timerState{elapsed: 2, running: true}) {
		t.Fatalf("restarted state = %+v", got)
	}
	timer.clear()
	if got := timer.state.Get(); got != (timerState{}) {
		t.Fatalf("reset state = %+v", got)
	}
}

func TestTimerLoadsNoProjectBridge(t *testing.T) {
	var count func() uint32
	var name func(uint32) string
	purego.RegisterLibFunc(&count, purego.RTLD_DEFAULT, "_dyld_image_count")
	purego.RegisterLibFunc(&name, purego.RTLD_DEFAULT, "_dyld_get_image_name")
	var swiftui bool
	for i, n := uint32(0), count(); i < n; i++ {
		path := name(i)
		swiftui = swiftui || strings.Contains(path, "/SwiftUICore.framework/")
		if strings.Contains(path, "SwiftUIBridge") {
			t.Fatalf("loaded project Swift bridge: %s", path)
		}
	}
	if !swiftui {
		t.Fatal("stock SwiftUICore was not loaded")
	}
}
