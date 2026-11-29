//go:build darwin && arm64

package preview_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tmc/swiftui/preview"
)

func createTestSPMPackage(t *testing.T) (pkgRoot, modelPath, appPath, previewPath string) {
	t.Helper()
	pkgRoot = t.TempDir()

	const manifest = `// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "MyPkg",
    platforms: [.macOS(.v14)],
    targets: [
        .target(name: "MyLib")
    ]
)
`
	if err := os.WriteFile(filepath.Join(pkgRoot, "Package.swift"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	targetDir := filepath.Join(pkgRoot, "Sources", "MyLib")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}

	modelPath = filepath.Join(targetDir, "Model.swift")
	const modelSrc = `import SwiftUI

struct CardModel {
    let title: String
    let subtitle: String
}

struct ModelCardView: View {
    let model: CardModel
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(model.title).font(.headline)
            Text(model.subtitle).font(.subheadline)
        }
        .padding(12)
    }
}
`
	if err := os.WriteFile(modelPath, []byte(modelSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	// Include a @main entry file to verify DiscoverSPM excludes it so
	// -parse-as-library compilation never collides with @main.
	appPath = filepath.Join(targetDir, "AppEntry.swift")
	const appSrc = `import SwiftUI

@main
struct MyLibApp: App {
    var body: some Scene {
        WindowGroup {
            Text("App")
        }
    }
}
`
	if err := os.WriteFile(appPath, []byte(appSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	previewPath = filepath.Join(targetDir, "CardPreview.swift")
	const previewSrc = `import SwiftUI

#Preview("SPM Card") {
    ModelCardView(model: CardModel(title: "Zero Config", subtitle: "Discovered via SPM"))
}
`
	if err := os.WriteFile(previewPath, []byte(previewSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	// Simulate an existing .build/debug directory with module and dylib artifacts.
	buildDebug := filepath.Join(pkgRoot, ".build", "debug")
	if err := os.MkdirAll(buildDebug, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(buildDebug, "ExtraMod.swiftmodule"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(buildDebug, "libExtraMod.dylib"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	return pkgRoot, modelPath, appPath, previewPath
}

func TestDiscoverSPMAndAutoCompile(t *testing.T) {
	pkgRoot, modelPath, appPath, previewPath := createTestSPMPackage(t)

	ctx, err := preview.DiscoverSPM(previewPath)
	if err != nil {
		t.Fatalf("DiscoverSPM: %v", err)
	}
	if ctx == nil {
		t.Fatal("DiscoverSPM returned nil context")
	}
	if ctx.TargetName != "MyLib" {
		t.Errorf("TargetName = %q, want %q", ctx.TargetName, "MyLib")
	}
	if ctx.PackageRoot != pkgRoot {
		t.Errorf("PackageRoot = %q, want %q", ctx.PackageRoot, pkgRoot)
	}

	if len(ctx.SiblingSources) != 1 || ctx.SiblingSources[0] != modelPath {
		t.Fatalf("SiblingSources = %v, want [%s] (must exclude self and %s)", ctx.SiblingSources, modelPath, appPath)
	}

	wantBuildDebug := filepath.Join(pkgRoot, ".build", "debug")
	if len(ctx.IncludeDirs) != 1 || ctx.IncludeDirs[0] != wantBuildDebug {
		t.Errorf("IncludeDirs = %v, want [%s]", ctx.IncludeDirs, wantBuildDebug)
	}
	if len(ctx.LibDirs) != 1 || ctx.LibDirs[0] != wantBuildDebug {
		t.Errorf("LibDirs = %v, want [%s]", ctx.LibDirs, wantBuildDebug)
	}
	if len(ctx.RPaths) != 1 || ctx.RPaths[0] != wantBuildDebug {
		t.Errorf("RPaths = %v, want [%s]", ctx.RPaths, wantBuildDebug)
	}

	// Verify cached second call is fast (no subprocess invocation).
	t0 := time.Now()
	ctx2, err := preview.DiscoverSPM(previewPath)
	cachedDur := time.Since(t0)
	if err != nil {
		t.Fatalf("cached DiscoverSPM: %v", err)
	}
	if ctx2 == nil || ctx2.TargetName != "MyLib" {
		t.Fatalf("cached DiscoverSPM returned %+v", ctx2)
	}
	if cachedDur > 50*time.Millisecond {
		t.Errorf("cached DiscoverSPM took %v, expected < 50ms", cachedDur)
	}

	// Compile with AutoSPM: true and ZERO manual DepFiles.
	cacheDir := filepath.Join(t.TempDir(), "cache")
	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: cacheDir,
		AutoSPM:  true,
	}, previewPath)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(AutoSPM: true): %v", err)
	}
	entries := b.Entries()
	if len(entries) != 1 || entries[0].Name != "SPM Card" {
		t.Fatalf("entries = %v, want 1 entry named %q", entries, "SPM Card")
	}
}

func TestVirtualFilesCompileAndCache(t *testing.T) {
	_, _, _, previewPath := createTestSPMPackage(t)
	diskBefore, err := os.ReadFile(previewPath)
	if err != nil {
		t.Fatal(err)
	}

	cacheDir := filepath.Join(t.TempDir(), "cache")

	const virtualA = `import SwiftUI

#Preview("Virtual Variant A") {
    ModelCardView(model: CardModel(title: "Variant A", subtitle: "In Memory"))
}
`
	const virtualB = `import SwiftUI

#Preview("Virtual Variant B") {
    ModelCardView(model: CardModel(title: "Variant B", subtitle: "In Memory"))
}
`

	bA, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:     cacheDir,
		AutoSPM:      true,
		VirtualFiles: map[string]string{previewPath: virtualA},
	}, previewPath)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(virtualA): %v", err)
	}
	if len(bA.Entries()) != 1 || bA.Entries()[0].Name != "Virtual Variant A" {
		t.Fatalf("bA entries = %v, want Virtual Variant A", bA.Entries())
	}

	bB, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:     cacheDir,
		AutoSPM:      true,
		VirtualFiles: map[string]string{previewPath: virtualB},
	}, previewPath)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(virtualB): %v", err)
	}
	if len(bB.Entries()) != 1 || bB.Entries()[0].Name != "Virtual Variant B" {
		t.Fatalf("bB entries = %v, want Virtual Variant B", bB.Entries())
	}
	if bA.DylibPath == bB.DylibPath {
		t.Errorf("virtual A and B produced identical dylib path %q", bA.DylibPath)
	}

	// Verify the file on disk was never modified.
	diskAfter, err := os.ReadFile(previewPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(diskAfter) != string(diskBefore) {
		t.Fatalf("disk file %q was modified by VirtualFiles compile", previewPath)
	}
}

func TestCompileErrorParseDiagnosticsIntegration(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "BrokenChart.swift")
	const brokenSrc = `import SwiftUI

#Preview("Broken Chart") {
    Chart {
        BarMark(x: .value("A", 1), y: .value("B", 2))
    }
}
`
	if err := os.WriteFile(src, []byte(brokenSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(dir, "cache"),
	}, src)
	if err == nil {
		t.Fatal("expected compile error for missing import Charts, got nil")
	}

	diags := preview.ParseDiagnostics(err.Error())
	if len(diags) == 0 {
		t.Fatalf("ParseDiagnostics returned 0 diagnostics for:\n%v", err)
	}
	foundHint := false
	for _, d := range diags {
		if d.Severity == "error" && d.Line > 0 && strings.Contains(d.Hint, "import Charts") {
			foundHint = true
			break
		}
	}
	if !foundHint {
		t.Errorf("expected structured diagnostic with 'import Charts' hint, got: %+v", diags)
	}
}

func TestDiscoverSPMOutsidePackage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "Standalone.swift")
	if err := os.WriteFile(src, []byte("import SwiftUI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, err := preview.DiscoverSPM(src)
	if err != nil {
		t.Fatalf("DiscoverSPM outside package: %v", err)
	}
	if ctx != nil {
		t.Fatalf("expected nil SPMContext outside package, got %+v", ctx)
	}
}
