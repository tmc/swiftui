//go:build darwin && arm64

package preview_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/swiftui/preview"
)

func TestDisableHotPatchListTagRender(t *testing.T) {
	if testListTagErr != nil {
		t.Fatalf("CompileAndLoadWithOptions(DisableHotPatch: true): %v", testListTagErr)
	}
	entries := testListTagBundle.Entries()
	if len(entries) != 1 || entries[0].Name != "List Tag Repro" {
		t.Fatalf("entries = %+v, want 1 entry named List Tag Repro", entries)
	}
	if testListTagBundle.CanHotPatch(testListTagBundle) {
		t.Error("expected CanHotPatch == false when DisableHotPatch is true")
	}
	if testListTagPNGErr != nil {
		t.Fatalf("RenderHostingPNG(ListTagRepro): %v", testListTagPNGErr)
	}
	if fi, err := os.Stat(testListTagPNG); err != nil || fi.Size() == 0 {
		t.Fatalf("expected non-empty PNG at %q: err=%v", testListTagPNG, err)
	}
}

func TestIfDebugDiscovery(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "DebugPreview.swift")
	const code = `import SwiftUI

#if DEBUG
#Preview("Debug Only") {
    Text("Visible in DEBUG")
}
#endif
`
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}

	cacheDir := filepath.Join(dir, "cache")
	bDebug, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: cacheDir,
	}, src)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(default DEBUG): %v", err)
	}
	if entries := bDebug.Entries(); len(entries) != 1 || entries[0].Name != "Debug Only" {
		t.Fatalf("default entries = %+v, want 1 entry named Debug Only", entries)
	}

	bNoDebug, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: cacheDir,
		NoDebug:  true,
	}, src)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(NoDebug: true): %v", err)
	}
	if entries := bNoDebug.Entries(); len(entries) != 0 {
		t.Fatalf("NoDebug entries = %+v, want 0 entries", entries)
	}
}

func TestPreviewProviderAndEntryMetadata(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "LegacyAndTraits.swift")
	const code = `import SwiftUI

struct LegacyCard_Previews: PreviewProvider {
    static var previews: some View {
        Group {
            Text("First")
                .previewDisplayName("Legacy Fit")
                .previewLayout(.sizeThatFits)
            Text("Second")
                .previewDisplayName("Legacy Fixed Dark")
                .previewLayout(.fixed(width: 320, height: 200))
                .preferredColorScheme(.dark)
        }
    }
}

#Preview("Modern Fixed Light", traits: .fixedLayout(width: 400, height: 300)) {
    Text("Modern")
        .preferredColorScheme(.light)
}

#Preview("Modern Fit", traits: .sizeThatFitsLayout) {
    Text("Fit")
}
`
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}

	const wantStack = 16 << 20
	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:         filepath.Join(dir, "cache"),
		DisableHotPatch:  true,
		SuppressWarnings: true,
		StackSize:        wantStack,
	}, src)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions: %v", err)
	}

	entries := b.Entries()
	if len(entries) != 4 {
		t.Fatalf("got %d entries, want 4: %+v", len(entries), entries)
	}

	byName := make(map[string]*preview.Entry, len(entries))
	for _, e := range entries {
		byName[e.Name] = e
		if e.StackSize != wantStack {
			t.Errorf("entry %q StackSize = %d, want %d", e.Name, e.StackSize, wantStack)
		}
	}

	e0 := byName["Legacy Fit"]
	if e0 == nil || e0.Layout != "sizeThatFits" {
		t.Errorf("Legacy Fit = %+v, want Layout=sizeThatFits", e0)
	}
	e1 := byName["Legacy Fixed Dark"]
	if e1 == nil || e1.Layout != "fixed" || e1.FixedWidth != 320 || e1.FixedHeight != 200 || e1.PreferredColorScheme != "dark" {
		t.Errorf("Legacy Fixed Dark = %+v, want fixed 320x200 dark", e1)
	}
	e2 := byName["Modern Fixed Light"]
	if e2 == nil || e2.Layout != "fixed" || e2.FixedWidth != 400 || e2.FixedHeight != 300 || e2.PreferredColorScheme != "light" {
		t.Errorf("Modern Fixed Light = %+v, want fixed 400x300 light", e2)
	}
	e3 := byName["Modern Fit"]
	if e3 == nil || e3.Layout != "sizeThatFits" {
		t.Errorf("Modern Fit = %+v, want Layout=sizeThatFits", e3)
	}

	// Verify disk source was never mutated by PreviewProvider shimming.
	diskAfter, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if string(diskAfter) != code {
		t.Fatal("disk source file was mutated by PreviewProvider shim synthesis")
	}
}

func TestSPMMutualReferenceWholeTarget(t *testing.T) {
	pkgRoot := t.TempDir()
	const manifest = `// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "MutualPkg",
    platforms: [.macOS(.v14)],
    targets: [
        .target(name: "InspectorApp")
    ]
)
`
	if err := os.WriteFile(filepath.Join(pkgRoot, "Package.swift"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	sidebarDir := filepath.Join(pkgRoot, "Sources", "InspectorApp", "Views", "Sidebar")
	windowDir := filepath.Join(pkgRoot, "Sources", "InspectorApp", "Window")
	if err := os.MkdirAll(sidebarDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(windowDir, 0o755); err != nil {
		t.Fatal(err)
	}

	sidebarPath := filepath.Join(sidebarDir, "SidebarView.swift")
	const sidebarSrc = `import SwiftUI

struct SidebarView: View {
    let title: String
    var body: some View { Text(title) }
}

#Preview("Sidebar") {
    SidebarView(title: "Mutual Target")
}
`
	windowPath := filepath.Join(windowDir, "InspectorWindow.swift")
	const windowSrc = `import SwiftUI

struct InspectorWindow: View {
    var body: some View {
        SidebarView(title: "From Window")
    }
}
`
	if err := os.WriteFile(sidebarPath, []byte(sidebarSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(windowPath, []byte(windowSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, err := preview.DiscoverSPM(sidebarPath)
	if err != nil {
		t.Fatalf("DiscoverSPM: %v", err)
	}
	if ctx == nil || ctx.TargetName != "InspectorApp" || ctx.DeploymentTarget != "14.0" {
		t.Fatalf("DiscoverSPM = %+v, want TargetName=InspectorApp DeploymentTarget=14.0", ctx)
	}

	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:        filepath.Join(t.TempDir(), "cache"),
		AutoSPM:         true,
		DisableHotPatch: true,
	}, sidebarPath)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(AutoSPM mutual ref): %v", err)
	}
	entries := b.Entries()
	if len(entries) != 1 || entries[0].Name != "Sidebar" {
		t.Fatalf("entries = %+v, want 1 entry named Sidebar", entries)
	}
}
