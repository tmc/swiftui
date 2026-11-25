//go:build darwin

package mainthread_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/tmc/swiftui/internal/mainthread"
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
		case code := <-done:
			os.Exit(code)
		}
	}
}

func TestOnMain(t *testing.T) {
	if mainthread.OnMain() {
		t.Fatal("OnMain() = true on test goroutine, want false")
	}
	got := make(chan bool, 1)
	mainWork <- func() {
		got <- mainthread.OnMain()
	}
	if !<-got {
		t.Fatal("OnMain() = false on main OS thread, want true")
	}
}
