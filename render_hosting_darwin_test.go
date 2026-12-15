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
		{"out.png", ui.View{}, ui.RenderOptions{Settle: -time.Millisecond}, "settle"},
		{"out.png", ui.View{}, ui.RenderOptions{ColorSpace: "cmyk"}, "color space"},
		{"out.png", ui.View{}, ui.RenderOptions{CaptureMode: "bogus"}, "capture mode"},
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

func countChromaticPixels(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			r8, g8, b8 := int(r>>8), int(g>>8), int(bl>>8)
			hi := max(r8, max(g8, b8))
			lo := min(r8, min(g8, b8))
			if hi-lo >= 40 {
				n++
			}
		}
	}
	return n
}

func countNonBackgroundPixels(img image.Image) int {
	b := img.Bounds()
	bgR, bgG, bgB, bgA := img.At(b.Min.X, b.Min.Y).RGBA()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if r != bgR || g != bgG || bl != bgB || a != bgA {
				n++
			}
		}
	}
	return n
}

func meanRegionLuminance(img image.Image, x0, y0, x1, y1 int) float64 {
	var sum float64
	var count int
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			r8, g8, b8 := float64(r>>8), float64(g>>8), float64(bl>>8)
			sum += 0.2126*r8 + 0.7152*g8 + 0.0722*b8
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func hasLargeSolidBlackBar(img image.Image) bool {
	b := img.Bounds()
	w := b.Dx()
	minWidth := int(float64(w) * 0.4)
	consecutiveRows := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		run := 0
		bestRun := 0
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0 && (r>>8) < 12 && (g>>8) < 12 && (bl>>8) < 12 {
				run++
				if run > bestRun {
					bestRun = run
				}
			} else {
				run = 0
			}
		}
		if bestRun >= minWidth {
			consecutiveRows++
			if consecutiveRows >= 10 {
				return true
			}
		} else {
			consecutiveRows = 0
		}
	}
	return false
}

// TestRenderHostingKeyAppearance verifies C1: the offscreen window reports
// active/key appearance by default so .borderedProminent buttons and switches
// render with real accent tint colors instead of desaturated gray.
func TestRenderHostingKeyAppearance(t *testing.T) {
	dir := t.TempDir()
	activePath := filepath.Join(dir, "active.png")
	inactivePath := filepath.Join(dir, "inactive.png")

	runOnMain(t, func() error {
		on := ui.NewState(true)
		root := ui.VStack(
			ui.Button("Primary Action", func() {}).ButtonStyle(ui.ButtonStyleBorderedProminent),
			ui.Toggle("Active Switch", on.Binding()).ToggleStyle(ui.ToggleStyleSwitch),
		).Padding(16).FrameSize(260, 120)

		if _, err := ui.RenderHostingPNG(activePath, root, ui.RenderOptions{
			Width:  260,
			Height: 120,
			Scale:  2,
		}); err != nil {
			return err
		}
		if _, err := ui.RenderHostingPNG(inactivePath, root, ui.RenderOptions{
			Width:          260,
			Height:         120,
			Scale:          2,
			InactiveWindow: true,
		}); err != nil {
			return err
		}
		return nil
	})

	activeImg, _ := decodePNGFile(t, activePath)
	inactiveImg, _ := decodePNGFile(t, inactivePath)
	activeChromatic := countChromaticPixels(activeImg)
	inactiveChromatic := countChromaticPixels(inactiveImg)
	t.Logf("chromatic pixels: active=%d inactive=%d", activeChromatic, inactiveChromatic)
	if activeChromatic < 500 {
		t.Errorf("active key window produced only %d chromatic pixels (want >= 500); prominent button/switch may have drawn gray", activeChromatic)
	}
}

