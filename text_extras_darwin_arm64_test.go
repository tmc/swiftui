//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"testing"
	"time"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestTextFieldCallbacks(t *testing.T) {
	val := ui.NewState("hello")
	cases := []struct {
		name string
		view ui.View
	}{
		{
			"with-callbacks",
			ui.TextFieldCallbacks("Name", val.Binding(), func(bool) {}, func() {}),
		},
		{
			"nil-callbacks",
			ui.TextFieldCallbacks("Name", val.Binding(), nil, nil),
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
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Height <= 0 {
				return fmt.Errorf("%s: unexpected height %.2f", c.name, size.Height)
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestSecureFieldCallbacks(t *testing.T) {
	secret := ui.NewState("s3cr3t")
	cases := []struct {
		name string
		view ui.View
	}{
		{"with-commit", ui.SecureFieldCallbacks("Password", secret.Binding(), func() {})},
		{"nil-commit", ui.SecureFieldCallbacks("Password", secret.Binding(), nil)},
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
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Height <= 0 {
				return fmt.Errorf("%s: unexpected height %.2f", c.name, size.Height)
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestTextEditorOnChange(t *testing.T) {
	body := ui.NewState("initial text")
	cases := []struct {
		name string
		view ui.View
	}{
		{"with-onchange", ui.TextEditorOnChange(body.Binding(), func(string) {})},
		{"nil-onchange", ui.TextEditorOnChange(body.Binding(), nil)},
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
			size, err := host.SizeThatFits(ui.Size{Width: 240, Height: 120})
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

func TestUnderlineAndStrikethrough(t *testing.T) {
	cases := []struct {
		name string
		view ui.View
	}{
		{"underline-on", ui.Text("Underlined").Underline(true)},
		{"underline-off", ui.Text("Plain").Underline(false)},
		{"strikethrough-on", ui.Text("Struck").Strikethrough(true)},
		{"strikethrough-off", ui.Text("Plain").Strikethrough(false)},
		{"both", ui.Text("Both").Underline(true).Strikethrough(true)},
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
			size, err := host.SizeThatFits(ui.Size{Width: 200, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width <= 0 || size.Height <= 0 {
				return fmt.Errorf("%s: empty size %v", c.name, size)
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestTruncationMode(t *testing.T) {
	if got := ui.TruncationModeHead.String(); got != "head" {
		t.Fatalf("TruncationModeHead.String() = %q", got)
	}
	if got := ui.TruncationModeTail.String(); got != "tail" {
		t.Fatalf("TruncationModeTail.String() = %q", got)
	}
	if got := ui.TruncationModeMiddle.String(); got != "middle" {
		t.Fatalf("TruncationModeMiddle.String() = %q", got)
	}

	const long = "A very long line of text that should truncate cleanly"
	cases := []struct {
		name string
		view ui.View
	}{
		{"head", ui.Text(long).LineLimit(1).TruncationMode(ui.TruncationModeHead)},
		{"tail", ui.Text(long).LineLimit(1).TruncationMode(ui.TruncationModeTail)},
		{"middle", ui.Text(long).LineLimit(1).TruncationMode(ui.TruncationModeMiddle)},
		{"invalid", ui.Text(long).LineLimit(1).TruncationMode(ui.TruncationMode(99))},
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
			size, err := host.SizeThatFits(ui.Size{Width: 80, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width <= 0 || size.Width > 80.5 {
				return fmt.Errorf("%s: unexpected truncated width %.2f", c.name, size.Width)
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		return nil
	})
}

func TestTimerInterval(t *testing.T) {
	now := time.Now()
	end := now.Add(5 * time.Minute)
	pre1678Start := time.Date(1600, 1, 1, 0, 0, 0, 500_000_000, time.UTC)
	pre1678End := pre1678Start.Add(5 * time.Minute)
	post2262Start := time.Date(2300, 1, 1, 0, 0, 0, 250_000_000, time.UTC)
	post2262End := post2262Start.Add(5 * time.Minute)
	cases := []struct {
		name string
		view ui.View
	}{
		{"counts-down", ui.TextTimerInterval(now, end, true)},
		{"counts-up", ui.TextTimerInterval(now, end, false)},
		{"zero-width", ui.TextTimerInterval(now, now, true)},
		{"pre-1678", ui.TextTimerInterval(pre1678Start, pre1678End, true)},
		{"post-2262", ui.TextTimerInterval(post2262Start, post2262End, false)},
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
			size, err := host.SizeThatFits(ui.Size{Width: 160, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", c.name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width <= 0 || size.Height <= 0 {
				return fmt.Errorf("%s: empty size %v", c.name, size)
			}
			t.Logf("%s %.2fx%.2f", c.name, size.Width, size.Height)
		}
		for _, bad := range []struct {
			name       string
			start, end time.Time
		}{
			{"end-precedes-start", end, now},
			{"zero-start", time.Time{}, now},
			{"zero-end", now, time.Time{}},
			{"both-zero", time.Time{}, time.Time{}},
		} {
			badHost, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				return ui.TextTimerInterval(bad.start, bad.end, true)
			})
			if err == nil {
				_ = badHost.Close()
				return fmt.Errorf("%s: expected error", bad.name)
			}
		}
		return nil
	})
}

func TestTextExtrasForegroundStyleNamed(t *testing.T) {
	names := []string{
		"", "primary", "secondary", "tertiary", "quaternary",
		"red", "orange", "yellow", "green", "mint", "teal", "cyan",
		"blue", "indigo", "purple", "pink", "brown",
		"white", "gray", "black", "clear", "accentColor",
		"CustomAssetColor",
	}
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		for _, name := range names {
			host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
				return ui.Text("Sample").ForegroundStyleNamed(name)
			})
			if err != nil {
				return fmt.Errorf("name=%q: %w", name, err)
			}
			size, err := host.SizeThatFits(ui.Size{Width: 120, Height: 40})
			closeErr := host.Close()
			if err != nil {
				return fmt.Errorf("name=%q: %w", name, err)
			}
			if closeErr != nil {
				return closeErr
			}
			if size.Width <= 0 || size.Height <= 0 {
				return fmt.Errorf("name=%q: empty size %v", name, size)
			}
		}
		return nil
	})
}
