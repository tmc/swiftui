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
	if !arkit.Available() || arkit.Err() != nil {
		t.Fatalf("ARKit placeholder unavailable: %v", arkit.Err())
	}
	done := make(chan error, 1)
	mainWork <- func() {
		h, err := swiftui.NewHost(nil, func() swiftui.Viewable { return arkit.NewARView() })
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
