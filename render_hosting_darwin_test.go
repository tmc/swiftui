//go:build darwin && arm64

package swiftui_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	ui "github.com/tmc/swiftui"
)

func decodePNGFile(t *testing.T, path string) (image.Image, []byte) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read png %s: %v", path, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode png %s: %v", path, err)
	}
	return img, raw
}

func TestRenderHostingControlsNoPlaceholders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "controls.png")

	runOnMain(t, func() error {
		app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
		countVisibleWindows := func() int {
			wins := app.Send(objc.RegisterName("windows"))
			n := objc.Send[int](wins, objc.RegisterName("count"))
			visible := 0
			for i := range n {
				w := wins.Send(objc.RegisterName("objectAtIndex:"), i)
				if objc.Send[bool](w, objc.RegisterName("isVisible")) {
					visible++
				}
			}
			return visible
		}
		visibleBefore := countVisibleWindows()

		toggleOn := ui.NewState(true)
		textVal := ui.NewState("Hello Hosting")
		sliderVal := ui.NewState(0.65)
		rows := make([]int, 12)

		root := ui.VStack(
			ui.Text("Native Controls").Bold(true),
			ui.Toggle("Enable Feature", toggleOn.Binding()),
			ui.TextField("Input", textVal.Binding()),
			ui.Slider("Level", sliderVal.Binding(), 0, 1),
			ui.ScrollView(
				ui.VStack(
					ui.ForEach(rows, func(i int) ui.Viewable {
						return ui.Textf("Scrollable Row %d", i).Padding(2)
					}),
				),
			).FrameSize(260, 120),
		).Padding(16).FrameSize(340, 320)

		res, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Width:      340,
			Height:     320,
			Scale:      2,
			Dark:       true,
			ColorSpace: "p3",
		})
		if err != nil {
			return err
		}
		if res.PixelWidth != 680 || res.PixelHeight != 640 {
			return fmt.Errorf("got pixel size %dx%d, want 680x640", res.PixelWidth, res.PixelHeight)
		}
		if res.ColorSpace != "display-p3" {
			return fmt.Errorf("got color space %q, want display-p3", res.ColorSpace)
		}
		if got := countVisibleWindows(); got != visibleBefore {
			return fmt.Errorf("RenderHostingPNG left visible window: %d -> %d", visibleBefore, got)
		}
		afterFirst := objc.Send[int](app.Send(objc.RegisterName("windows")), objc.RegisterName("count"))
		if _, err := ui.RenderHostingPNG(filepath.Join(dir, "controls2.png"), root, ui.RenderOptions{
			Width:  340,
			Height: 320,
			Scale:  1,
		}); err != nil {
			return err
		}
		afterSecond := objc.Send[int](app.Send(objc.RegisterName("windows")), objc.RegisterName("count"))
		if afterSecond > afterFirst {
			wins := app.Send(objc.RegisterName("windows"))
			var names []string
			for i := range afterSecond {
				w := wins.Send(objc.RegisterName("objectAtIndex:"), i)
				cls := w.Send(objc.RegisterName("className"))
				names = append(names, objc.Send[string](cls, objc.RegisterName("UTF8String")))
			}
			return fmt.Errorf("RenderHostingPNG leaked window across calls: %d -> %d (%v)", afterFirst, afterSecond, names)
		}
		return nil
	})

	img, _ := decodePNGFile(t, path)
	b := img.Bounds()
	if b.Dx() != 680 || b.Dy() != 640 {
		t.Fatalf("decoded bounds = %v, want 680x640", b)
	}

	// Count SwiftUI ImageRenderer placeholder-yellow pixels (approx RGB 255, 204, 0)
	// and non-background pixels to ensure controls actually rendered.
	bgR, bgG, bgB, bgA := img.At(b.Min.X, b.Min.Y).RGBA()
	placeholderYellow := 0
	nonBackground := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(bl>>8)
			if r8 >= 245 && g8 >= 190 && g8 <= 215 && b8 <= 20 && a > 0 {
				placeholderYellow++
			}
			if r != bgR || g != bgG || bl != bgB || a != bgA {
				nonBackground++
			}
		}
	}
	if placeholderYellow > 0 {
		t.Errorf("found %d placeholder-yellow pixels; expected native AppKit controls", placeholderYellow)
	}
	if nonBackground < 2000 {
		t.Errorf("only %d non-background pixels; expected rich control rendering", nonBackground)
	}
}

