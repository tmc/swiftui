//go:build darwin && arm64

package native

import (
	"errors"
	"math"
	"os"
	"runtime"
	"testing"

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
		case result := <-done:
			os.Exit(result)
		}
	}
}

func TestNativeARKitHost(t *testing.T) {
	if err := (*Host)(nil).Close(); err != nil {
		t.Fatalf("off-main (*Host)(nil).Close() = %v, want nil", err)
	}
	if err := (&Host{}).Close(); err != nil {
		t.Fatalf("off-main (&Host{}).Close() = %v, want nil", err)
	}
	if host, err := NewARView(); host != nil || !errors.Is(err, ErrMainThread) {
		t.Fatalf("off-main initialization = %v, %v", host, err)
	}
	done := make(chan struct{})
	mainWork <- func() {
		defer close(done)
		host, err := NewARView()
		if err != nil {
			t.Error(err)
			return
		}
		defer func() {
			if err := host.Close(); err != nil {
				t.Error(err)
			}
		}()
		if err := host.WithNSView(func(view objc.ID) error {
			class := objc.GetClass("NSView")
			if !objc.Send[bool](view, objc.RegisterName("isKindOfClass:"), class) {
				t.Error("host does not expose an AppKit NSView")
			}
			if err := host.Close(); !errors.Is(err, ErrInUse) {
				t.Errorf("close during native borrow = %v", err)
			}
			return nil
		}); err != nil {
			t.Error(err)
		}
		width, height, err := host.FittingSize()
		if err != nil || width <= 0 || height <= 0 || math.IsInf(width, 0) || math.IsInf(height, 0) || math.IsNaN(width) || math.IsNaN(height) {
			t.Errorf("invalid fitting size %g × %g: %v", width, height, err)
		}
		t.Logf("stock SwiftUI placeholder fitting size %g × %g", width, height)
		alias := *host
		if err := host.Close(); err != nil {
			t.Error(err)
		}
		if _, _, err := alias.FittingSize(); !errors.Is(err, ErrClosed) {
			t.Errorf("fit through a closed alias = %v", err)
		}
	}
	<-done
}

func TestCheckVersion(t *testing.T) {
	for _, test := range []struct {
		version string
		want    error
	}{
		{"15.4", ErrUnavailable},
		{"25.9", ErrUnavailable},
		{"bad", ErrUnavailable},
		{"26", nil},
		{"26.0.1", nil},
	} {
		if err := checkVersion(test.version); !errors.Is(err, test.want) {
			t.Errorf("checkVersion(%q) = %v, want %v", test.version, err, test.want)
		}
	}
}
