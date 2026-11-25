//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	pure "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestLocalAuthInvalidatedContext(t *testing.T) {
	replies := make(chan error, 32)
	runOnMain(t, func() error {
		for range cap(replies) {
			if err := pure.EvaluateInvalidatedLocalAuth(replies); err != nil {
				return err
			}
		}
		return nil
	})
	deadline := time.After(5 * time.Second)
	for i := range cap(replies) {
		select {
		case err := <-replies:
			if err != nil {
				t.Fatal(err)
			}
		case <-deadline:
			t.Fatalf("received %d of %d native replies", i, cap(replies))
		}
	}
}

func TestLocalAuthRejectsInvalidReason(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		s := pure.NewScope(lib)
		defer s.Close()
		for _, reason := range []string{"", "  ", "embedded\x00nul", "\xff"} {
			if _, err := pure.MaterializeView(pure.NewLocalAuthView(reason), s); err == nil {
				return fmt.Errorf("invalid reason %q was accepted", reason)
			}
		}
		return nil
	})
}

func TestLocalAuthButtonNativeDispatch(t *testing.T) {
	replies := make(chan error, 8)
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		app := send(class("NSApplication"), "sharedApplication")
		send(app, "setActivationPolicy:", int(1))
		send(app, "finishLaunching")
		base := swiftclosure.EscapingContextsLive()
		pool := send(class("NSAutoreleasePool"), "new")
		err = clickLocalAuthButton(lib, replies)
		send(pool, "drain")
		for i := 0; i < 5 && swiftclosure.EscapingContextsLive() != base; i++ {
			pool = send(class("NSAutoreleasePool"), "new")
			pumpAppKit()
			send(pool, "drain")
		}
		if err != nil {
			return err
		}
		if got := swiftclosure.EscapingContextsLive(); got != base {
			return fmt.Errorf("host teardown left %d Swift closure contexts, want %d", got, base)
		}
		return nil
	})
	select {
	case err := <-replies:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("native button action did not receive the invalidated LAContext reply")
	}
	select {
	case <-replies:
		t.Fatal("native button action delivered twice")
	default:
	}
}

func clickLocalAuthButton(lib *swiftuibind.Library, replies chan<- error) error {
	button := pure.MakeInvalidatedLocalAuthButton(replies)
	host, err := pure.NewHostWithLib(lib, func() pure.Viewable { return button.FrameSize(320, 120) })
	if err != nil {
		return err
	}
	defer host.Close()
	view, err := hostingView(host)
	if err != nil {
		return err
	}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		nsRect{0, 0, 320, 120}, uint(1), uint(2), false)
	send(win, "setReleasedWhenClosed:", false)
	defer send(win, "release")
	defer send(win, "close")
	send(win, "setContentView:", view)
	defer send(win, "setContentView:", objc.ID(0))
	send(win, "makeKeyAndOrderFront:", objc.ID(0))
	pumpAppKit()
	if err := host.Render(); err != nil {
		return err
	}
	// The only control is centered in a fixed-size hosting view. SwiftUI
	// may draw the button itself without creating a native NSButton.
	bounds := objc.Send[nsRect](view, objc.RegisterName("bounds"))
	center := swiftuibind.CGPoint{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2}
	location := objc.Send[swiftuibind.CGPoint](view, objc.RegisterName("convertPoint:toView:"), center, objc.ID(0))
	if !clickInWindow(win, location) {
		return fmt.Errorf("create native AppKit mouse events")
	}
	pumpAppKit()
	return nil
}
