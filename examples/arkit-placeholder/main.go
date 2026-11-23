// The arkit-placeholder example hosts the macOS placeholder with stock
// SwiftUI and reports its fitting size without opening a window.
package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/tmc/swiftui/arkit/native"
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	host, err := native.NewARView()
	if err != nil {
		log.Fatal(err)
	}
	width, height, err := host.FittingSize()
	if closeErr := host.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ARKit placeholder fitting size: %g × %g pt\n", width, height)
}
