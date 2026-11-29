//go:build darwin && arm64

package swiftui

import (
	"errors"
	"testing"
)

func TestRunOnMainWithoutApp(t *testing.T) {
	called := false
	err := RunOnMain(func() { called = true })
	if !errors.Is(err, ErrAppNotRunning) {
		t.Fatalf("RunOnMain error = %v, want ErrAppNotRunning", err)
	}
	if called {
		t.Fatal("RunOnMain ran fn with no App running")
	}
}
