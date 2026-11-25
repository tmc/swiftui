//go:build !darwin

package mainthread_test

import (
	"testing"

	"github.com/tmc/swiftui/internal/mainthread"
)

func TestOnMain(t *testing.T) {
	if mainthread.OnMain() {
		t.Fatal("OnMain() = true on non-Darwin platform, want false")
	}
}
