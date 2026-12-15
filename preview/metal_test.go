//go:build darwin && arm64

package preview_test

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/swiftui/preview"
)

const sampleMetalShader = `#include <metal_stdlib>
#include <SwiftUI/SwiftUI_Metal.h>
using namespace metal;

[[ stitchable ]] half4 tintRed(float2 position, half4 color, float strength) {
    return mix(color, half4(1.0h, 0.0h, 0.0h, color.a), half(strength));
}

[[ stitchable ]] half4 invertLayer(float2 position, SwiftUI::Layer layer) {
    half4 c = layer.sample(position);
    return half4(1.0h - c.r, 1.0h - c.g, 1.0h - c.b, c.a);
}

[[ stitchable ]] float2 waveDistort(float2 position, float amplitude) {
    return float2(position.x + sin(position.y * 0.1) * amplitude, position.y);
}
`

const sampleMetalSwift = `import Foundation
import Metal
import SwiftUI

struct ShaderCard: View {
    var body: some View {
        Rectangle()
            .fill(Color.blue)
            .frame(width: 120, height: 120)
            .colorEffect(ShaderLibrary.tintRed(.float(1.0)))
    }
}

struct AllShaderEffectsView: View {
    var body: some View {
        VStack(spacing: 8) {
            Rectangle()
                .fill(Color.blue)
                .frame(width: 60, height: 60)
                .colorEffect(ShaderLibrary.tintRed(.float(1.0)))
            Rectangle()
                .fill(Color.green)
                .frame(width: 60, height: 60)
                .layerEffect(ShaderLibrary.default.invertLayer(), maxSampleOffset: .zero)
            Rectangle()
                .fill(Color.orange)
                .frame(width: 60, height: 60)
                .distortionEffect(ShaderLibrary.waveDistort(.float(4.0)), maxSampleOffset: CGSize(width: 8, height: 8))
            Text(mtlFunctionSummary())
        }
    }

    private func mtlFunctionSummary() -> String {
        guard let path = ProcessInfo.processInfo.environment["SWIFTPREVIEW_METALLIB"],
              !path.isEmpty,
              let dev = MTLCreateSystemDefaultDevice(),
              let lib = try? dev.makeLibrary(URL: URL(fileURLWithPath: path)) else {
            return "missing"
        }
        return lib.functionNames.sorted().joined(separator: ",")
    }
}

#Preview("Metal Color Effect") {
    ShaderCard()
}

#Preview("Metal All Effects") {
    AllShaderEffectsView()
}
`

func TestMetalShaderLibraryRender(t *testing.T) {
	if testMetalErr != nil {
		t.Fatalf("CompileAndLoadWithOptions(MetalFiles): %v", testMetalErr)
	}
	mlPath := testMetalBundle.MetallibPath()
	if mlPath == "" {
		t.Fatal("expected non-empty MetallibPath on bundle compiled with MetalFiles")
	}
	if filepath.Base(mlPath) != "default.metallib" {
		t.Errorf("MetallibPath basename = %q, want %q", filepath.Base(mlPath), "default.metallib")
	}
	fi, err := os.Stat(mlPath)
	if err != nil || fi.Size() == 0 {
		t.Fatalf("expected non-empty metallib at %q: err=%v", mlPath, err)
	}
	if got := os.Getenv("SWIFTPREVIEW_METALLIB"); got != mlPath {
		t.Errorf("SWIFTPREVIEW_METALLIB = %q, want %q", got, mlPath)
	}

	entries := testMetalBundle.Entries()
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Name != "Metal Color Effect" {
		t.Errorf("entries[0].Name = %q, want %q", entries[0].Name, "Metal Color Effect")
	}
	if entries[1].Name != "Metal All Effects" {
		t.Errorf("entries[1].Name = %q, want %q", entries[1].Name, "Metal All Effects")
	}

	if testMetalPNGErr != nil {
		t.Fatalf("RenderPNG(Metal Color Effect): %v", testMetalPNGErr)
	}
	f, err := os.Open(testMetalPNG)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	// The preview fills a 120x120 Rectangle with Color.blue and applies
	// tintRed(strength: 1.0). Sample the center pixel to verify the compiled
	// Metal shader actually executed on the GPU and turned blue into red.
	b := img.Bounds()
	r, g, bl, a := img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2).RGBA()
	if a == 0 {
		t.Fatalf("center pixel is transparent (rgba=%d,%d,%d,%d)", r, g, bl, a)
	}
	if r < 0xc000 || bl > 0x4000 {
		t.Fatalf("expected tintRed shader to turn blue rectangle red at center, got rgba=(%#x,%#x,%#x,%#x)", r, g, bl, a)
	}
}

func TestMetalCacheReuseAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	metalPath := filepath.Join(dir, "Tint.metal")
	swiftPath := filepath.Join(dir, "TintPreview.swift")

	const metalV1 = `#include <metal_stdlib>
using namespace metal;
[[ stitchable ]] half4 tintColor(float2 pos, half4 color) {
    return half4(1.0h, 0.0h, 0.0h, color.a);
}
`
	const metalV2 = `#include <metal_stdlib>
using namespace metal;
[[ stitchable ]] half4 tintColor(float2 pos, half4 color) {
    return half4(0.0h, 1.0h, 0.0h, color.a);
}
`
	const swiftV1 = `import SwiftUI
#Preview("Tint V1") {
    Rectangle().colorEffect(ShaderLibrary.tintColor())
}
`
	const swiftV2 = `import SwiftUI
#Preview("Tint V2") {
    Rectangle().colorEffect(ShaderLibrary.tintColor())
}
`
	if err := os.WriteFile(metalPath, []byte(metalV1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(swiftPath, []byte(swiftV1), 0o644); err != nil {
		t.Fatal(err)
	}

	b1, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:   cacheDir,
		MetalFiles: []string{metalPath},
	}, swiftPath)
	if err != nil {
		t.Fatalf("compile v1: %v", err)
	}
	ml1 := b1.MetallibPath()
	if ml1 == "" {
		t.Fatal("b1.MetallibPath() is empty")
	}
	fi1, err := os.Stat(ml1)
	if err != nil {
		t.Fatalf("stat %q: %v", ml1, err)
	}

	// Edit only the Swift file: metallib should be reused untouched from cache.
	if err := os.WriteFile(swiftPath, []byte(swiftV2), 0o644); err != nil {
		t.Fatal(err)
	}
	b2, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:   cacheDir,
		MetalFiles: []string{metalPath},
	}, swiftPath)
	if err != nil {
		t.Fatalf("compile v2: %v", err)
	}
	if b2.MetallibPath() != ml1 {
		t.Fatalf("expected cached metallib reuse across Swift-only edit: got %q, want %q", b2.MetallibPath(), ml1)
	}
	fi2, err := os.Stat(ml1)
	if err != nil {
		t.Fatalf("stat %q after v2: %v", ml1, err)
	}
	if !fi2.ModTime().Equal(fi1.ModTime()) {
		t.Errorf("metallib mtime changed on Swift-only edit: %v -> %v", fi1.ModTime(), fi2.ModTime())
	}

	// Edit the Metal file via VirtualFiles: metallib hash and path must change.
	b3, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:     cacheDir,
		MetalFiles:   []string{metalPath},
		VirtualFiles: map[string]string{metalPath: metalV2},
	}, swiftPath)
	if err != nil {
		t.Fatalf("compile v3 (virtual metal): %v", err)
	}
	if b3.MetallibPath() == "" || b3.MetallibPath() == ml1 {
		t.Fatalf("expected new metallib path after .metal change, got %q (same as %q)", b3.MetallibPath(), ml1)
	}
}

func TestMetalAutoSPMDiscovery(t *testing.T) {
	pkgRoot := t.TempDir()
	const manifest = `// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "MetalPkg",
    platforms: [.macOS(.v14)],
    targets: [
        .target(name: "ShaderLib")
    ]
)
`
	if err := os.WriteFile(filepath.Join(pkgRoot, "Package.swift"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	targetDir := filepath.Join(pkgRoot, "Sources", "ShaderLib")
	shadersDir := filepath.Join(targetDir, "Shaders")
	if err := os.MkdirAll(shadersDir, 0o755); err != nil {
		t.Fatal(err)
	}

	metalPath := filepath.Join(shadersDir, "Glow.metal")
	if err := os.WriteFile(metalPath, []byte(sampleMetalShader), 0o644); err != nil {
		t.Fatal(err)
	}

	viewPath := filepath.Join(targetDir, "GlowView.swift")
	const viewSrc = `import SwiftUI

struct GlowView: View {
    var body: some View {
        Circle()
            .fill(Color.cyan)
            .frame(width: 80, height: 80)
            .colorEffect(ShaderLibrary.tintRed(.float(0.5)))
    }
}
`
	if err := os.WriteFile(viewPath, []byte(viewSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	previewPath := filepath.Join(targetDir, "GlowPreview.swift")
	const previewSrc = `import SwiftUI

#Preview("SPM Metal Glow") {
    GlowView()
}
`
	if err := os.WriteFile(previewPath, []byte(previewSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, err := preview.DiscoverSPM(previewPath)
	if err != nil {
		t.Fatalf("DiscoverSPM: %v", err)
	}
	if ctx == nil {
		t.Fatal("DiscoverSPM returned nil")
	}
	if len(ctx.MetalFiles) != 1 || ctx.MetalFiles[0] != metalPath {
		t.Fatalf("ctx.MetalFiles = %v, want [%s]", ctx.MetalFiles, metalPath)
	}

	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(t.TempDir(), "cache"),
		AutoSPM:  true,
	}, previewPath)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(AutoSPM: true): %v", err)
	}
	if b.MetallibPath() == "" {
		t.Fatal("expected non-empty MetallibPath from AutoSPM discovery")
	}
	entries := b.Entries()
	if len(entries) != 1 || entries[0].Name != "SPM Metal Glow" {
		t.Fatalf("entries = %+v, want 1 entry named SPM Metal Glow", entries)
	}
}

func TestDiscoverMetalFiles(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "A.metal")
	b := filepath.Join(dir, "sub", "B.metal")
	hidden := filepath.Join(dir, ".build", "Ignored.metal")
	swift := filepath.Join(dir, "NotMetal.swift")

	for _, p := range []string{a, b, hidden, swift} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("// test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := preview.DiscoverMetalFiles(dir)
	if err != nil {
		t.Fatalf("DiscoverMetalFiles: %v", err)
	}
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("DiscoverMetalFiles = %v, want [%s %s]", got, a, b)
	}
}

func TestMetalCompileError(t *testing.T) {
	dir := t.TempDir()
	metalPath := filepath.Join(dir, "Broken.metal")
	swiftPath := filepath.Join(dir, "Preview.swift")
	if err := os.WriteFile(metalPath, []byte("this is not valid metal syntax !!!\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(swiftPath, []byte("import SwiftUI\n#Preview { Text(\"Hi\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:   filepath.Join(dir, "cache"),
		MetalFiles: []string{metalPath},
	}, swiftPath)
	if err == nil {
		t.Fatal("expected error for invalid .metal source, got nil")
	}
	if !strings.Contains(err.Error(), "metal failed") {
		t.Errorf("error = %q, want substring %q", err.Error(), "metal failed")
	}
}
