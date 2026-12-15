//go:build darwin && arm64

package preview_test

import (
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/preview"
)

func init() { runtime.LockOSThread() }

const sampleSwift = `import SwiftUI

struct CounterCard: View {
    @State private var count = 3
    var body: some View {
        VStack(spacing: 12) {
            Text("Interactive Counter")
                .font(.headline)
            Text("Count: \(count)")
                .font(.system(.title, design: .rounded).bold())
            Button("Increment") { count += 1 }
        }
        .padding(20)
        .background(
            RoundedRectangle(cornerRadius: 16)
                .fill(Color.blue.opacity(0.18))
        )
    }
}

#Preview("Counter Card") {
    CounterCard()
}

#Preview("Gradient Badge") {
    HStack(spacing: 10) {
        Image(systemName: "sparkles")
            .foregroundStyle(.yellow)
        Text("Pure Go Preview")
            .font(.title3.bold())
            .foregroundStyle(.white)
    }
    .padding(.horizontal, 18)
    .padding(.vertical, 12)
    .background(
        LinearGradient(colors: [.indigo, .purple], startPoint: .leading, endPoint: .trailing),
        in: RoundedRectangle(cornerRadius: 14)
    )
    .padding(12)
}
`

const listTagReproSwift = `import SwiftUI

struct Row: View {
    var t: String
    var body: some View { Text(t) }
}

struct ReproListView: View {
    @State private var sel: String? = "a"
    let xs = ["a", "b", "c"]
    var body: some View {
        List(selection: $sel) {
            ForEach(xs, id: \.self) { Row(t: $0).tag($0) }
        }
        .frame(width: 240, height: 180)
    }
}

#Preview("List Tag Repro") {
    ReproListView()
}
`

var (
	testBundle        *preview.Bundle
	testLoadErr       error
	testPNG           string
	testPNGErr        error
	testListTagBundle *preview.Bundle
	testListTagErr    error
	testListTagPNG    string
	testListTagPNGErr error
	testMetalBundle   *preview.Bundle
	testMetalErr      error
	testMetalPNG      string
	testMetalPNGErr   error
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "swiftui-preview-test")
	if err != nil {
		panic(err)
	}
	src := filepath.Join(dir, "Sample.swift")
	if err := os.WriteFile(src, []byte(sampleSwift), 0o644); err != nil {
		panic(err)
	}
	testBundle, testLoadErr = preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(dir, "cache"),
	}, src)
	if testLoadErr == nil && len(testBundle.Entries()) >= 2 {
		testPNG = filepath.Join(dir, "badge.png")
		testPNGErr = swiftui.RenderPNG(testPNG, testBundle.Entries()[1].View(), 320, 120, 2)
	}

	// Render the B1 List(selection:) + ForEach custom View .tag repro on the
	// main thread with NSHostingView (which exercises TableViewListCore_Mac2).
	listSrc := filepath.Join(dir, "ListTagRepro.swift")
	if err := os.WriteFile(listSrc, []byte(listTagReproSwift), 0o644); err != nil {
		panic(err)
	}
	testListTagBundle, testListTagErr = preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:        filepath.Join(dir, "cache"),
		DisableHotPatch: true,
	}, listSrc)
	if testListTagErr == nil && len(testListTagBundle.Entries()) >= 1 {
		testListTagPNG = filepath.Join(dir, "list-tag.png")
		_, testListTagPNGErr = swiftui.RenderHostingPNG(testListTagPNG, testListTagBundle.Entries()[0].View(), swiftui.RenderOptions{
			Width:  240,
			Height: 180,
			Scale:  1,
		})
	}

	// Compile and render a Metal ShaderLibrary preview on the main thread.
	metalSrc := filepath.Join(dir, "Effects.metal")
	metalSwiftSrc := filepath.Join(dir, "MetalPreview.swift")
	if err := os.WriteFile(metalSrc, []byte(sampleMetalShader), 0o644); err != nil {
		panic(err)
	}
	if err := os.WriteFile(metalSwiftSrc, []byte(sampleMetalSwift), 0o644); err != nil {
		panic(err)
	}
	testMetalBundle, testMetalErr = preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir:   filepath.Join(dir, "cache"),
		MetalFiles: []string{metalSrc},
	}, metalSwiftSrc)
	if testMetalErr == nil && len(testMetalBundle.Entries()) >= 1 {
		testMetalPNG = filepath.Join(dir, "metal-shader.png")
		testMetalPNGErr = swiftui.RenderPNG(testMetalPNG, testMetalBundle.Entries()[0].View(), 120, 120, 1)
	}

	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestDiscoverAndRenderPreviews(t *testing.T) {
	if testLoadErr != nil {
		t.Fatalf("CompileAndLoad: %v", testLoadErr)
	}
	entries := testBundle.Entries()
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Name != "Counter Card" {
		t.Errorf("entries[0].Name = %q, want %q", entries[0].Name, "Counter Card")
	}
	if entries[1].Name != "Gradient Badge" {
		t.Errorf("entries[1].Name = %q, want %q", entries[1].Name, "Gradient Badge")
	}
	if testPNGErr != nil {
		t.Fatalf("RenderPNG: %v", testPNGErr)
	}
	f, err := os.Open(testPNG)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 640 || b.Dy() != 240 {
		t.Fatalf("got %dx%d, want 640x240", b.Dx(), b.Dy())
	}
	var nonEmpty int
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				nonEmpty++
			}
		}
	}
	if nonEmpty < 500 {
		t.Fatalf("rendered preview looks empty: only %d non-transparent sampled pixels", nonEmpty)
	}
}

