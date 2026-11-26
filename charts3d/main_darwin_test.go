//go:build darwin && arm64

package charts3d_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"
)

var mainWork = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() {
		done <- m.Run()
	}()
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

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func send(obj objc.ID, sel string, args ...any) objc.ID {
	return obj.Send(objc.RegisterName(sel), args...)
}