// TestRenderHostingNavigationSplitViewDark verifies C3: NavigationSplitView
// honors Dark: true across both sidebar and detail columns offscreen.
func TestRenderHostingNavigationSplitViewDark(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "split_dark.png")

	runOnMain(t, func() error {
		sidebar := ui.List(
			ui.Text("Inbox"),
			ui.Text("Archive"),
		)
		detail := ui.VStack(
			ui.Text("Detail Content").Bold(true),
		)
		root := ui.NavigationSplitView(sidebar, detail).FrameSize(480, 280)
		_, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Width:  480,
			Height: 280,
			Scale:  1,
			Dark:   true,
		})
		return err
	})

	img, _ := decodePNGFile(t, path)
	b := img.Bounds()
	midX := b.Min.X + b.Dx()/2
	sidebarLum := meanRegionLuminance(img, b.Min.X, b.Min.Y, midX, b.Max.Y)
	detailLum := meanRegionLuminance(img, midX, b.Min.Y, b.Max.X, b.Max.Y)
	t.Logf("NavigationSplitView dark mean luminance: sidebar=%.1f detail=%.1f", sidebarLum, detailLum)
	if sidebarLum > 110 {
		t.Errorf("sidebar mean luminance = %.1f, want <= 110 (dark appearance ignored)", sidebarLum)
	}
	if detailLum > 110 {
		t.Errorf("detail mean luminance = %.1f, want <= 110 (dark appearance ignored)", detailLum)
	}
}

// TestRenderHostingLazyVStackFit verifies C9: LazyVStack under Fit: true
// produces non-degenerate dimensions and non-blank content.
func TestRenderHostingLazyVStackFit(t *testing.T) {
	dir := t.TempDir()
	scrollPath := filepath.Join(dir, "lazy_scroll.png")
	standalonePath := filepath.Join(dir, "lazy_standalone.png")

	var scrollRes, standaloneRes ui.RenderResult
	runOnMain(t, func() error {
		scrollRoot := ui.ScrollView(
			ui.LazyVStack(
				ui.Text("Lazy Row 1").Padding(6),
				ui.Text("Lazy Row 2").Padding(6),
				ui.Text("Lazy Row 3").Padding(6),
				ui.Text("Lazy Row 4").Padding(6),
			),
		)
		var err error
		scrollRes, err = ui.RenderHostingPNG(scrollPath, scrollRoot, ui.RenderOptions{
			Fit:   true,
			Scale: 1,
		})
		if err != nil {
			return err
		}

		standaloneRoot := ui.LazyVStack(
			ui.Text("Alpha Item").Padding(6),
			ui.Text("Beta Item").Padding(6),
			ui.Text("Gamma Item").Padding(6),
		).Padding(12)
		standaloneRes, err = ui.RenderHostingPNG(standalonePath, standaloneRoot, ui.RenderOptions{
			Fit:   true,
			Scale: 1,
		})
		return err
	})

	t.Logf("LazyVStack+ScrollView fit=%gx%g, standalone fit=%gx%g", scrollRes.Width, scrollRes.Height, standaloneRes.Width, standaloneRes.Height)
	if scrollRes.Width <= 16 || scrollRes.Height <= 16 {
		t.Errorf("LazyVStack+ScrollView collapsed to %gx%g", scrollRes.Width, scrollRes.Height)
	}
	if standaloneRes.Width <= 16 || standaloneRes.Height <= 16 {
		t.Errorf("standalone LazyVStack collapsed to %gx%g", standaloneRes.Width, standaloneRes.Height)
	}

	scrollImg, _ := decodePNGFile(t, scrollPath)
	if n := countNonBackgroundPixels(scrollImg); n < 100 {
		t.Errorf("LazyVStack+ScrollView rendered blank (%d non-background pixels)", n)
	}
	standaloneImg, _ := decodePNGFile(t, standalonePath)
	if n := countNonBackgroundPixels(standaloneImg); n < 100 {
		t.Errorf("standalone LazyVStack rendered blank (%d non-background pixels)", n)
	}
}