func TestRenderHostingFit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fit.png")

	var res ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("Auto-fit 320x180").Bold(true),
		).FrameSize(320, 180)

		var err error
		res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Fit:   true,
			Scale: 2,
		})
		return err
	})

	if math.Abs(res.Width-320) > 2 || math.Abs(res.Height-180) > 2 {
		t.Errorf("fit size = %gx%g, want ~320x180", res.Width, res.Height)
	}
	if res.PixelWidth != 640 || res.PixelHeight != 360 {
		t.Errorf("fit pixel size = %dx%d, want 640x360", res.PixelWidth, res.PixelHeight)
	}
	img, _ := decodePNGFile(t, path)
	if b := img.Bounds(); b.Dx() != 640 || b.Dy() != 360 {
		t.Errorf("decoded bounds = %v, want 640x360", b)
	}
}

func TestRenderHostingColorSpaceP3AndSRGB(t *testing.T) {
	dir := t.TempDir()
	p3Path := filepath.Join(dir, "p3.png")
	srgbPath := filepath.Join(dir, "srgb.png")

	runOnMain(t, func() error {
		root := ui.Text("Color Space Test").Padding(16).FrameSize(200, 100)

		resP3, err := ui.RenderHostingPNG(p3Path, root, ui.RenderOptions{
			Width:      200,
			Height:     100,
			Scale:      1,
			ColorSpace: "p3",
		})
		if err != nil {
			return err
		}
		if resP3.ColorSpace != "display-p3" {
			return fmt.Errorf("p3 ColorSpace = %q, want display-p3", resP3.ColorSpace)
		}

		resSRGB, err := ui.RenderHostingPNG(srgbPath, root, ui.RenderOptions{
			Width:      200,
			Height:     100,
			Scale:      1,
			ColorSpace: "srgb",
		})
		if err != nil {
			return err
		}
		if resSRGB.ColorSpace != "srgb" {
			return fmt.Errorf("srgb ColorSpace = %q, want srgb", resSRGB.ColorSpace)
		}
		return nil
	})

	_, p3Bytes := decodePNGFile(t, p3Path)
	if !bytes.Contains(p3Bytes, []byte("iCCP")) && !bytes.Contains(p3Bytes, []byte("Display P3")) {
		t.Errorf("P3 PNG does not contain iCCP or Display P3 chunk")
	}
	_, srgbBytes := decodePNGFile(t, srgbPath)
	if len(srgbBytes) == 0 {
		t.Errorf("sRGB PNG is empty")
	}
}

func TestRenderHostingFrames(t *testing.T) {
	dir := t.TempDir()
	outPaths := []string{
		filepath.Join(dir, "frame0.png"),
		filepath.Join(dir, "frame1.png"),
	}
	offsets := []time.Duration{
		50 * time.Millisecond,
		150 * time.Millisecond,
	}

	var results []ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("Frame Capture"),
		).FrameSize(240, 120)

		var err error
		results, err = ui.RenderHostingFrames(root, ui.RenderOptions{
			Width:  240,
			Height: 120,
			Scale:  2,
			Dark:   true,
		}, offsets, outPaths)
		return err
	})

	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	for i, path := range outPaths {
		if results[i].PixelWidth != 480 || results[i].PixelHeight != 240 {
			t.Errorf("frame %d pixel size = %dx%d, want 480x240", i, results[i].PixelWidth, results[i].PixelHeight)
		}
		img, _ := decodePNGFile(t, path)
		if b := img.Bounds(); b.Dx() != 480 || b.Dy() != 240 {
			t.Errorf("frame %d decoded bounds = %v, want 480x240", i, b)
		}
	}
}

func TestRenderHostingValidation(t *testing.T) {
	for _, tc := range []struct {
		path string
		root ui.Viewable
		opts ui.RenderOptions
		want string
	}{
		{"out.png", nil, ui.RenderOptions{}, "nil root view"},
		{"", ui.View{}, ui.RenderOptions{}, "empty path"},
		{"out.png", ui.View{}, ui.RenderOptions{Width: math.NaN()}, "finite"},
		{"out.png", ui.View{}, ui.RenderOptions{Scale: math.Inf(1)}, "scale"},
		{"out.png", ui.View{}, ui.RenderOptions{Wait: -time.Millisecond}, "wait"},
		{"out.png", ui.View{}, ui.RenderOptions{ColorSpace: "cmyk"}, "color space"},
	} {
		if _, err := ui.RenderHostingPNG(tc.path, tc.root, tc.opts); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("RenderHostingPNG(%q, %+v) = %v, want %q", tc.path, tc.opts, err, tc.want)
		}
	}

	if _, err := ui.RenderHostingFrames(ui.View{}, ui.RenderOptions{}, nil, nil); err == nil || !strings.Contains(err.Error(), "no frames") {
		t.Errorf("RenderHostingFrames(empty) = %v, want no frames error", err)
	}
	if _, err := ui.RenderHostingFrames(ui.View{}, ui.RenderOptions{}, []time.Duration{0}, []string{"a.png", "b.png"}); err == nil || !strings.Contains(err.Error(), "length") {
		t.Errorf("RenderHostingFrames(mismatch) = %v, want length error", err)
	}
}

