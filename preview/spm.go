package preview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// SPMContext holds Swift Package Manager target metadata discovered for a
// Swift source file.
type SPMContext struct {
	PackageRoot    string
	TargetName     string
	SiblingSources []string
	IncludeDirs    []string
	LibDirs        []string
	RPaths         []string
}

type spmCacheKey struct {
	manifestPath string
	modTimeUnix  int64
	size         int64
}

type spmPackageDesc struct {
	Name    string          `json:"name"`
	Path    string          `json:"path"`
	Targets []spmTargetDesc `json:"targets"`
}

type spmTargetDesc struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Sources    []string `json:"sources"`
	Type       string   `json:"type"`
	ModuleType string   `json:"module_type"`
}

var (
	spmCacheMu sync.RWMutex
	spmCache   = make(map[spmCacheKey]*spmPackageDesc)
)

// DiscoverSPM walks up from filePath to find a Package.swift manifest,
// inspects its targets via "swift package describe --type json" (cached in
// memory by manifest mtime and size), and returns the sibling sources and
// existing .build artifact directories for the target owning filePath.
//
// If no Package.swift is found in any ancestor directory, or if filePath does
// not belong to any target in the package, DiscoverSPM returns (nil, nil).
func DiscoverSPM(filePath string) (*SPMContext, error) {
	if filePath == "" {
		return nil, nil
	}
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("preview: spm resolve %q: %w", filePath, err)
	}

	manifestPath, pkgRoot := findPackageManifest(filepath.Dir(absFile))
	if manifestPath == "" {
		return nil, nil
	}

	desc, err := describeSPMPackage(manifestPath, pkgRoot)
	if err != nil {
		return nil, err
	}

	canonFile := canonicalPath(absFile)
	canonRoot := canonicalPath(pkgRoot)
	if desc.Path != "" {
		if r := canonicalPath(desc.Path); r != "" {
			canonRoot = r
		}
	}

	target := findOwningTarget(desc.Targets, canonRoot, canonFile)
	if target == nil {
		return nil, nil
	}

	targetDir := filepath.Join(pkgRoot, target.Path)
	var siblings []string
	for _, rel := range target.Sources {
		if !strings.HasSuffix(rel, ".swift") {
			continue
		}
		src := filepath.Join(targetDir, rel)
		if canonicalPath(src) == canonFile {
			continue
		}
		if containsAtMain(src) {
			continue
		}
		siblings = append(siblings, src)
	}
	sort.Strings(siblings)

	incDirs, libDirs, rpaths := discoverSPMBuildDirs(pkgRoot)

	return &SPMContext{
		PackageRoot:    pkgRoot,
		TargetName:     target.Name,
		SiblingSources: siblings,
		IncludeDirs:    incDirs,
		LibDirs:        libDirs,
		RPaths:         rpaths,
	}, nil
}

func findPackageManifest(startDir string) (manifestPath, pkgRoot string) {
	dir := startDir
	for {
		cand := filepath.Join(dir, "Package.swift")
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cand, dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

func describeSPMPackage(manifestPath, pkgRoot string) (*spmPackageDesc, error) {
	fi, err := os.Stat(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("preview: stat %q: %w", manifestPath, err)
	}
	key := spmCacheKey{
		manifestPath: canonicalPath(manifestPath),
		modTimeUnix:  fi.ModTime().UnixNano(),
		size:         fi.Size(),
	}

	spmCacheMu.RLock()
	cached, ok := spmCache[key]
	spmCacheMu.RUnlock()
	if ok {
		return cached, nil
	}

	cmd := exec.Command("swift", "package", "describe", "--type", "json")
	cmd.Dir = pkgRoot
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return nil, fmt.Errorf("preview: swift package describe in %q: %w", pkgRoot, err)
		}
		return nil, fmt.Errorf("preview: swift package describe in %q: %w\n%s", pkgRoot, err, msg)
	}

	var desc spmPackageDesc
	if err := json.Unmarshal(stdout.Bytes(), &desc); err != nil {
		return nil, fmt.Errorf("preview: parse swift package describe output: %w", err)
	}

	spmCacheMu.Lock()
	spmCache[key] = &desc
	spmCacheMu.Unlock()

	return &desc, nil
}

