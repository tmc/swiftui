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
	PackageRoot      string
	TargetName       string
	SiblingSources   []string
	MetalFiles       []string
	IncludeDirs      []string
	LibDirs          []string
	RPaths           []string
	DeploymentTarget string
}

type spmCacheKey struct {
	manifestPath string
	modTimeUnix  int64
	size         int64
}

type spmPackageDesc struct {
	Name      string            `json:"name"`
	Path      string            `json:"path"`
	Platforms []spmPlatformDesc `json:"platforms"`
	Targets   []spmTargetDesc   `json:"targets"`
}

type spmPlatformDesc struct {
	Name    string `json:"name"`
	Version string `json:"version"`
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
	metalFiles, _ := DiscoverMetalFiles(targetDir)

	deployTarget := macOSDeploymentTargetFromDesc(desc)
	if deployTarget == "" {
		if data, err := os.ReadFile(manifestPath); err == nil {
			deployTarget = parsePackageDeploymentTarget(string(data))
		}
	}

	return &SPMContext{
		PackageRoot:      pkgRoot,
		TargetName:       target.Name,
		SiblingSources:   siblings,
		MetalFiles:       metalFiles,
		IncludeDirs:      incDirs,
		LibDirs:          libDirs,
		RPaths:           rpaths,
		DeploymentTarget: deployTarget,
	}, nil
}

// DiscoverMetalFiles walks dir and returns all .metal shader files sorted by
// path, skipping hidden directories such as .build and .git.
func DiscoverMetalFiles(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("preview: resolve metal dir %q: %w", dir, err)
	}
	fi, err := os.Stat(absDir)
	if err != nil {
		return nil, fmt.Errorf("preview: stat metal dir %q: %w", dir, err)
	}
	if !fi.IsDir() {
		return nil, nil
	}
	var files []string
	err = filepath.WalkDir(absDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path != absDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".metal") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("preview: walk metal dir %q: %w", dir, err)
	}
	sort.Strings(files)
	return files, nil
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

func macOSDeploymentTargetFromDesc(desc *spmPackageDesc) string {
	if desc == nil {
		return ""
	}
	for _, p := range desc.Platforms {
		if strings.EqualFold(p.Name, "macos") && strings.TrimSpace(p.Version) != "" {
			return strings.TrimSpace(p.Version)
		}
	}
	return ""
}

// parsePackageDeploymentTarget extracts the macOS minimum deployment version
// from a Package.swift manifest's platforms array (e.g. .macOS(.v14) -> "14.0",
// .macOS(.v15) -> "15.0", .macOS(.v26) -> "26.0", .macOS(.v10_15) -> "10.15",
// or .macOS("14.2") -> "14.2").
func parsePackageDeploymentTarget(manifest string) string {
	src := stripSwiftComments(manifest)
	for i := 0; i < len(src); {
		idx := strings.Index(src[i:], ".macOS(")
		if idx < 0 {
			return ""
		}
		start := i + idx + len(".macOS(")
		end := strings.IndexByte(src[start:], ')')
		if end < 0 {
			return ""
		}
		arg := strings.TrimSpace(src[start : start+end])
		if v := parseMacOSPlatformArg(arg); v != "" {
			return v
		}
		i = start + end + 1
	}
	return ""
}

func parseMacOSPlatformArg(arg string) string {
	// String literal form: .macOS("14.0") or .macOS("15.2")
	if len(arg) >= 2 && arg[0] == '"' && arg[len(arg)-1] == '"' {
		v := strings.TrimSpace(arg[1 : len(arg)-1])
		if isNumericVersion(v) {
			return v
		}
		return ""
	}
	// Enum form: .v14, .v15, .v26, .v10_15, SupportedPlatform.MacOSVersion.v14
	if dot := strings.LastIndexByte(arg, '.'); dot >= 0 {
		arg = arg[dot+1:]
	}
	if len(arg) < 2 || (arg[0] != 'v' && arg[0] != 'V') {
		return ""
	}
	ver := strings.ReplaceAll(arg[1:], "_", ".")
	if !isNumericVersion(ver) {
		return ""
	}
	if !strings.Contains(ver, ".") {
		ver += ".0"
	}
	return ver
}

func isNumericVersion(s string) bool {
	if s == "" {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if part == "" {
			return false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
		}
	}
	return true
}