// TestRenderHostingCaptureModes verifies C2/C8/C11: hosting, layer, and window
// capture modes on segmented Picker (including after a 1.5s wait) and List.
// Window-server capture ("window") composites vibrancy/selection materials
// cleanly without the black-bar artifacts produced by cacheDisplayInRect:.
func TestRenderHostingCaptureModes(t *testing.T) {
	dir := t.TempDir()
	modes := []string{"hosting", "layer", "window"}

	for _, mode := range modes {
		t.Run("picker_"+mode, func(t *testing.T) {
			path := filepath.Join(dir, "picker_"+mode+".png")
			var res ui.RenderResult
			runOnMain(t, func() error {
				sel := ui.NewState(0)
				root := ui.VStack(
					ui.Picker("Segment", sel.Binding(),
						ui.Text("First").Tag(0),
						ui.Text("Second").Tag(1),
						ui.Text("Third").Tag(2),
					).PickerStyle(ui.PickerStyleSegmented),
				).Padding(16).FrameSize(320, 80)

				var err error
				res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
					Width:       320,
					Height:      80,
					Scale:       1,
					CaptureMode: mode,
				})
				return err
			})
			img, _ := decodePNGFile(t, path)
			nonBg := countNonBackgroundPixels(img)
			blackBar := hasLargeSolidBlackBar(img)
			t.Logf("picker mode=%s size=%dx%d nonBg=%d blackBar=%v", mode, res.PixelWidth, res.PixelHeight, nonBg, blackBar)
			if nonBg < 100 {
				t.Errorf("picker mode=%s rendered blank (%d non-bg pixels)", mode, nonBg)
			}
			if mode == "window" && blackBar {
				t.Errorf("picker mode=window has large solid black bar")
			}
		})
	}

	t.Run("picker_long_wait_window", func(t *testing.T) {
		path := filepath.Join(dir, "picker_1500ms_window.png")
		runOnMain(t, func() error {
			sel := ui.NewState(0)
			root := ui.VStack(
				ui.Picker("Segment", sel.Binding(),
					ui.Text("First").Tag(0),
					ui.Text("Second").Tag(1),
					ui.Text("Third").Tag(2),
				).PickerStyle(ui.PickerStyleSegmented),
			).Padding(16).FrameSize(320, 80)

			_, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
				Width:       320,
				Height:      80,
				Scale:       1,
				Wait:        1500 * time.Millisecond,
				CaptureMode: "window",
			})
			return err
		})
		img, _ := decodePNGFile(t, path)
		if nonBg := countNonBackgroundPixels(img); nonBg < 100 {
			t.Errorf("segmented picker after 1.5s wait rendered blank (%d non-bg pixels)", nonBg)
		}
		if hasLargeSolidBlackBar(img) {
			t.Errorf("segmented picker after 1.5s wait in window mode rendered a solid black bar")
		}
	})

	t.Run("list_window", func(t *testing.T) {
		path := filepath.Join(dir, "list_window.png")
		runOnMain(t, func() error {
			root := ui.List(
				ui.Text("Selected Row"),
				ui.Text("Second Row"),
				ui.Text("Third Row"),
			).FrameSize(280, 140)
			_, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
				Width:       280,
				Height:      140,
				Scale:       1,
				CaptureMode: "window",
			})
			return err
		})
		img, _ := decodePNGFile(t, path)
		if nonBg := countNonBackgroundPixels(img); nonBg < 100 {
			t.Errorf("list in window mode rendered blank (%d non-bg pixels)", nonBg)
		}
		if hasLargeSolidBlackBar(img) {
			t.Errorf("list in window mode rendered a solid black bar")
		}
	})
}

// TestRenderHostingFramesActualOffset verifies C12: ActualOffset and
// RequestedOffset are populated and monotonic across RenderHostingFrames.
func TestRenderHostingFramesActualOffset(t *testing.T) {
	dir := t.TempDir()
	offsets := []time.Duration{
		0,
		80 * time.Millisecond,
		160 * time.Millisecond,
	}
	outPaths := []string{
		filepath.Join(dir, "f0.png"),
		filepath.Join(dir, "f1.png"),
		filepath.Join(dir, "f2.png"),
	}

	var results []ui.RenderResult
	runOnMain(t, func() error {
		root := ui.Text("Frame Timing").Padding(12).FrameSize(200, 80)
		var err error
		results, err = ui.RenderHostingFrames(root, ui.RenderOptions{
			Width:  200,
			Height: 80,
			Scale:  1,
		}, offsets, outPaths)
		return err
	})

	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	for i, r := range results {
		t.Logf("frame %d: requested=%v actual=%v", i, r.RequestedOffset, r.ActualOffset)
		if r.RequestedOffset != offsets[i] {
			t.Errorf("frame %d RequestedOffset = %v, want %v", i, r.RequestedOffset, offsets[i])
		}
		if r.ActualOffset <= 0 {
			t.Errorf("frame %d ActualOffset = %v, want > 0", i, r.ActualOffset)
		}
		if i > 0 && r.ActualOffset < results[i-1].ActualOffset {
			t.Errorf("frame %d ActualOffset (%v) < frame %d (%v)", i, r.ActualOffset, i-1, results[i-1].ActualOffset)
		}
	}
	if results[2].ActualOffset < 140*time.Millisecond {
		t.Errorf("frame 2 ActualOffset = %v, want >= 140ms", results[2].ActualOffset)
	}
}