func TestRenderHostingTrees(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trees.png")
	a11yModePath := filepath.Join(dir, "a11y_mode.png")
	framePaths := []string{
		filepath.Join(dir, "tree_frame0.png"),
		filepath.Join(dir, "tree_frame1.png"),
	}

	var res, a11yRes ui.RenderResult
	var frameResults []ui.RenderResult
	runOnMain(t, func() error {
		notify := ui.NewState(true)
		root := ui.VStack(
			ui.Text("Hello Accessibility").Bold(true),
			ui.Button("Save", func() {}),
			ui.Toggle("Notifications", notify.Binding()),
		).Padding(16).FrameSize(320, 200)

		var err error
		res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Width:                    320,
			Height:                   200,
			Scale:                    1,
			IncludeAccessibilityTree: true,
			IncludeViewHierarchy:     true,
		})
		if err != nil {
			return err
		}

		a11yRes, err = ui.RenderHostingPNG(a11yModePath, root, ui.RenderOptions{
			Width:             320,
			Height:            200,
			Scale:             1,
			AccessibilityMode: true,
		})
		if err != nil {
			return err
		}

		frameResults, err = ui.RenderHostingFrames(root, ui.RenderOptions{
			Width:                    320,
			Height:                   200,
			Scale:                    1,
			IncludeAccessibilityTree: true,
			IncludeViewHierarchy:     true,
		}, []time.Duration{30 * time.Millisecond, 60 * time.Millisecond}, framePaths)
		return err
	})

	t.Logf("AccessibilityTree:\n%s", res.AccessibilityTree)
	t.Logf("ViewHierarchy:\n%s", res.ViewHierarchy)

	if res.AccessibilityTree == "" {
		t.Fatalf("AccessibilityTree is empty")
	}
	for _, want := range []string{"Hello Accessibility", "Save", "Notifications", "AXStaticText", "AXButton"} {
		if !strings.Contains(res.AccessibilityTree, want) {
			t.Errorf("AccessibilityTree missing %q:\n%s", want, res.AccessibilityTree)
		}
	}
	if len(res.AccessibilityNodes) == 0 {
		t.Fatalf("AccessibilityNodes is empty")
	}
	var textY, buttonY, checkY float64
	var foundText, foundButton, foundCheck bool
	for _, n := range res.AccessibilityNodes {
		if n.X < 0 || n.Y < 0 || n.Width <= 0 || n.Height <= 0 {
			t.Errorf("invalid AccessibilityNode frame: %+v", n)
		}
		if n.Value == "Hello Accessibility" || n.Label == "Hello Accessibility" {
			textY, foundText = n.Y, true
		}
		if n.Role == "AXButton" && n.Label == "Save" {
			buttonY, foundButton = n.Y, true
		}
		if n.Label == "Notifications" {
			checkY, foundCheck = n.Y, true
		}
	}
	if !foundText || !foundButton || !foundCheck {
		t.Errorf("AccessibilityNodes missing expected elements (text=%v button=%v check=%v): %+v",
			foundText, foundButton, foundCheck, res.AccessibilityNodes)
	} else if !(textY < buttonY && buttonY < checkY) {
		t.Errorf("expected top-left Y ordering text(%.1f) < button(%.1f) < check(%.1f)", textY, buttonY, checkY)
	}
	if len(a11yRes.AccessibilityNodes) == 0 {
		t.Errorf("AccessibilityMode did not populate AccessibilityNodes")
	}

	if res.ViewHierarchy == "" {
		t.Fatalf("ViewHierarchy is empty")
	}
	if !strings.Contains(res.ViewHierarchy, "NSHostingView") {
		t.Errorf("ViewHierarchy missing NSHostingView:\n%s", res.ViewHierarchy)
	}
	if !strings.Contains(res.ViewHierarchy, "320×200") {
		t.Errorf("ViewHierarchy missing frame dimensions 320×200:\n%s", res.ViewHierarchy)
	}

	if a11yRes.AccessibilityTree == "" {
		t.Errorf("AccessibilityMode did not automatically populate AccessibilityTree")
	} else if !strings.Contains(a11yRes.AccessibilityTree, "Hello Accessibility") || !strings.Contains(a11yRes.AccessibilityTree, "Save") {
		t.Errorf("AccessibilityMode AccessibilityTree missing expected labels:\n%s", a11yRes.AccessibilityTree)
	}
	if a11yRes.ViewHierarchy != "" {
		t.Errorf("ViewHierarchy should be empty when IncludeViewHierarchy is false, got:\n%s", a11yRes.ViewHierarchy)
	}

	if len(frameResults) != 2 {
		t.Fatalf("got %d frame results, want 2", len(frameResults))
	}
	for i, fr := range frameResults {
		if fr.AccessibilityTree == "" {
			t.Errorf("frame %d AccessibilityTree is empty", i)
		}
		if len(fr.AccessibilityNodes) == 0 {
			t.Errorf("frame %d AccessibilityNodes is empty", i)
		}
		if !strings.Contains(fr.ViewHierarchy, "NSHostingView") {
			t.Errorf("frame %d ViewHierarchy missing NSHostingView:\n%s", i, fr.ViewHierarchy)
		}
	}
}