func findOwningTarget(targets []spmTargetDesc, canonRoot, canonFile string) *spmTargetDesc {
	// First pass: exact source file match.
	for i := range targets {
		t := &targets[i]
		targetDir := filepath.Join(canonRoot, t.Path)
		for _, rel := range t.Sources {
			src := canonicalPath(filepath.Join(targetDir, rel))
			if src == canonFile {
				return t
			}
		}
	}

	// Second pass: directory prefix match (supports unsaved/virtual files
	// inside a target directory that are not yet listed on disk).
	var best *spmTargetDesc
	bestLen := -1
	for i := range targets {
		t := &targets[i]
		targetDir := canonicalPath(filepath.Join(canonRoot, t.Path))
		if isPathWithin(canonFile, targetDir) && len(targetDir) > bestLen {
			best = t
			bestLen = len(targetDir)
		}
	}
	return best
}

func isPathWithin(path, dir string) bool {
	if path == dir {
		return true
	}
	prefix := dir
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	return strings.HasPrefix(path, prefix)
}

func canonicalPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	if realPath, err := filepath.EvalSymlinks(abs); err == nil {
		return realPath
	}
	// If the file itself does not exist yet (e.g. a virtual file), resolve
	// symlinks on its parent directory so /var -> /private/var still matches.
	if realDir, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		return filepath.Join(realDir, filepath.Base(abs))
	}
	return abs
}

// containsAtMain reports whether the Swift source file at path defines a
// program entry point (main.swift or a @main attribute), which would collide
// with -parse-as-library when compiled as a preview dependency.
func containsAtMain(path string) bool {
	if filepath.Base(path) == "main.swift" {
		return true
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return sourceContainsAtMain(string(data))
}

func sourceContainsAtMain(src string) bool {
	inBlockComment := false
	for _, rawLine := range strings.Split(src, "\n") {
		line := strings.TrimSpace(rawLine)
		if inBlockComment {
			if idx := strings.Index(line, "*/"); idx >= 0 {
				line = strings.TrimSpace(line[idx+2:])
				inBlockComment = false
			} else {
				continue
			}
		}
		if idx := strings.Index(line, "/*"); idx >= 0 {
			before := line[:idx]
			after := line[idx+2:]
			if end := strings.Index(after, "*/"); end >= 0 {
				line = strings.TrimSpace(before + " " + after[end+2:])
			} else {
				line = strings.TrimSpace(before)
				inBlockComment = true
			}
		}
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		if hasAtMainToken(line) {
			return true
		}
	}
	return false
}

func hasAtMainToken(line string) bool {
	for i := 0; i < len(line); {
		idx := strings.Index(line[i:], "@main")
		if idx < 0 {
			return false
		}
		start := i + idx
		end := start + len("@main")
		beforeOK := start == 0 || line[start-1] == ' ' || line[start-1] == '\t'
		afterOK := end == len(line) || line[end] == ' ' || line[end] == '\t' || line[end] == '\r'
		if beforeOK && afterOK {
			return true
		}
		i = end
	}
	return false
}

func discoverSPMBuildDirs(pkgRoot string) (includeDirs, libDirs, rpaths []string) {
	candidates := []string{
		filepath.Join(pkgRoot, ".build", "debug"),
		filepath.Join(pkgRoot, ".build", "arm64-apple-macosx", "debug"),
		filepath.Join(pkgRoot, ".build", "debug", "Modules"),
		filepath.Join(pkgRoot, ".build", "arm64-apple-macosx", "debug", "Modules"),
	}
	seen := make(map[string]struct{}, len(candidates))
	for _, dir := range candidates {
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() {
			continue
		}
		canon := canonicalPath(dir)
		if _, dup := seen[canon]; dup {
			continue
		}
		seen[canon] = struct{}{}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var hasModule, hasDylib, hasStaticLib bool
		for _, e := range entries {
			name := e.Name()
			switch {
			case strings.HasSuffix(name, ".swiftmodule") || strings.HasSuffix(name, ".swiftinterface"):
				hasModule = true
			case strings.HasSuffix(name, ".dylib"):
				hasDylib = true
			case strings.HasSuffix(name, ".a"):
				hasStaticLib = true
			}
		}
		if hasModule {
			includeDirs = append(includeDirs, dir)
		}
		if hasDylib || hasStaticLib {
			libDirs = append(libDirs, dir)
		}
		if hasDylib {
			rpaths = append(rpaths, dir)
		}
	}
	return includeDirs, libDirs, rpaths
}
