//go:build darwin && arm64

package preview

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type toolchain struct {
	swiftFrontend      string
	ld                 string
	sdk                string
	sdkVersion         string
	target             string
	minOS              string
	swiftLibDir        string
	sdkSwiftLibDir     string
	clangRT            string
	inProcPluginServer string
	pluginPaths        []string
	extPluginPaths     []string
	fingerprint        string
}

type compileConfig struct {
	modName          string
	dylibPath        string
	cacheDir         string
	absPaths         []string
	absDepPaths      []string
	includeDirs      []string
	frameworkDirs    []string
	libDirs          []string
	rpaths           []string
	virtualFiles     map[string][]byte
	depKey           string
	jobs             int
	disableHotPatch  bool
	noDebug          bool
	optimize         bool
	suppressWarnings bool
	deploymentTarget string
}

var (
	tcOnce sync.Once
	tcVal  *toolchain
	tcErr  error
)

func loadToolchain() (*toolchain, error) {
	tcOnce.Do(func() {
		tcVal, tcErr = discoverToolchain()
	})
	return tcVal, tcErr
}

func toolchainFingerprint() string {
	if tc, err := loadToolchain(); err == nil && tc != nil {
		return tc.fingerprint
	}
	if p, err := exec.LookPath("swiftc"); err == nil {
		if fi, err := os.Stat(p); err == nil {
			return fmt.Sprintf("swiftc\x00%s\x00%d\x00%d", p, fi.ModTime().UnixNano(), fi.Size())
		}
		return "swiftc\x00" + p
	}
	return "swiftc-unknown"
}

