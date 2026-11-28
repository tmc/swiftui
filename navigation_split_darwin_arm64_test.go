package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
)

func TestNavigationSplitView(t *testing.T) {
	for _, tc := range []struct {
		name string
		view ui.View
	}{
		{"two columns", ui.NavigationSplitView(ui.Text("Sidebar"), ui.Text("Detail"))},
		{"three columns", ui.NavigationSplitViewThreeColumn(ui.Text("Sidebar"), ui.Text("Content"), ui.Text("Detail"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runOnMain(t, func() error {
				host, err := ui.NewHost(func() ui.Viewable { return tc.view.FrameSize(720, 400) })
				if err != nil {
					return err
				}
				defer host.Close()
				size, err := host.FittingSize()
				if err != nil {
					return err
				}
				if size != (ui.Size{Width: 720, Height: 400}) {
					return fmt.Errorf("split view fitting size = %v", size)
				}
				return nil
			})
		})
	}
}

func ExampleNavigationSplitView() {
	view := ui.NavigationSplitView(ui.Text("Folders"), ui.Text("Select a folder"))
	fmt.Println(view.IsEmpty())
	// Output: false
}

func ExampleNavigationSplitViewThreeColumn() {
	view := ui.NavigationSplitViewThreeColumn(ui.Text("Folders"), ui.Text("Files"), ui.Text("Preview"))
	fmt.Println(view.IsEmpty())
	// Output: false
}