// stripSwiftComments removes // and /* ... */ comments while preserving string
// literals and line structure.
func stripSwiftComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	inStr := false
	inLine := false
	blockDepth := 0
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inLine {
			if c == '\n' {
				inLine = false
				b.WriteByte('\n')
			}
			continue
		}
		if blockDepth > 0 {
			if c == '/' && i+1 < len(src) && src[i+1] == '*' {
				blockDepth++
				i++
			} else if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				blockDepth--
				i++
			} else if c == '\n' {
				b.WriteByte('\n')
			}
			continue
		}
		if inStr {
			b.WriteByte(c)
			if c == '\\' && i+1 < len(src) {
				i++
				b.WriteByte(src[i])
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLine = true
				i++
				continue
			}
			if src[i+1] == '*' {
				blockDepth = 1
				i++
				continue
			}
		}
		if c == '"' {
			inStr = true
		}
		b.WriteByte(c)
	}
	return b.String()
}

// needsWholeTargetCompile reports whether any sibling source file references a
// top-level type, symbol, or extended type declared in the primary source files.
// When true, splitting siblings into a separate dependency object compile would
// fail with "cannot find '<Type>' in scope", so the target must be compiled as
// one module.
func needsWholeTargetCompile(primarySources, siblingSources map[string][]byte) bool {
	if len(primarySources) == 0 || len(siblingSources) == 0 {
		return false
	}
	declared := make(map[string]struct{})
	for _, data := range primarySources {
		extractTopLevelDeclNames(string(data), declared)
	}
	if len(declared) == 0 {
		return false
	}
	for _, data := range siblingSources {
		if sourceReferencesAnyIdent(string(data), declared) {
			return true
		}
	}
	return false
}

func extractTopLevelDeclNames(src string, out map[string]struct{}) {
	cleaned := stripSwiftComments(src)
	depth := 0
	inStr := false
	for i := 0; i < len(cleaned); i++ {
		c := cleaned[i]
		if inStr {
			if c == '\\' && i+1 < len(cleaned) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		default:
			if depth != 0 || !isSwiftIdentStart(c) {
				continue
			}
			start := i
			for i+1 < len(cleaned) && isSwiftIdentPart(cleaned[i+1]) {
				i++
			}
			kw := cleaned[start : i+1]
			switch kw {
			case "struct", "class", "enum", "actor", "protocol", "typealias", "func", "var", "let", "extension":
				// Read the next identifier token after whitespace.
				j := i + 1
				for j < len(cleaned) && (cleaned[j] == ' ' || cleaned[j] == '\t' || cleaned[j] == '\r' || cleaned[j] == '\n') {
					j++
				}
				if j < len(cleaned) && isSwiftIdentStart(cleaned[j]) {
					k := j
					for k+1 < len(cleaned) && isSwiftIdentPart(cleaned[k+1]) {
						k++
					}
					name := cleaned[j : k+1]
					// Skip common Swift keywords or single-letter names that are
					// unlikely to be cross-file module types.
					if len(name) > 1 && !isSwiftDeclModifier(name) {
						out[name] = struct{}{}
					}
					i = k
				}
			}
		}
	}
}

func sourceReferencesAnyIdent(src string, targets map[string]struct{}) bool {
	cleaned := stripSwiftComments(src)
	inStr := false
	for i := 0; i < len(cleaned); i++ {
		c := cleaned[i]
		if inStr {
			if c == '\\' && i+1 < len(cleaned) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			continue
		}
		if !isSwiftIdentStart(c) {
			continue
		}
		start := i
		for i+1 < len(cleaned) && isSwiftIdentPart(cleaned[i+1]) {
			i++
		}
		ident := cleaned[start : i+1]
		if _, ok := targets[ident]; ok {
			return true
		}
	}
	return false
}

func isSwiftIdentStart(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
}

func isSwiftIdentPart(c byte) bool {
	return isSwiftIdentStart(c) || (c >= '0' && c <= '9')
}

func isSwiftDeclModifier(s string) bool {
	switch s {
	case "private", "fileprivate", "internal", "public", "open", "final", "static", "override", "mutating", "nonmutating", "indirect", "nonisolated", "isolated", "convenience", "required", "lazy", "weak", "unowned":
		return true
	}
	return false
}