// TestRenderHostingSettleAndDisableAnimations verifies C13: Settle converges
// on static views and DisableAnimations renders deterministically.
func TestRenderHostingSettleAndDisableAnimations(t *testing.T) {
	dir := t.TempDir()
	settlePath := filepath.Join(dir, "settle.png")
	noAnimPath := filepath.Join(dir, "noanim.png")

	var settleRes, noAnimRes ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("Deterministic Still").Bold(true),
			ui.Button("OK", func() {}),
		).Padding(16).FrameSize(240, 120)

		var err error
		settleRes, err = ui.RenderHostingPNG(settlePath, root, ui.RenderOptions{
			Width:  240,
			Height: 120,
			Scale:  1,
			Settle: 400 * time.Millisecond,
		})
		if err != nil {
			return err
		}

		noAnimRes, err = ui.RenderHostingPNG(noAnimPath, root, ui.RenderOptions{
			Width:             240,
			Height:            120,
			Scale:             1,
			DisableAnimations: true,
		})
		return err
	})

	if !settleRes.Settled {
		t.Errorf("expected static view with Settle=400ms to report Settled=true")
	}
	if noAnimRes.PixelWidth != 240 || noAnimRes.PixelHeight != 120 {
		t.Errorf("DisableAnimations pixel size = %dx%d, want 240x120", noAnimRes.PixelWidth, noAnimRes.PixelHeight)
	}
	img, _ := decodePNGFile(t, noAnimPath)
	if n := countNonBackgroundPixels(img); n < 100 {
		t.Errorf("DisableAnimations rendered blank (%d non-bg pixels)", n)
	}
}

// TestRenderHostingIncludeWindowChrome verifies C4: IncludeWindowChrome hosts
// the view in a titled NSWindow and captures the full window frame including
// titlebar/toolbar height.
func TestRenderHostingIncludeWindowChrome(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chrome.png")

	var res ui.RenderResult
	runOnMain(t, func() error {
		root := ui.VStack(
			ui.Text("Window Chrome Body").Bold(true),
		).
			FrameSize(360, 200).
			NavigationTitle("Chrome Title").
			ToolbarItem(ui.ToolbarItemPlacementPrimaryAction, ui.Button("Add", func() {}))

		var err error
		res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
			Width:               360,
			Height:              200,
			Scale:               1,
			IncludeWindowChrome: true,
		})
		return err
	})

	t.Logf("IncludeWindowChrome captured size=%gx%g (pixels=%dx%d)", res.Width, res.Height, res.PixelWidth, res.PixelHeight)
	if res.Height <= 200 {
		t.Errorf("IncludeWindowChrome height = %g, want > 200 (titlebar chrome height included)", res.Height)
	}
	img, _ := decodePNGFile(t, path)
	if n := countNonBackgroundPixels(img); n < 200 {
		t.Errorf("IncludeWindowChrome rendered blank (%d non-bg pixels)", n)
	}
}

