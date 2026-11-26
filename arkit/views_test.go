//go:build darwin && arm64

package arkit_test

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/arkit"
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

func TestARViewPlaceholder(t *testing.T) {
	runOnMain(t, func() error {
		fitting := func(view swiftui.View) (swiftui.Size, error) {
			host, err := swiftui.NewHost(func() swiftui.Viewable { return view })
			if err != nil {
				return swiftui.Size{}, err
			}
			defer host.Close()
			return host.FittingSize()
		}
		got, err := fitting(arkit.View())
		if err != nil {
			return err
		}
		want, err := fitting(swiftui.Empty())
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("arkit.View fitting size = %v; Empty fitting size = %v", got, want)
		}
		return nil
	})
}
