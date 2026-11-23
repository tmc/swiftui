//go:build darwin && arm64

// Command point-chart displays a native Swift Charts point chart.
package main

import (
	"log"
	"runtime"

	ui "github.com/tmc/swiftui/pure"
)

func main() {
	runtime.LockOSThread()
	err := ui.RunWindow("Latency sample", 420, 280, func() ui.Viewable {
		return ui.VStack(
			ui.Text("Observed request latency"),
			ui.PointChart("Latency (ms)", 3.25, "Requests", 7).FrameSize(360, 200),
		)
	})
	if err != nil {
		log.Fatal(err)
	}
}