func effectiveJobs(jobs int) int {
	if jobs > 0 {
		return jobs
	}
	if s := strings.TrimSpace(os.Getenv("SWIFTPREVIEW_JOBS")); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

func effectiveDisableHotPatch(flag bool) bool {
	if flag {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SWIFTPREVIEW_DISABLE_HOTPATCH"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// normalizeDeploymentTarget formats a macOS version string such as "14",
// "14.0", "15.2", or "v15" into a Swift -target triple and ld -platform_version
// minimum OS version.
func normalizeDeploymentTarget(ver string) (targetTriple, minOS string) {
	v := strings.TrimSpace(ver)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if v == "" {
		return "", ""
	}
	parts := strings.Split(v, ".")
	switch len(parts) {
	case 1:
		return "arm64-apple-macosx" + parts[0] + ".0", parts[0] + ".0.0"
	case 2:
		return "arm64-apple-macosx" + parts[0] + "." + parts[1], parts[0] + "." + parts[1] + ".0"
	default:
		return "arm64-apple-macosx" + v, strings.Join(parts[:3], ".")
	}
}

func (tc *toolchain) effectiveTarget(deploymentTarget string) (targetTriple, minOS string) {
	if t, m := normalizeDeploymentTarget(deploymentTarget); t != "" {
		return t, m
	}
	return tc.target, tc.minOS
}

func discoverToolchain() (*toolchain, error) {
	xcrun := func(args ...string) (string, error) {
		out, err := exec.Command("xcrun", args...).Output()
		if err != nil {
			return "", fmt.Errorf("xcrun %s: %w", strings.Join(args, " "), err)
		}
		return strings.TrimSpace(string(out)), nil
	}

	fe, err := xcrun("--find", "swift-frontend")
	if err != nil {
		return nil, err
	}
	ld, err := xcrun("--find", "ld")
	if err != nil {
		return nil, err
	}
	sdk, err := xcrun("--show-sdk-path")
	if err != nil {
		return nil, err
	}
	sdkVer, err := xcrun("--show-sdk-version")
	if err != nil {
		return nil, err
	}
	plat, err := xcrun("--show-sdk-platform-path")
	if err != nil {
		return nil, err
	}

	// swift-frontend lives at <toolchain>/usr/bin/swift-frontend.
	tcDir := filepath.Dir(filepath.Dir(filepath.Dir(fe)))
	swiftLibDir := filepath.Join(tcDir, "usr", "lib", "swift", "macosx")
	sdkSwiftLibDir := filepath.Join(sdk, "usr", "lib", "swift")
	if !pathExists(swiftLibDir) || !pathExists(sdkSwiftLibDir) {
		return nil, fmt.Errorf("swift library dirs not found")
	}

	rtMatches, err := filepath.Glob(filepath.Join(tcDir, "usr", "lib", "clang", "*", "lib", "darwin", "libclang_rt.osx.a"))
	if err != nil || len(rtMatches) == 0 {
		return nil, fmt.Errorf("libclang_rt.osx.a not found under %s", tcDir)
	}
	sort.Strings(rtMatches)
	clangRT := rtMatches[len(rtMatches)-1]

	platServer := filepath.Join(plat, "Developer", "usr", "bin", "swift-plugin-server")
	platPlugins := filepath.Join(plat, "Developer", "usr", "lib", "swift", "host", "plugins")
	if !pathExists(platServer) || !pathExists(platPlugins) {
		return nil, fmt.Errorf("platform preview macro plugins not found under %s", plat)
	}

	extPluginPaths := []string{platPlugins + "#" + platServer}
	platLocalPlugins := filepath.Join(plat, "Developer", "usr", "local", "lib", "swift", "host", "plugins")
	if pathExists(platLocalPlugins) {
		extPluginPaths = append(extPluginPaths, platLocalPlugins+"#"+platServer)
	}

	var pluginPaths []string
	for _, p := range []string{
		filepath.Join(tcDir, "usr", "lib", "swift", "host", "plugins"),
		filepath.Join(tcDir, "usr", "local", "lib", "swift", "host", "plugins"),
	} {
		if pathExists(p) {
			pluginPaths = append(pluginPaths, p)
		}
	}

	inProcServer := filepath.Join(tcDir, "usr", "lib", "swift", "host", "libSwiftInProcPluginServer.dylib")
	if !pathExists(inProcServer) {
		inProcServer = ""
	}

	major := sdkVer
	if i := strings.IndexByte(sdkVer, '.'); i > 0 {
		major = sdkVer[:i]
	}

	fp := sdkVer + "\x00" + fe
	if fi, err := os.Stat(fe); err == nil {
		fp = fmt.Sprintf("%s\x00%d\x00%d", fp, fi.ModTime().UnixNano(), fi.Size())
	}

	return &toolchain{
		swiftFrontend:      fe,
		ld:                 ld,
		sdk:                sdk,
		sdkVersion:         sdkVer,
		target:             "arm64-apple-macosx" + major + ".0",
		minOS:              major + ".0.0",
		swiftLibDir:        swiftLibDir,
		sdkSwiftLibDir:     sdkSwiftLibDir,
		clangRT:            clangRT,
		inProcPluginServer: inProcServer,
		pluginPaths:        pluginPaths,
		extPluginPaths:     extPluginPaths,
		fingerprint:        fp,
	}, nil
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func nonEmptyFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && fi.Size() > 0
}

// compileDylib compiles cfg.absPaths (and any cfg.absDepPaths) into a Swift
// dynamic library at cfg.dylibPath. It invokes swift-frontend and ld directly
// to bypass xcrun, swift-driver, and clang driver overhead, falling back to
// swiftc if toolchain discovery fails.
//
// All cache artifacts (.o files and final .dylib) are written into unique
// temporary directories inside the target cache directory and installed with
// os.Rename so concurrent processes never observe partial writes.
func compileDylib(cfg compileConfig) error {
	buildDir, err := os.MkdirTemp(filepath.Dir(cfg.dylibPath), ".build-*")
	if err != nil {
		return fmt.Errorf("preview: create build dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(buildDir) }()

	cfg, err = materializeVirtualFiles(cfg, buildDir)
	if err != nil {
		return err
	}

	tmpDylib := filepath.Join(buildDir, filepath.Base(cfg.dylibPath))
	jobs := effectiveJobs(cfg.jobs)

	tc, err := loadToolchain()
	if err != nil {
		allPaths := make([]string, 0, len(cfg.absDepPaths)+len(cfg.absPaths))
		allPaths = append(allPaths, cfg.absDepPaths...)
		allPaths = append(allPaths, cfg.absPaths...)
		if err := compileWithSwiftc(cfg, tmpDylib, allPaths, jobs); err != nil {
			return err
		}
	} else {
		if err := tc.compileDirect(cfg, buildDir, tmpDylib, jobs); err != nil {
			return err
		}
	}

	if err := os.Rename(tmpDylib, cfg.dylibPath); err != nil {
		return fmt.Errorf("preview: install dylib: %w", err)
	}
	return nil
}

func materializeVirtualFiles(cfg compileConfig, buildDir string) (compileConfig, error) {
	if len(cfg.virtualFiles) == 0 {
		return cfg, nil
	}
	vfsRoot := filepath.Join(buildDir, "vfs")
	materialized := make(map[string]string, len(cfg.virtualFiles))
	nextIdx := 0

	resolve := func(paths []string) ([]string, error) {
		if len(paths) == 0 {
			return paths, nil
		}
		out := make([]string, len(paths))
		for i, p := range paths {
			data, ok := cfg.virtualFiles[p]
			if !ok {
				out[i] = p
				continue
			}
			if mp, exists := materialized[p]; exists {
				out[i] = mp
				continue
			}
			dir := filepath.Join(vfsRoot, strconv.Itoa(nextIdx))
			nextIdx++
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("preview: create virtual file dir: %w", err)
			}
			mp := filepath.Join(dir, filepath.Base(p))
			if err := os.WriteFile(mp, data, 0o644); err != nil {
				return nil, fmt.Errorf("preview: write virtual file %q: %w", p, err)
			}
			materialized[p] = mp
			out[i] = mp
		}
		return out, nil
	}

	var err error
	cfg.absPaths, err = resolve(cfg.absPaths)
	if err != nil {
		return cfg, err
	}
	cfg.absDepPaths, err = resolve(cfg.absDepPaths)
	if err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (tc *toolchain) baseFrontendArgs(cfg compileConfig, jobs int, disableTypoCorrection bool) []string {
	targetTriple, _ := tc.effectiveTarget(cfg.deploymentTarget)
	optFlag := "-Onone"
	if cfg.optimize {
		optFlag = "-O"
	}
	args := make([]string, 0, 56+2*(len(cfg.includeDirs)+len(cfg.frameworkDirs)))
	args = append(args,
		"-frontend", "-c",
		"-target", targetTriple,
		"-Xllvm", "-aarch64-use-tbi",
		"-enable-objc-interop",
		"-stack-check",
		"-sdk", tc.sdk,
		"-no-color-diagnostics",
		"-Xcc", "-fno-color-diagnostics",
		optFlag,
	)
	if !cfg.noDebug {
		args = append(args, "-D", "DEBUG")
	}
	if !cfg.disableHotPatch {
		args = append(args,
			"-enable-implicit-dynamic",
			"-enable-private-imports",
			"-enable-experimental-opaque-type-erasure",
		)
	}
	if cfg.suppressWarnings {
		args = append(args, "-suppress-warnings")
	}
	if disableTypoCorrection {
		args = append(args, "-disable-typo-correction")
	}
	args = append(args,
		"-empty-abi-descriptor",
		"-no-auto-bridging-header-chaining",
		"-module-name", cfg.modName,
		"-disable-clang-spi",
		"-target-sdk-version", tc.sdkVersion,
		"-target-sdk-name", "macosx"+tc.sdkVersion,
	)
	if jobs > 0 {
		args = append(args, "-num-threads", strconv.Itoa(jobs))
	}
	for _, dir := range cfg.includeDirs {
		args = append(args, "-I", dir)
	}
	for _, dir := range cfg.frameworkDirs {
		args = append(args, "-F", dir)
	}
	for _, ep := range tc.extPluginPaths {
		args = append(args, "-external-plugin-path", ep)
	}
	if tc.inProcPluginServer != "" {
		args = append(args, "-in-process-plugin-server-path", tc.inProcPluginServer)
	}
	for _, pp := range tc.pluginPaths {
		args = append(args, "-plugin-path", pp)
	}
	args = append(args, "-parse-as-library")
	return args
}

func (tc *toolchain) ensureDepObjects(cfg compileConfig, jobs int) ([]string, error) {
	if len(cfg.absDepPaths) == 0 {
		return nil, nil
	}
	h := sha256.New()
	_, _ = h.Write([]byte("swiftui-preview-obj-v1\x00"))
	_, _ = h.Write([]byte(tc.fingerprint))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(cfg.modName))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(cfg.depKey))
	objCacheKey := hex.EncodeToString(h.Sum(nil))[:16]

	objDir := filepath.Join(cfg.cacheDir, "obj", objCacheKey)
	if err := os.MkdirAll(objDir, 0o755); err != nil {
		return nil, fmt.Errorf("preview: create obj cache dir: %w", err)
	}

	depObjs := make([]string, len(cfg.absDepPaths))
	var missingIdx []int
	for i := range cfg.absDepPaths {
		p := filepath.Join(objDir, fmt.Sprintf("d%d.o", i))
		depObjs[i] = p
		if !nonEmptyFile(p) {
			missingIdx = append(missingIdx, i)
		}
	}
	if len(missingIdx) == 0 {
		return depObjs, nil
	}

	depBuildDir, err := os.MkdirTemp(objDir, ".depbuild-*")
	if err != nil {
		return nil, fmt.Errorf("preview: create dep build dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(depBuildDir) }()

	missingSet := make(map[int]bool, len(missingIdx))
	for _, idx := range missingIdx {
		missingSet[idx] = true
	}

	args := tc.baseFrontendArgs(cfg, jobs, true)
	tmpObjs := make([]string, 0, len(missingIdx))
	for i, src := range cfg.absDepPaths {
		if missingSet[i] {
			tmpObj := filepath.Join(depBuildDir, fmt.Sprintf("d%d.o", i))
			tmpObjs = append(tmpObjs, tmpObj)
			args = append(args, "-primary-file", src)
		} else {
			args = append(args, src)
		}
	}
	for _, obj := range tmpObjs {
		args = append(args, "-o", obj)
	}

	feCmd := exec.Command(tc.swiftFrontend, args...)
	if out, err := feCmd.CombinedOutput(); err != nil {
		return nil, formatToolError("swift-frontend", err, out)
	}

	for j, idx := range missingIdx {
		if err := os.Rename(tmpObjs[j], depObjs[idx]); err != nil {
			return nil, fmt.Errorf("preview: install dep object: %w", err)
		}
	}
	return depObjs, nil
}

func (tc *toolchain) compileDirect(cfg compileConfig, buildDir, outPath string, jobs int) error {
	depObjs, err := tc.ensureDepObjects(cfg, jobs)
	if err != nil {
		return err
	}

	args := tc.baseFrontendArgs(cfg, jobs, false)
	primaryObjs := make([]string, len(cfg.absPaths))
	for i, src := range cfg.absPaths {
		obj := filepath.Join(buildDir, fmt.Sprintf("f%d.o", i))
		primaryObjs[i] = obj
		args = append(args, "-primary-file", src)
	}
	// Pass DepFiles as non-primary inputs so primary files can reference internal
	// declarations from DepFiles without codegen for DepFiles.
	args = append(args, cfg.absDepPaths...)
	for _, obj := range primaryObjs {
		args = append(args, "-o", obj)
	}

	feCmd := exec.Command(tc.swiftFrontend, args...)
	if out, err := feCmd.CombinedOutput(); err != nil {
		return formatToolError("swift-frontend", err, out)
	}

	objPaths := make([]string, 0, len(depObjs)+len(primaryObjs))
	objPaths = append(objPaths, depObjs...)
	objPaths = append(objPaths, primaryObjs...)

	_, minOS := tc.effectiveTarget(cfg.deploymentTarget)
	ldArgs := make([]string, 0, 20+len(objPaths)+2*(len(cfg.frameworkDirs)+len(cfg.libDirs)+len(cfg.rpaths)))
	ldArgs = append(ldArgs,
		"-demangle",
		"-no_deduplicate",
		"-dynamic",
		"-dylib",
		"-arch", "arm64",
		"-platform_version", "macos", minOS, tc.sdkVersion,
		"-syslibroot", tc.sdk,
	)
	if !cfg.optimize {
		ldArgs = append(ldArgs, "-O0")
	}
	ldArgs = append(ldArgs,
		"-o", outPath,
		"-L"+tc.swiftLibDir,
		"-L"+tc.sdkSwiftLibDir,
	)
	for _, dir := range cfg.frameworkDirs {
		ldArgs = append(ldArgs, "-F", dir)
	}
	for _, dir := range cfg.libDirs {
		ldArgs = append(ldArgs, "-L", dir)
	}
	for _, dir := range cfg.rpaths {
		ldArgs = append(ldArgs, "-rpath", dir)
	}
	ldArgs = append(ldArgs, objPaths...)
	ldArgs = append(ldArgs, "-lSystem", tc.clangRT)

	ldCmd := exec.Command(tc.ld, ldArgs...)
	if out, err := ldCmd.CombinedOutput(); err != nil {
		return formatToolError("ld", err, out)
	}
	return nil
}

func swiftcArgs(cfg compileConfig, outPath string, absPaths []string, jobs int) []string {
	optFlag := "-Onone"
	if cfg.optimize {
		optFlag = "-O"
	}
	args := []string{
		"-parse-as-library",
		"-emit-library",
		optFlag,
	}
	if targetTriple, _ := normalizeDeploymentTarget(cfg.deploymentTarget); targetTriple != "" {
		args = append(args, "-target", targetTriple)
	}
	if !cfg.noDebug {
		args = append(args, "-D", "DEBUG")
	}
	if !cfg.disableHotPatch {
		args = append(args,
			"-Xfrontend", "-enable-implicit-dynamic",
			"-Xfrontend", "-enable-private-imports",
			"-Xfrontend", "-enable-experimental-opaque-type-erasure",
		)
	}
	if cfg.suppressWarnings {
		args = append(args, "-suppress-warnings")
	}
	args = append(args,
		"-module-name", cfg.modName,
		"-o", outPath,
	)
	if jobs > 0 {
		args = append(args, "-j", strconv.Itoa(jobs))
	}
	for _, dir := range cfg.includeDirs {
		args = append(args, "-I", dir)
	}
	for _, dir := range cfg.frameworkDirs {
		args = append(args, "-F", dir)
	}
	for _, dir := range cfg.libDirs {
		args = append(args, "-L", dir)
	}
	for _, dir := range cfg.rpaths {
		args = append(args, "-Xlinker", "-rpath", "-Xlinker", dir)
	}
	args = append(args, absPaths...)
	return args
}

func compileWithSwiftc(cfg compileConfig, outPath string, absPaths []string, jobs int) error {
	args := swiftcArgs(cfg, outPath, absPaths, jobs)
	cmd := exec.Command("swiftc", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return formatToolError("swiftc", err, out)
	}
	return nil
}

func formatToolError(tool string, err error, out []byte) error {
	msg := strings.TrimSpace(string(out))
	if msg == "" {
		return fmt.Errorf("preview: %s failed: %w", tool, err)
	}
	return fmt.Errorf("preview: %s failed: %w\n%s", tool, err, msg)
}
