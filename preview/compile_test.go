//go:build darwin && arm64

package preview_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tmc/swiftui/preview"
)

func writeDepFixture(t *testing.T, dir string, count int) []string {
	t.Helper()
	deps := make([]string, count)
	for i := range count {
		p := filepath.Join(dir, fmt.Sprintf("DepTokens%d.swift", i))
		var sb strings.Builder
		sb.WriteString("import SwiftUI\n\n")
		// Internal types (no public, no separate module import needed).
		fmt.Fprintf(&sb, "enum Palette%d {\n", i)
		fmt.Fprintf(&sb, "    static let accent = Color(red: 0.%d5, green: 0.45, blue: 0.85)\n", i+1)
		fmt.Fprintf(&sb, "    static let label = \"Token-%d\"\n", i)
		sb.WriteString("}\n\n")
		for j := range 12 {
			fmt.Fprintf(&sb, `struct DepCard%d_%d: View {
    let heading: String
    let badge: Int
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(heading).font(.headline).foregroundStyle(Palette%d.accent)
            HStack(spacing: 6) {
                Image(systemName: "sparkles").foregroundStyle(.yellow)
                Text("\(Palette%d.label) #\(badge)").font(.subheadline)
            }
        }
        .padding(10)
        .background(RoundedRectangle(cornerRadius: 10).fill(Palette%d.accent.opacity(0.14)))
    }
}
`, i, j, i, i, i)
		}
		if err := os.WriteFile(p, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		deps[i] = p
	}
	return deps
}

func TestIncrementalDepFilesCompile(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "cache")
	deps := writeDepFixture(t, dir, 5)

	previewFile := filepath.Join(dir, "CardPreview.swift")
	v1 := `import SwiftUI

#Preview("Token Card V1") {
    VStack(spacing: 8) {
        DepCard0_0(heading: "Alpha V1", badge: 1)
        DepCard2_3(heading: "Beta V1", badge: 2)
        DepCard4_11(heading: "Gamma V1", badge: 3)
    }
    .padding(12)
}
`
	if err := os.WriteFile(previewFile, []byte(v1), 0o644); err != nil {
		t.Fatal(err)
	}

	t0 := time.Now()
	b1, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: cacheDir,
		DepFiles: deps,
	}, previewFile)
	coldDur := time.Since(t0)
	if err != nil {
		t.Fatalf("cold CompileAndLoadWithOptions(DepFiles): %v", err)
	}
	if len(b1.Entries()) != 1 || b1.Entries()[0].Name != "Token Card V1" {
		t.Fatalf("cold entries = %v, want 1 entry named %q", b1.Entries(), "Token Card V1")
	}

	// Verify cached .o files exist for all 5 DepFiles and capture their mtimes.
	objMatches, err := filepath.Glob(filepath.Join(cacheDir, "obj", "*", "d*.o"))
	if err != nil {
		t.Fatal(err)
	}
	if len(objMatches) != len(deps) {
		t.Fatalf("got %d cached dep .o files, want %d", len(objMatches), len(deps))
	}
	mtimesBefore := make(map[string]time.Time, len(objMatches))
	for _, p := range objMatches {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		mtimesBefore[p] = fi.ModTime()
	}

	// Edit ONLY the primary preview file and recompile.
	v2 := `import SwiftUI

#Preview("Token Card V2") {
    VStack(spacing: 10) {
        DepCard0_0(heading: "Alpha V2 Updated", badge: 42)
        DepCard1_5(heading: "Delta V2", badge: 7)
        DepCard4_11(heading: "Gamma V2", badge: 99)
    }
    .padding(14)
}
`
	if err := os.WriteFile(previewFile, []byte(v2), 0o644); err != nil {
		t.Fatal(err)
	}

	t1 := time.Now()
	b2, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: cacheDir,
		DepFiles: deps,
	}, previewFile)
	warmDur := time.Since(t1)
	if err != nil {
		t.Fatalf("warm CompileAndLoadWithOptions(DepFiles): %v", err)
	}
	if len(b2.Entries()) != 1 || b2.Entries()[0].Name != "Token Card V2" {
		t.Fatalf("warm entries = %v, want 1 entry named %q", b2.Entries(), "Token Card V2")
	}
	if b1.ModuleName != b2.ModuleName {
		t.Errorf("module name changed across primary-only edit: %q vs %q", b1.ModuleName, b2.ModuleName)
	}
	if b1.DylibPath == b2.DylibPath {
		t.Errorf("dylib path did not change after primary edit: %q", b2.DylibPath)
	}

	// Verify all 5 cached dep .o files were reused untouched.
	for p, before := range mtimesBefore {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatalf("cached dep object missing after warm compile: %v", err)
		}
		if !fi.ModTime().Equal(before) {
			t.Errorf("dep object %s was recompiled (mtime changed from %v to %v)", filepath.Base(p), before, fi.ModTime())
		}
	}

	t.Logf("DepFiles incremental compile: cold=%v warm=%v (%.2fx speedup)",
		coldDur.Round(time.Millisecond), warmDur.Round(time.Millisecond),
		float64(coldDur)/float64(warmDur))

	// Verify the updated #Preview entry is valid and exposes a View.
	entry := b2.Entries()[0]
	if loc := entry.Location(); !strings.HasPrefix(loc, "CardPreview.swift:") {
		t.Errorf("entry.Location() = %q, want prefix %q", loc, "CardPreview.swift:")
	}
	_ = entry.View()
}

