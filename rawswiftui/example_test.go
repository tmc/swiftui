//go:build darwin && arm64

package rawswiftui_test

import (
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/rawswiftui"
)

func Example() {
	badge := rawswiftui.View(`
		HStack(spacing: 8) {
			Image(systemName: "swift").foregroundStyle(.orange)
			Text("Embedded SwiftUI").font(.headline)
		}
		.padding(12)
	`)
	_ = swiftui.VStack(
		swiftui.Text("Pure Go Host"),
		badge,
	)
}
