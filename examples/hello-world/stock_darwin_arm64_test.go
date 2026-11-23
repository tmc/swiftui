//go:build !hellopure

package main

import (
	"fmt"
	"os"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	s "github.com/tmc/swiftui/examples/hello-world/internal/stackbind"
)

var helloHostErr error

func TestMain(m *testing.M) {
	helloHostErr = checkHelloHost()
	os.Exit(m.Run())
}

func TestStockHelloHost(t *testing.T) {
	if helloHostErr != nil {
		t.Fatal(helloHostErr)
	}
}

func checkHelloHost() error {
	lib, err := s.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	sel := objc.RegisterName
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(sel("new"))
	defer pool.Send(sel("drain"))
	app := objc.ID(objc.GetClass("NSApplication")).Send(sel("sharedApplication"))
	if app == 0 {
		return fmt.Errorf("create AppKit application")
	}
	host, err := newHelloHost(lib, helloContent())
	if err != nil {
		return err
	}
	defer host.Close()
	return host.SwiftValue().Borrow(func(p unsafe.Pointer) error {
		view := *(*objc.ID)(p)
		if !objc.Send[bool](view, sel("isKindOfClass:"), objc.GetClass("NSView")) {
			return fmt.Errorf("generated host is not an AppKit view")
		}
		type size struct{ Width, Height float64 }
		fitting := objc.Send[size](view, sel("fittingSize"))
		if fitting.Width <= 0 || fitting.Height <= 0 {
			return fmt.Errorf("invalid Hello World fitting size %+v", fitting)
		}
		return nil
	})
}
