//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestListSelectableAndStyles(t *testing.T) {
	strSel := ui.NewState("alpha")
	intSel := ui.NewState(1)

	styles := []struct {
		style ui.ListStyle
		want  string
	}{
		{ui.ListStyleAutomatic, "automatic"},
		{ui.ListStylePlain, "plain"},
		{ui.ListStyleSidebar, "sidebar"},
		{ui.ListStyleBordered, "bordered"},
		{ui.ListStyleBorderedAlternating, "borderedAlternating"},
		{ui.ListStyleInset, "inset"},
	}
	for _, tc := range styles {
		if got := tc.style.String(); got != tc.want {
			t.Fatalf("ListStyle(%d).String() = %q, want %q", tc.style, got, tc.want)
		}
	}

	cases := []struct {
		name string
		view ui.View
	}{
		{
			"selectable-string",
			ui.SelectableList(strSel.Binding(),
				ui.Text("Alpha").Tag("alpha"),
				ui.Text("Beta").Tag("beta"),
			),
		},
		{
			"selectable-int",
			ui.SelectableList(intSel.Binding(),
				ui.Text("One").Tag(1),
				ui.Text("Two").Tag(2),
			),
		},
		{"style-automatic", ui.List(ui.Text("Row")).ListStyle(ui.ListStyleAutomatic)},
		{"style-plain", ui.List(ui.Text("Row")).ListStyle(ui.ListStylePlain)},
		{"style-sidebar", ui.List(ui.Text("Row")).ListStyle(ui.ListStyleSidebar)},
		{"style-bordered", ui.List(ui.Text("Row")).ListStyle(ui.ListStyleBordered)},
		{"style-bordered-alt", ui.List(ui.Text("Row")).ListStyle(ui.ListStyleBorderedAlternating)},
		{"style-inset", ui.List(ui.Text("Row")).ListStyle(ui.ListStyleInset)},
		{"style-invalid-fallback", ui.List(ui.Text("Row")).ListStyle(ui.ListStyle(99))},
		{
			"row-background-color",
			ui.List(
				ui.Text("Colored").ListRowBackground(ui.ColorBlue.View()),
				ui.Text("Cleared").ListRowBackground(nil),
			),
		},
	}

	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		for _, c := range cases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return c.view })
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			size, err := host.SizeThatFits(ui.Size{Width: 240, Height: 180})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestSectionExpanded(t *testing.T) {
	open := ui.NewState(true)
	closed := ui.NewState(false)

	cases := []struct {
		name string
		view ui.View
	}{
		{
			"title-expanded",
			ui.List(ui.SectionExpanded("Details", open.Binding(), ui.Text("Item 1"), ui.Text("Item 2"))),
		},
		{
			"title-collapsed",
			ui.List(ui.SectionExpanded("Details", closed.Binding(), ui.Text("Item 1"))),
		},
		{
			"custom-header-expanded",
			ui.List(ui.SectionExpandedView(
				ui.Label("Files", "folder"),
				open.Binding(),
				ui.Text("README.md"),
			)),
		},
		{
			"custom-header-collapsed",
			ui.List(ui.SectionExpandedView(
				ui.Text("Archived").FontWeight(ui.WeightBold),
				closed.Binding(),
				ui.Text("Old.txt"),
			)),
		},
	}

	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		for _, c := range cases {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return c.view })
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			size, err := host.SizeThatFits(ui.Size{Width: 240, Height: 180})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestNavTitle(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		view := ui.NavigationStack(
			ui.VStack(ui.Text("Body")).NavigationTitle("Settings"),
		)
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return view })
		if err != nil {
			return err
		}
		size, err := host.SizeThatFits(ui.Size{Width: 300, Height: 200})
		closeErr := host.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		t.Logf("nav-title %.2fx%.2f", size.Width, size.Height)
		return nil
	})
}
