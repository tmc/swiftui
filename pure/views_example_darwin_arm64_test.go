//go:build darwin && arm64

package pure_test

import (
	"fmt"

	ui "github.com/tmc/swiftui/pure"
)

func Example() {
	count := ui.NewState(0)

	// Build a declarative, zero-defer SwiftUI view tree.
	// Views are immutable Go values until materialized by Host.Render.
	render := func() ui.Viewable {
		n := count.Get()
		return ui.VStack(
			ui.Textf("Counter: %d", n).
				Font(ui.FontHeadline).
				ForegroundColor(ui.ColorPrimary),
			ui.HStack(
				ui.Button("Decrement", func() { count.Update(func(v int) int { return v - 1 }) }),
				ui.Button("Increment", func() { count.Update(func(v int) int { return v + 1 }) }),
			).Spacing(8),
			ui.When(n > 0, ui.Textf("Updated %d times", n).Font(ui.FontCaption)),
		).Alignment(ui.HorizontalLeading).Spacing(12).Padding(16)
	}

	onMainThread(func() {
		host, err := ui.NewHost(nil, render)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		defer host.Close()

		sz1, err := host.FittingSize()
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		count.Set(3)
		if err := host.Render(); err != nil {
			fmt.Println("error:", err)
			return
		}
		sz2, err := host.FittingSize()
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println("positive:", sz1.Width > 0 && sz1.Height > 0)
		fmt.Println("grew:", sz2.Height > sz1.Height)
	})
	// Output:
	// positive: true
	// grew: true
}
