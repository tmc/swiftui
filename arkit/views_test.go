//go:build darwin && arm64

package arkit_test

import (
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

func TestARViewPlaceholder(t *testing.T) {
	done := make(chan error, 1)
	mainWork <- func() {
		h, err := swiftui.NewHost(func() swiftui.Viewable { return arkit.View() })
		if err != nil {
			done <- err
			return
		}
		done <- h.Close()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
