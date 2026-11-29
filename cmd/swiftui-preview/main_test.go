//go:build darwin && arm64

package main

import (
	"testing"
	"time"

	"github.com/tmc/swiftui/preview"
)

func TestSelectEntryIndex(t *testing.T) {
	entry := func(fileID, name string, line int) *preview.Entry {
		return &preview.Entry{
			FileID: fileID,
			Name:   name,
			Line:   line,
		}
	}

	tests := []struct {
		name    string
		prev    []*preview.Entry
		prevSel int
		next    []*preview.Entry
		want    int
	}{
		{
			name: "exact match",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 30),
				entry("App/Views.swift", "Form", 60),
			},
			prevSel: 1,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 32),
				entry("App/Views.swift", "Form", 62),
			},
			want: 1,
		},
		{
			name: "rename match within line tolerance",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 30),
				entry("App/Views.swift", "Form", 60),
			},
			prevSel: 1,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Gradient Hero", 34),
				entry("App/Views.swift", "Form", 64),
			},
			want: 1,
		},
		{
			name: "rename match ignores closer unchanged entry",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 28),
				entry("App/Views.swift", "Hero", 30),
			},
			prevSel: 1,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 28),
				entry("App/Views.swift", "Gradient Hero", 35),
			},
			want: 1,
		},
		{
			name: "rename match with larger line shift and unchanged count",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 30),
			},
			prevSel: 1,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Gradient Hero", 60),
			},
			want: 1,
		},
		{
			name: "new block inserted above keeps selection",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 30),
				entry("App/Views.swift", "Form", 60),
			},
			prevSel: 2,
			next: []*preview.Entry{
				entry("App/Views.swift", "New Header", 5),
				entry("App/Views.swift", "Counter", 15),
				entry("App/Views.swift", "Hero", 35),
				entry("App/Views.swift", "Form", 65),
			},
			want: 3,
		},
		{
			name: "last block deleted clamps to end",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 15),
				entry("App/Views.swift", "Form", 20),
			},
			prevSel: 2,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 15),
			},
			want: 1,
		},
		{
			name: "middle block deleted clamps to same index",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 15),
				entry("App/Views.swift", "Form", 50),
			},
			prevSel: 1,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Form", 50),
			},
			want: 1,
		},
		{
			name: "empty next returns 0",
			prev: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
			},
			prevSel: 0,
			next:    nil,
			want:    0,
		},
		{
			name:    "no previous bundle clamps index",
			prev:    nil,
			prevSel: 5,
			next: []*preview.Entry{
				entry("App/Views.swift", "Counter", 10),
				entry("App/Views.swift", "Hero", 30),
			},
			want: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := selectEntryIndex(tc.prev, tc.prevSel, tc.next)
			if got != tc.want {
				t.Fatalf("selectEntryIndex() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestStampChanged(t *testing.T) {
	t0 := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	base := fileStamp{modTime: t0, size: 100, exists: true}

	if stampChanged(base, base) {
		t.Fatal("identical stamps reported changed")
	}
	if !stampChanged(fileStamp{}, base) {
		t.Fatal("newly appeared file should report changed")
	}
	if !stampChanged(base, fileStamp{modTime: t0, size: 101, exists: true}) {
		t.Fatal("size change with identical modTime should report changed")
	}
	if !stampChanged(base, fileStamp{modTime: t0.Add(time.Millisecond), size: 100, exists: true}) {
		t.Fatal("modTime change with identical size should report changed")
	}
}

func TestFormatReloadStatus(t *testing.T) {
	if got, want := formatReloadStatus(1, 420*time.Millisecond), "1 preview · 420ms"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := formatReloadStatus(3, 1840*time.Millisecond), "3 previews · 1.8s"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := formatHotReloadStatus(250*time.Millisecond), "Hot reload · 250ms · state kept"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got, want := formatHotReloadStatus(1500*time.Millisecond), "Hot reload · 1.5s · state kept"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParsePNGRenderer(t *testing.T) {
	tests := []struct {
		in      string
		want    pngRenderer
		wantErr bool
	}{
		{in: "", want: rendererHosting},
		{in: "hosting", want: rendererHosting},
		{in: " Hosting ", want: rendererHosting},
		{in: "imagerenderer", want: rendererImageRenderer},
		{in: "ImageRenderer", want: rendererImageRenderer},
		{in: "unknown", wantErr: true},
	}

	for _, tc := range tests {
		got, err := parsePNGRenderer(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("parsePNGRenderer(%q) = %q, want error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parsePNGRenderer(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parsePNGRenderer(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPNGExportConfigHostingOptions(t *testing.T) {
	fixed := (pngExportConfig{
		Renderer: rendererHosting,
		Width:    800,
		Height:   600,
		Scale:    2,
		Fit:      false,
		Dark:     true,
	}).hostingOptions()
	if fixed.Width != 800 || fixed.Height != 600 || fixed.Scale != 2 || fixed.Fit || !fixed.Dark {
		t.Fatalf("fixed hostingOptions() = %+v", fixed)
	}

	fitted := (pngExportConfig{
		Renderer: rendererHosting,
		Width:    800,
		Height:   600,
		Scale:    0,
		Fit:      true,
		Dark:     false,
	}).hostingOptions()
	if fitted.Width != 0 || fitted.Height != 0 || fitted.Scale != 2 || !fitted.Fit || fitted.Dark {
		t.Fatalf("fitted hostingOptions() = %+v", fitted)
	}
}
