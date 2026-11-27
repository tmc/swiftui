//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestScrollExtras(t *testing.T) {
	behaviors := []struct {
		behavior ui.ScrollTargetBehavior
		want     string
	}{
		{ui.ScrollTargetBehaviorViewAligned, "viewAligned"},
		{ui.ScrollTargetBehaviorViewAlignedAlways, "viewAlignedAlways"},
		{ui.ScrollTargetBehaviorViewAlignedAlwaysByOne, "viewAlignedAlwaysByOne"},
		{ui.ScrollTargetBehaviorViewAlignedAlwaysByFew, "viewAlignedAlwaysByFew"},
		{ui.ScrollTargetBehaviorViewAlignedNever, "viewAlignedNever"},
		{ui.ScrollTargetBehaviorPaging, "paging"},
	}
	for _, tc := range behaviors {
		if got := tc.behavior.String(); got != tc.want {
			t.Fatalf("ScrollTargetBehavior(%d).String() = %q, want %q", tc.behavior, got, tc.want)
		}
	}

	cases := []struct {
		name string
		view ui.Viewable
	}{
		{
			"content-background-hidden",
			ui.List(ui.Text("Row")).ScrollContentBackgroundHidden(),
		},
		{
			"default-scroll-anchor-bottom",
			ui.ScrollView(ui.Text("Bottom")).DefaultScrollAnchor(ui.UnitPoint{X: 0.5, Y: 1}),
		},
		{
			"target-layout-enabled",
			ui.ScrollView(
				ui.VStack(ui.Text("A"), ui.Text("B")).ScrollTargetLayout(true),
			).ScrollTargetBehavior(ui.ScrollTargetBehaviorViewAligned),
		},
		{
			"target-layout-disabled",
			ui.ScrollView(
				ui.VStack(ui.Text("A")).ScrollTargetLayout(false),
			),
		},
		{
			"behavior-always",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehaviorViewAlignedAlways),
		},
		{
			"behavior-always-by-one",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehaviorViewAlignedAlwaysByOne),
		},
		{
			"behavior-always-by-few",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehaviorViewAlignedAlwaysByFew),
		},
		{
			"behavior-never",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehaviorViewAlignedNever),
		},
		{
			"behavior-paging",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehaviorPaging),
		},
		{
			"behavior-invalid-fallback",
			ui.ScrollView(ui.Text("A")).ScrollTargetBehavior(ui.ScrollTargetBehavior(99)),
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
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 120})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		for _, bad := range []ui.UnitPoint{
			{X: math.NaN(), Y: 0.5},
			{X: 0.5, Y: math.Inf(1)},
		} {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				return ui.ScrollView(ui.Text("Bad")).DefaultScrollAnchor(bad)
			})
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("expected error for invalid anchor %+v", bad)
			}
		}
		return nil
	})
}

func TestFocusModifiers(t *testing.T) {
	ns := ui.NewNamespace()
	defer ns.Close()
	closedNS := ui.NewNamespace()
	_ = closedNS.Close()

	cases := []struct {
		name string
		view ui.Viewable
	}{
		{"focusable-true", ui.Text("Focus me").Focusable(true)},
		{"focusable-false", ui.Text("Not focusable").Focusable(false)},
		{"focus-section", ui.VStack(ui.Text("Section")).FocusSection()},
		{
			"focus-scope-and-prefers-default",
			ui.VStack(
				ui.Button("Primary", nil).PrefersDefaultFocus(true, ns),
				ui.Button("Secondary", nil).PrefersDefaultFocus(false, ns),
			).FocusScopeID(ns),
		},
		{
			"prefers-default-without-ns",
			ui.Button("Default", nil).PrefersDefaultFocus(true, nil),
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
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 100})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		for _, bad := range []struct {
			name string
			view ui.View
		}{
			{"nil-ns-scope", ui.Text("Bad").FocusScopeID(nil)},
			{"closed-ns-scope", ui.Text("Bad").FocusScopeID(closedNS)},
			{"closed-ns-prefers", ui.Text("Bad").PrefersDefaultFocus(true, closedNS)},
		} {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable { return bad.view })
			if err == nil {
				_ = host.Close()
				return fmt.Errorf("%s: expected error", bad.name)
			}
		}
		return nil
	})
}