// TestRenderHostingOffscreenFindings logs empirical behavior for C5 (.Sheet),
// C6 (TabView), and C7 (Capsule stroke) across hosting and window capture modes.
func TestRenderHostingOffscreenFindings(t *testing.T) {
	dir := t.TempDir()

	t.Run("C5_sheet", func(t *testing.T) {
		for _, mode := range []string{"hosting", "window"} {
			path := filepath.Join(dir, "sheet_"+mode+".png")
			var res ui.RenderResult
			runOnMain(t, func() error {
				presented := ui.NewState(true)
				root := ui.VStack(
					ui.Text("Presenter Base"),
				).FrameSize(320, 200).Sheet(presented.Binding(), ui.Text("Sheet Body").Padding(20))
				var err error
				res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
					Width:                320,
					Height:               200,
					Scale:                1,
					CaptureMode:          mode,
					IncludeViewHierarchy: true,
				})
				return err
			})
			img, _ := decodePNGFile(t, path)
			t.Logf("C5 sheet mode=%s nonBg=%d hierarchyLines=%d", mode, countNonBackgroundPixels(img), strings.Count(res.ViewHierarchy, "\n")+1)
		}
	})

	t.Run("C6_tabview", func(t *testing.T) {
		for _, mode := range []string{"hosting", "window"} {
			path := filepath.Join(dir, "tabview_"+mode+".png")
			var res ui.RenderResult
			runOnMain(t, func() error {
				root := ui.TabView(
					ui.Text("Tab One Body").TabItem("One", "1.circle"),
					ui.Text("Tab Two Body").TabItem("Two", "2.circle"),
				).FrameSize(340, 200)
				var err error
				res, err = ui.RenderHostingPNG(path, root, ui.RenderOptions{
					Width:                    340,
					Height:                   200,
					Scale:                    1,
					CaptureMode:              mode,
					IncludeAccessibilityTree: true,
				})
				return err
			})
			img, _ := decodePNGFile(t, path)
			t.Logf("C6 tabview mode=%s nonBg=%d hasOne=%v hasTwo=%v",
				mode, countNonBackgroundPixels(img),
				strings.Contains(res.AccessibilityTree, "One"),
				strings.Contains(res.AccessibilityTree, "Two"))
		}
	})

	t.Run("C7_capsule", func(t *testing.T) {
		for _, mode := range []string{"hosting", "window"} {
			path := filepath.Join(dir, "capsule_"+mode+".png")
			runOnMain(t, func() error {
				root := ui.Capsule().StrokeBorder(2).FrameSize(180, 44).Padding(16)
				_, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
					Width:       220,
					Height:      80,
					Scale:       2,
					CaptureMode: mode,
				})
				return err
			})
			img, _ := decodePNGFile(t, path)
			t.Logf("C7 capsule mode=%s nonBg=%d chromatic=%d", mode, countNonBackgroundPixels(img), countChromaticPixels(img))
		}
	})
}

func TestRenderHostingTransparentBackground(t *testing.T) {
	dir := t.TempDir()

	cases := []struct {
		name  string
		mode  string
		scale float64
		dark  bool
	}{
		{name: "hosting", mode: "hosting", scale: 2},
		{name: "window", mode: "window", scale: 2},
		{name: "layer", mode: "layer", scale: 2},
		{name: "hosting_dark", mode: "hosting", scale: 2, dark: true},
		{name: "window_dark", mode: "window", scale: 2, dark: true},
		{name: "window_resample_3x", mode: "window", scale: 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, "transparent_"+tc.name+".png")
			runOnMain(t, func() error {
				root := ui.Circle().
					ForegroundStyle(ui.ColorBlue).
					FrameSize(80, 80).
					Padding(20).
					FrameSize(120, 120)

				_, err := ui.RenderHostingPNG(path, root, ui.RenderOptions{
					Width:                 120,
					Height:                120,
					Scale:                 tc.scale,
					Dark:                  tc.dark,
					CaptureMode:           tc.mode,
					TransparentBackground: true,
				})
				return err
			})

			img, _ := decodePNGFile(t, path)
			b := img.Bounds()
			wantW := int(math.Round(120 * tc.scale))
			wantH := int(math.Round(120 * tc.scale))
			if b.Dx() != wantW || b.Dy() != wantH {
				t.Fatalf("%s bounds = %v, want %dx%d", tc.name, b, wantW, wantH)
			}

			corners := [][2]int{
				{b.Min.X, b.Min.Y},
				{b.Max.X - 1, b.Min.Y},
				{b.Min.X, b.Max.Y - 1},
				{b.Max.X - 1, b.Max.Y - 1},
			}
			for _, pt := range corners {
				r, g, bl, a := img.At(pt[0], pt[1]).RGBA()
				if a != 0 {
					t.Errorf("%s corner (%d,%d) RGBA=(%d,%d,%d,%d), want A==0",
						tc.name, pt[0], pt[1], r>>8, g>>8, bl>>8, a>>8)
				}
			}

			cx, cy := b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2
			cr, cg, cb, ca := img.At(cx, cy).RGBA()
			t.Logf("%s center (%d,%d) RGBA=(%d,%d,%d,%d)", tc.name, cx, cy, cr>>8, cg>>8, cb>>8, ca>>8)
			if ca == 0 {
				t.Errorf("%s center (%d,%d) has A==0, want A>0", tc.name, cx, cy)
			}
		})
	}
}
