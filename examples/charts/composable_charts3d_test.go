//go:build darwin && arm64

package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts3d"
)

func TestResolveLaunchFlags(t *testing.T) {
	tests := []struct {
		name string
		in   cliFlags
		want launchTarget
	}{
		{
			name: "default opens Highlights tab",
			in:   cliFlags{},
			want: launchTarget{mode: launchShell, initialTab: tabHighlights},
		},
		{
			name: "-highlights opens Highlights tab",
			in:   cliFlags{highlights: true},
			want: launchTarget{mode: launchShell, initialTab: tabHighlights},
		},
		{
			name: "-3d opens 3D tab",
			in:   cliFlags{show3D: true},
			want: launchTarget{mode: launchShell, initialTab: tab3D, is3D: true},
		},
		{
			name: "-3d takes precedence over -highlights",
			in:   cliFlags{show3D: true, highlights: true},
			want: launchTarget{mode: launchShell, initialTab: tab3D, is3D: true},
		},
		{
			name: "-composable opens Composable Sector Marks card",
			in:   cliFlags{composable: true},
			want: launchTarget{mode: launchCard, cardName: "composable"},
		},
		{
			name: "-regional opens Regional Error Hotspots card",
			in:   cliFlags{regional: true},
			want: launchTarget{mode: launchCard, cardName: "regional"},
		},
		{
			name: "-throughput opens Training Throughput card",
			in:   cliFlags{throughput: true},
			want: launchTarget{mode: launchCard, cardName: "throughput"},
		},
		{
			name: "-training opens Training Loss card",
			in:   cliFlags{training: true},
			want: launchTarget{mode: launchCard, cardName: "training"},
		},
		{
			name: "-render-3d renders 3D card",
			in:   cliFlags{render3D: "/tmp/3d.png"},
			want: launchTarget{mode: launchRenderPNG, cardName: "3d", renderPath: "/tmp/3d.png", is3D: true},
		},
		{
			name: "-render-composable renders composable card",
			in:   cliFlags{renderComposable: "/tmp/composable.png"},
			want: launchTarget{mode: launchRenderPNG, cardName: "composable", renderPath: "/tmp/composable.png"},
		},
		{
			name: "-render-sector uses standalone sector raster",
			in:   cliFlags{renderSector: "/tmp/sector.png"},
			want: launchTarget{mode: launchRenderPNG, cardName: "sector-raster", renderPath: "/tmp/sector.png"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveLaunch(tc.in)
			if got != tc.want {
				t.Fatalf("resolveLaunch(%+v) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestChart3DPoseAndProjectionPresets(t *testing.T) {
	if len(chart3DPosePresets) != 4 {
		t.Fatalf("len(chart3DPosePresets) = %d, want 4", len(chart3DPosePresets))
	}
	wantLabels := []string{"Isometric", "Top-Down", "Side", "Orbit"}
	for i, want := range wantLabels {
		preset := chart3DPosePresetForIndex(i)
		if preset.label != want {
			t.Errorf("preset[%d].label = %q, want %q", i, preset.label, want)
		}
		if preset.caption == "" {
			t.Errorf("preset[%d].caption is empty", i)
		}
	}
	if got := chart3DPoseForIndex(-1); got != chart3DPosePresets[0].pose {
		t.Errorf("out-of-range pose fallback = %+v, want %+v", got, chart3DPosePresets[0].pose)
	}
	if got := chart3DProjectionForIndex(0); got != charts3d.CameraProjectionPerspective {
		t.Errorf("projection(0) = %v, want Perspective", got)
	}
	if got := chart3DProjectionForIndex(1); got != charts3d.CameraProjectionOrthographic {
		t.Errorf("projection(1) = %v, want Orthographic", got)
	}
}

func TestComposableSectorRaster(t *testing.T) {
	card := composableSectorCard()
	path := filepath.Join(t.TempDir(), "composable-sector.png")
	if err := onChartsTestMain(func() error {
		return ui.RenderPNG(path, card.chart, card.width, card.height, 1)
	}); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := png.DecodeConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != int(card.width) || info.Height != int(card.height) {
		t.Fatalf("composable sector raster is %dx%d, want %gx%g", info.Width, info.Height, card.width, card.height)
	}
}

func TestChart3DHostMount(t *testing.T) {
	for _, tc := range []struct {
		name string
		card showcaseCard
	}{
		{"surface", lossSurface3DCard()},
		{"mixed", mixed3DCard()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := onChartsTestMain(func() error {
				view := tc.card.chart.FrameSize(tc.card.width, tc.card.height)
				host, err := ui.NewHost(func() ui.Viewable { return view })
				if err != nil {
					return err
				}
				defer host.Close()
				size, err := host.FittingSize()
				if err != nil {
					return err
				}
				if size.Width < tc.card.width || size.Height < tc.card.height {
					return fmt.Errorf("3D %s host fitting size = %v, want at least %gx%g", tc.name, size, tc.card.width, tc.card.height)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChart3DRaster(t *testing.T) {
	// SwiftUI ImageRenderer (ui.RenderPNG) cannot capture Metal-backed Chart3D
	// surfaces offscreen and writes a placeholder image at the requested size.
	// This test verifies the offscreen RenderPNG path still succeeds without
	// error; live Metal mounting is verified by TestChart3DHostMount.
	for _, tc := range []struct {
		name string
		card showcaseCard
	}{
		{"surface", lossSurface3DCard()},
		{"mixed", mixed3DCard()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.name+".png")
			if err := onChartsTestMain(func() error {
				return ui.RenderPNG(path, tc.card.chart, tc.card.width, tc.card.height, 1)
			}); err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			info, err := png.DecodeConfig(file)
			if err != nil {
				t.Fatal(err)
			}
			if info.Width != int(tc.card.width) || info.Height != int(tc.card.height) {
				t.Fatalf("3D %s raster is %dx%d, want %gx%g", tc.name, info.Width, info.Height, tc.card.width, tc.card.height)
			}
		})
	}
}
