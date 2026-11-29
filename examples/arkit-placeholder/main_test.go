//go:build darwin && arm64

package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"

	ui "github.com/tmc/swiftui"
)

var onMain = make(chan func())

func TestMain(m *testing.M) {
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case work := <-onMain:
			work()
		case result := <-done:
			os.Exit(result)
		}
	}
}

func TestProbePlaceholder(t *testing.T) {
	errCh := make(chan error, 1)
	onMain <- func() {
		status, err := probePlaceholder()
		if err != nil {
			errCh <- err
			return
		}
		emptyHost, err := ui.NewHost(func() ui.Viewable { return ui.Empty() })
		if err != nil {
			errCh <- err
			return
		}
		emptySize, fitErr := emptyHost.FittingSize()
		_ = emptyHost.Close()
		if fitErr != nil {
			errCh <- fitErr
			return
		}
		if status.swiftUI != emptySize {
			errCh <- fmt.Errorf("arkit.View fitting size = %v, want %v", status.swiftUI, emptySize)
			return
		}
		if status.nativeW <= 0 || status.nativeH <= 0 || math.IsNaN(status.nativeW) || math.IsNaN(status.nativeH) || math.IsInf(status.nativeW, 0) || math.IsInf(status.nativeH, 0) {
			errCh <- fmt.Errorf("invalid native fitting size: %g x %g", status.nativeW, status.nativeH)
			return
		}
		errCh <- nil
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}
