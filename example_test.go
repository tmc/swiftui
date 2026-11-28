//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

func ExampleState() {
	count := swiftui.NewState(0)

	var changes int
	unsub := count.Subscribe(func() { changes++ })
	defer unsub()

	count.Set(1)
	count.Set(1) // no-op for equal values
	count.Update(func(n int) int { return n + 2 })

	fmt.Println("count:", count.Get())
	fmt.Println("changes:", changes)
	// Output:
	// count: 3
	// changes: 2
}

func ExampleVStack() {
	count := swiftui.NewState(0)

	view := swiftui.VStack(
		swiftui.Text("Counter").Font(swiftui.FontHeadline),
		swiftui.Button("Increment", func() {
			count.Update(func(n int) int { return n + 1 })
		}),
	).Spacing(12).Padding(16)

	_ = view
}

func ExampleApp() {
	swiftui.Main(func() {
		count := swiftui.NewState(0)

		app := swiftui.App{
			StandardMenus: true,
			Windows: []swiftui.WindowConfig{
				{
					ID:       "main",
					Title:    "Counter",
					Width:    320,
					Height:   200,
					Centered: true,
					Render: func() swiftui.Viewable {
						return swiftui.VStack(
							swiftui.Textf("Count: %d", count.Get()),
							swiftui.Button("Increment", func() {
								count.Update(func(n int) int { return n + 1 })
							}),
						).Spacing(12).Padding(20)
					},
				},
			},
		}

		if err := swiftui.Run(app); err != nil {
			log.Fatal(err)
		}
	})
}
