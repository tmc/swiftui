//go:build darwin && arm64

// Command arkit-placeholder reports the macOS ARKit placeholder status using
// both the SwiftUI arkit overlay and arkit/native without opening a window.
//
// Usage:
//
//	CGO_ENABLED=0 go run ./examples/arkit-placeholder
package main

import (
	"errors"
	"fmt"
	"log"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/arkit"
	"github.com/tmc/swiftui/arkit/native"
)

type placeholderStatus struct {
	swiftUI ui.Size
	nativeW float64
	nativeH float64
}

func main() {
	ui.Main(func() {
		status, err := probePlaceholder()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("SwiftUI arkit.View() fitting size: %g × %g pt\n", status.swiftUI.Width, status.swiftUI.Height)
		fmt.Printf("ARKit native placeholder fitting size: %g × %g pt\n", status.nativeW, status.nativeH)
	})
}

func probePlaceholder() (placeholderStatus, error) {
	host, err := ui.NewHost(func() ui.Viewable { return arkit.View() })
	if err != nil {
		return placeholderStatus{}, fmt.Errorf("host arkit.View: %w", err)
	}
	swiftSize, fitErr := host.FittingSize()
	if err := errors.Join(fitErr, host.Close()); err != nil {
		return placeholderStatus{}, fmt.Errorf("measure arkit.View: %w", err)
	}

	nativeHost, err := native.NewARView()
	if err != nil {
		return placeholderStatus{}, fmt.Errorf("create arkit/native host: %w", err)
	}
	w, h, nativeFitErr := nativeHost.FittingSize()
	if err := errors.Join(nativeFitErr, nativeHost.Close()); err != nil {
		return placeholderStatus{}, fmt.Errorf("measure arkit/native host: %w", err)
	}

	return placeholderStatus{
		swiftUI: swiftSize,
		nativeW: w,
		nativeH: h,
	}, nil
}
