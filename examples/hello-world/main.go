//go:build darwin

// Command hello-world shows a native SwiftUI window from Go.
//
// Run go run . to use the generated SwiftUI bindings on macOS arm64.
// Intel Macs use the original backend. The build-pure.sh script selects
// the separate Go 1.27 bindings for comparison.
package main

import (
	"log"
	"runtime"
)

const (
	helloTitle  = "Hello World"
	helloWidth  = 500
	helloHeight = 320
)

func init() { runtime.LockOSThread() }

func main() {
	if err := runHello(helloContent()); err != nil {
		log.Fatal(err)
	}
}

func helloContent() helloView {
	return helloVStack(18,
		helloSpacer(),
		helloZStack(
			helloCircle(112, helloRGBA(0.28, 0.55, 1.0, 0.14)),
			helloLargeImage("hand.wave.fill", helloRGBA(0.35, 0.65, 1.0, 1.0)),
		),
		helloText("Hello from Go!").Font(helloLargeTitle).FontWeight(helloBold),
		helloSecondaryCentered(helloText("A native macOS window rendered through SwiftUI and driven from Go.").Font(helloBody)),
		helloLabel("purego bridge", "sparkles").Font(helloCaption).
			ForegroundStyle(helloRGBA(0.3, 0.8, 0.4, 1.0)),
		helloSpacer(),
	).Padding(28)
}