func TestParallelCacheSafety(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "shared-cache")
	depFile := filepath.Join(dir, "SharedDep.swift")
	srcFile := filepath.Join(dir, "ParallelPreview.swift")

	const depSrc = `import SwiftUI

struct ParallelBadge: View {
    let text: String
    var body: some View {
        Text(text).font(.headline).padding(8)
    }
}
`
	const prevSrc = `import SwiftUI

#Preview("Parallel Safe") {
    ParallelBadge(text: "Concurrent Cache")
}
`
	if err := os.WriteFile(depFile, []byte(depSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcFile, []byte(prevSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	const workers = 4
	var wg sync.WaitGroup
	errs := make([]error, workers)
	names := make([]string, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
				CacheDir: cacheDir,
				DepFiles: []string{depFile},
			}, srcFile)
			if err != nil {
				errs[idx] = err
				return
			}
			entries := b.Entries()
			if len(entries) != 1 {
				errs[idx] = fmt.Errorf("worker %d: got %d entries, want 1", idx, len(entries))
				return
			}
			names[idx] = entries[0].Name
		}(i)
	}
	wg.Wait()

	for i := range workers {
		if errs[i] != nil {
			t.Errorf("worker %d failed: %v", i, errs[i])
		}
		if names[i] != "Parallel Safe" {
			t.Errorf("worker %d entry name = %q, want %q", i, names[i], "Parallel Safe")
		}
	}
}

func TestJobsFlag(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "JobsPreview.swift")
	const code = `import SwiftUI

#Preview("Jobs Bounded") {
    Text("Bounded Parallelism").padding()
}
`
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(dir, "cache"),
		Jobs:     2,
	}, src)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(Jobs: 2): %v", err)
	}
	entries := b.Entries()
	if len(entries) != 1 || entries[0].Name != "Jobs Bounded" {
		t.Fatalf("entries = %v, want 1 entry named %q", entries, "Jobs Bounded")
	}

	// Also verify SWIFTPREVIEW_JOBS fallback when Jobs == 0.
	t.Setenv("SWIFTPREVIEW_JOBS", "2")
	bEnv, err := preview.CompileAndLoadWithOptions(preview.CompileOptions{
		CacheDir: filepath.Join(dir, "cache-env"),
	}, src)
	if err != nil {
		t.Fatalf("CompileAndLoadWithOptions(SWIFTPREVIEW_JOBS=2): %v", err)
	}
	if len(bEnv.Entries()) != 1 || bEnv.Entries()[0].Name != "Jobs Bounded" {
		t.Fatalf("env entries = %v, want 1 entry named %q", bEnv.Entries(), "Jobs Bounded")
	}
}