func TestRenderHostingPDF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "card.pdf")

	var res ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("Vector PDF Card").Bold(true),
			ui.Text("Crisp Quartz vector export from NSHostingView."),
			ui.Button("Action", func() {}),
		).Padding(16).FrameSize(320, 180)

		var err error
		res, err = ui.RenderHostingPDF(path, root, ui.RenderOptions{
			Width:  320,
			Height: 180,
			Scale:  2,
		})
		return err
	})

	if res.Width != 320 || res.Height != 180 {
		t.Errorf("pdf size = %gx%g, want 320x180", res.Width, res.Height)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read pdf %s: %v", path, err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-")) {
		t.Fatalf("pdf does not start with %%PDF- header (got %q)", raw[:min(16, len(raw))])
	}
	if len(raw) <= 1024 {
		t.Errorf("pdf size = %d bytes, want > 1024", len(raw))
	}
}

func TestRenderHostingActions(t *testing.T) {
	dir := t.TempDir()
	beforePath := filepath.Join(dir, "before.png")
	afterPath := filepath.Join(dir, "after.png")

	var results []ui.RenderResult
	runOnMain(t, func() error {
		count := ui.NewState(0)
		root := ui.DynamicView(count, func(n int) ui.Viewable {
			return ui.VStack(
				ui.Textf("Count: %d", n).Bold(true),
				ui.Button("Increment", func() {
					count.Set(count.Get() + 1)
				}),
			).Padding(16).FrameSize(260, 140)
		})

		var err error
		results, err = ui.RenderHostingActions(root, ui.RenderOptions{
			Width:                    260,
			Height:                   140,
			Scale:                    1,
			IncludeAccessibilityTree: true,
		}, []ui.PreviewAction{
			{Kind: "snapshot", OutPath: beforePath},
			{Kind: "click", Label: "Increment"},
			{Kind: "wait", Duration: 50 * time.Millisecond},
			{Kind: "snapshot", OutPath: afterPath},
		})
		return err
	})

	if len(results) != 2 {
		t.Fatalf("got %d snapshot results, want 2", len(results))
	}
	_, beforeBytes := decodePNGFile(t, beforePath)
	_, afterBytes := decodePNGFile(t, afterPath)
	if bytes.Equal(beforeBytes, afterBytes) {
		t.Errorf("before and after PNGs are identical; expected button click to update UI")
	}

	hasNodeText := func(nodes []ui.AccessibilityNode, want string) bool {
		for _, n := range nodes {
			if n.Value == want || n.Label == want || n.Title == want {
				return true
			}
		}
		return false
	}
	if !hasNodeText(results[0].AccessibilityNodes, "Count: 0") {
		t.Errorf("before snapshot AccessibilityNodes missing 'Count: 0': %+v", results[0].AccessibilityNodes)
	}
	if !hasNodeText(results[1].AccessibilityNodes, "Count: 1") {
		t.Errorf("after snapshot AccessibilityNodes missing 'Count: 1': %+v", results[1].AccessibilityNodes)
	}
}

func TestRenderHostingGraphProfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.png")

	var res ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("AttributeGraph Profiler").Bold(true),
			ui.Button("Ping", func() {}),
		).Padding(16).FrameSize(260, 140)

		var err error
		res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Width:        260,
			Height:       140,
			Scale:        1,
			ProfileGraph: true,
		})
		return err
	})

	if res.GraphProfile == nil {
		t.Fatalf("GraphProfile is nil")
	}
	t.Logf("GraphProfile: %+v", res.GraphProfile)
	if res.GraphProfile.Nodes <= 0 {
		t.Errorf("GraphProfile.Nodes = %d, want > 0 (warning=%q)", res.GraphProfile.Nodes, res.GraphProfile.Warning)
	}
}
