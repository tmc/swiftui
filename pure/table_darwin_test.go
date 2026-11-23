//go:build darwin && arm64

package pure_test

import (
	"fmt"
	"slices"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestTableCellOrder(t *testing.T) {
	var order []string
	columns := []ui.TableColumnSpec{
		ui.TableColumn(ui.Text("Short"), func(row int) ui.View {
			order = append(order, fmt.Sprintf("left:%d", row))
			return ui.Text("tiny")
		}),
		ui.TableColumn(ui.Text("Unequal-width heading"), func(row int) ui.View {
			order = append(order, fmt.Sprintf("right:%d", row))
			return ui.Text("longer cell content")
		}),
		ui.TableColumn(ui.Text("Empty column"), nil),
	}
	_ = ui.Table(-1, columns...)
	if len(order) != 0 {
		t.Fatalf("negative row count built cells: %v", order)
	}
	table := ui.Table(2, columns...)
	if want := []string{"left:0", "right:0", "left:1", "right:1"}; !slices.Equal(order, want) {
		t.Fatalf("cell order = %v, want %v", order, want)
	}
	runOnMain(t, func() error {
		host, err := ui.NewHost(nil, func() ui.Viewable {
			return table.FrameSize(300, 120)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		if err := host.Render(); err != nil {
			return err
		}
		if size, err := host.FittingSize(); err != nil || size.Width < 299 || size.Height < 119 {
			return fmt.Errorf("table fitting size = %+v, err=%v", size, err)
		}
		if len(order) != 4 {
			return fmt.Errorf("render invoked original cell callbacks again: %v", order)
		}
		return nil
	})
}