func TestMultiFileCompileAndLoad(t *testing.T) {
	dir := t.TempDir()
	modelFile := filepath.Join(dir, "Greeting.swift")
	previewFile := filepath.Join(dir, "GreetingPreview.swift")

	const modelSrc = `import SwiftUI

struct GreetingCard: View {
    let text: String
    var body: some View {
        Text(text).font(.headline).padding()
    }
}
`
	const previewSrc = `import SwiftUI

#Preview("Multi-File Greeting") {
    GreetingCard(text: "Hello from two files")
}
`
	if err := os.WriteFile(modelFile, []byte(modelSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(previewFile, []byte(previewSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(dir, "cache"),
	}, modelFile, previewFile)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions multi-file: %v", err)
	}
	entries := b.Entries()
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	if entries[0].Name != "Multi-File Greeting" {
		t.Errorf("entries[0].Name = %q, want %q", entries[0].Name, "Multi-File Greeting")
	}
}

func TestHotPatchCompatibilityAndApply(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	src := filepath.Join(dir, "HotPatch.swift")

	const v1Src = `import SwiftUI

struct HotCounter: View {
    @State private var count = 4
    var body: some View {
        VStack {
            Text("V1: \(count)")
        }
    }
}

#Preview("Hot Counter") {
    HotCounter()
}
`
	const v2BodyEditSrc = `import SwiftUI

struct HotCounter: View {
    @State private var count = 4
    var body: some View {
        HStack {
            Image(systemName: "flame")
            Text("V2: \(count)")
            Text("Extra")
        }
    }
}

#Preview("Hot Counter") {
    HotCounter()
}
`
	const v3StateAddedSrc = `import SwiftUI

struct HotCounter: View {
    @State private var count = 4
    @State private var extra = "changed"
    var body: some View {
        VStack {
            Text("V3: \(count) \(extra)")
        }
    }
}

#Preview("Hot Counter") {
    HotCounter()
}
`
	const v4RenamedSrc = `import SwiftUI

struct HotCounter: View {
    @State private var count = 4
    var body: some View {
        VStack {
            Text("V4: \(count)")
        }
    }
}

#Preview("Renamed Counter") {
    HotCounter()
}
`

	writeAndLoad := func(content, modName, salt string) *preview.Bundle {
		t.Helper()
		if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
			CacheDir:   cacheDir,
			ModuleName: modName,
			Salt:       salt,
		}, src)
		if err != nil {
			t.Fatalf("CompileAndLoad(%s): %v", salt, err)
		}
		return b
	}

	b1 := writeAndLoad(v1Src, "", "r1")
	if b1.ModuleName == "" {
		t.Fatal("expected non-empty ModuleName on b1")
	}

	b2 := writeAndLoad(v2BodyEditSrc, b1.ModuleName, "r2")
	if !b1.CanHotPatch(b2) {
		t.Fatal("expected CanHotPatch(b2) == true for structural body-only edit")
	}
	n, err := b1.ApplyHotPatch(b2)
	if err != nil {
		t.Fatalf("ApplyHotPatch(b2): %v", err)
	}
	if n == 0 {
		t.Fatal("ApplyHotPatch(b2) patched 0 symbols, want > 0")
	}
	t.Logf("ApplyHotPatch patched %d TX slots", n)

	b3 := writeAndLoad(v3StateAddedSrc, b1.ModuleName, "r3")
	if b1.CanHotPatch(b3) {
		t.Fatal("expected CanHotPatch(b3) == false when a new @State property is added")
	}

	b4 := writeAndLoad(v4RenamedSrc, b1.ModuleName, "r4")
	if b1.CanHotPatch(b4) {
		t.Fatal("expected CanHotPatch(b4) == false when #Preview is renamed")
	}

	// Verify ApplyHotPatch updated b1's line number when v2 shifted #Preview down.
	if gotLine, wantLine := b1.Entries()[0].Line, b2.Entries()[0].Line; gotLine != wantLine {
		t.Fatalf("after ApplyHotPatch(b2), b1 line = %d, want %d", gotLine, wantLine)
	}

	// Verify edits inside the #Preview closure itself force a full reload.
	const v5PreviewBodyEditSrc = `import SwiftUI

struct HotCounter: View {
    @State private var count = 4
    var body: some View {
        VStack {
            Text("V1: \(count)")
        }
    }
}

#Preview("Hot Counter") {
    HotCounter()
        .frame(width: 640, height: 420)
}
`
	b5 := writeAndLoad(v5PreviewBodyEditSrc, b1.ModuleName, "r5")
	if b1.CanHotPatch(b5) {
		t.Fatal("expected CanHotPatch(b5) == false when #Preview closure body changes")
	}
}
