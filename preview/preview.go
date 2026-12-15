//go:build darwin && arm64

package preview

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// Entry describes one SwiftUI #Preview block discovered in a compiled Swift
// library. Call [Entry.View] to materialize a live, interactive [swiftui.View].
type Entry struct {
	// Name is the #Preview display name, or a fallback derived from FileID and Line.
	Name string
	// StructName is the compiler-generated PreviewRegistry conforming type name.
	StructName string
	// FileID is the Swift #fileID reported by PreviewRegistry.
	FileID string
	// Line is the 1-based source line of the #Preview declaration.
	Line int
	// Column is the 1-based source column of the #Preview declaration.
	Column int
	// Layout is the preview layout trait parsed from #Preview(traits:) or
	// PreviewProvider .previewLayout: "", "sizeThatFits", or "fixed".
	Layout string
	// FixedWidth is the width in points when Layout == "fixed".
	FixedWidth float64
	// FixedHeight is the height in points when Layout == "fixed".
	FixedHeight float64
	// PreferredColorScheme is the color scheme requested by .preferredColorScheme
	// in the preview body: "", "dark", or "light".
	PreferredColorScheme string
	// StackSize is the requested evaluation stack size in bytes from
	// CompileOptions.StackSize (0 means default).
	StackSize int

	rt       *runtimeSyms
	typeMeta uintptr
	wt       uintptr
}

// Location returns "File.swift:Line" for display in sidebars and diagnostics.
func (e *Entry) Location() string {
	if e == nil {
		return ""
	}
	if e.FileID == "" {
		return fmt.Sprintf("line %d", e.Line)
	}
	return fmt.Sprintf("%s:%d", filepath.Base(e.FileID), e.Line)
}

// View returns a live, interactive [swiftui.View] backed by this #Preview block.
func (e *Entry) View() swiftui.View {
	if e == nil || e.rt == nil || e.typeMeta == 0 || e.wt == 0 {
		return swiftui.Empty()
	}
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		return e.materialize(s)
	})
}

func (e *Entry) materialize(s *viewcore.Scope) (swiftuibind.View, error) {
	rt := e.rt
	var args [7]uintptr
	args[0] = e.typeMeta
	args[1] = e.wt

	// Pin indirect-return buffers on the heap so Go stack growth inside
	// swiftcall.CallIndirect cannot invalidate uintptr addresses passed in x8/x20.
	bufs := new(struct {
		preview         [72]byte
		srcExistential  [5]uintptr
		structBuf       [8]uintptr
		vpbBuf          [6]uintptr
		viewExistential [5]uintptr
	})
	var pin runtime.Pinner
	pin.Pin(bufs)
	defer pin.Unpin()

	_, _, _, swiftErr, err := swiftcall.CallIndirect(
		rt.thunkMakePreview,
		e.typeMeta,
		uintptr(unsafe.Pointer(&bufs.preview[0])),
		&args,
		2,
	)
	if err != nil {
		return nil, fmt.Errorf("preview: makePreview %s: %w", e.Name, err)
	}
	if swiftErr != 0 {
		return nil, fmt.Errorf("preview: makePreview %s threw Swift error %#x", e.Name, swiftErr)
	}

	var emptyArgs [7]uintptr
	_, _, _, _, err = swiftcall.CallIndirect(
		rt.previewSource,
		uintptr(unsafe.Pointer(&bufs.preview[0])),
		uintptr(unsafe.Pointer(&bufs.srcExistential[0])),
		&emptyArgs,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("preview: source %s: %w", e.Name, err)
	}
	if bufs.srcExistential[3] != rt.dpsMeta {
		return nil, fmt.Errorf("preview: %s is not a SwiftUI View preview", e.Name)
	}

	dpsPtr := projectExistential(&bufs.srcExistential)
	var structArgs [7]uintptr
	structArgs[0] = rt.dpsMeta
	_, _, _, _, err = swiftcall.CallIndirect(
		rt.defaultPreviewSourceStructure,
		uintptr(dpsPtr),
		uintptr(unsafe.Pointer(&bufs.structBuf[0])),
		&structArgs,
		1,
	)
	if err != nil {
		return nil, fmt.Errorf("preview: structure %s: %w", e.Name, err)
	}

	fnPtr := bufs.structBuf[0]
	ctxPtr := bufs.structBuf[1]
	if fnPtr == 0 {
		return nil, fmt.Errorf("preview: %s returned nil body builder", e.Name)
	}

	_, _, _, _, err = swiftcall.CallIndirect(
		fnPtr,
		ctxPtr,
		uintptr(unsafe.Pointer(&bufs.vpbBuf[0])),
		&emptyArgs,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("preview: makeBody %s: %w", e.Name, err)
	}

	_, _, _, _, err = swiftcall.CallIndirect(
		rt.viewPreviewBodyGetter,
		uintptr(unsafe.Pointer(&bufs.vpbBuf[0])),
		uintptr(unsafe.Pointer(&bufs.viewExistential[0])),
		&emptyArgs,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("preview: body %s: %w", e.Name, err)
	}

	viewValPtr := projectExistential(&bufs.viewExistential)
	viewMeta := bufs.viewExistential[3]
	viewWT := bufs.viewExistential[4]
	if viewMeta == 0 || viewWT == 0 {
		return nil, fmt.Errorf("preview: %s returned empty View existential", e.Name)
	}

	// Erase concrete SwiftUI.View into @frozen 8-byte SwiftUI.AnyView.
	// AnyView.init<V: View>(_:) takes ownership of viewValPtr (x0) along with
	// metadata (x1) and View witness table (x2), returning the 8-byte word in x0.
	var anyArgs [7]uintptr
	anyArgs[0] = uintptr(viewValPtr)
	anyArgs[1] = viewMeta
	anyArgs[2] = viewWT
	w0, _, _, _, err := swiftcall.Call(rt.anyViewInit, 0, &anyArgs, 3)
	if err != nil {
		return nil, fmt.Errorf("preview: AnyView.init %s: %w", e.Name, err)
	}

	anyViewType, err := s.Lib().AnyView().SwiftType()
	if err != nil {
		return nil, fmt.Errorf("preview: AnyView metadata: %w", err)
	}
	retVal, err := s.SwiftLibrary().NewValue(anyViewType, func(dst unsafe.Pointer) error {
		*(*uintptr)(dst) = w0
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("preview: wrap AnyView: %w", err)
	}
	anyView, err := s.Lib().AnyView().AdoptSwiftValue(retVal)
	if err != nil {
		_ = retVal.Close()
		return nil, fmt.Errorf("preview: adopt AnyView: %w", err)
	}
	s.Track(anyView)
	return anyView, nil
}

// Bundle holds a compiled and loaded Swift preview dylib and its discovered
// #Preview entries.
type Bundle struct {
	DylibPath  string
	ModuleName string

	metallibPath  string
	entries       []*Entry
	handle        *swiftgo.Library
	txSyms        []string
	fieldLayout   map[string][]fieldSig
	previewHashes []string
	patches       []*swiftgo.Library
}

// MetallibPath returns the path to the compiled default.metallib associated
// with this bundle, or "" if no Metal shaders were compiled.
func (b *Bundle) MetallibPath() string {
	if b == nil {
		return ""
	}
	return b.metallibPath
}

// Entries returns the discovered #Preview entries sorted by FileID and Line.
func (b *Bundle) Entries() []*Entry {
	if b == nil {
		return nil
	}
	out := make([]*Entry, len(b.entries))
	copy(out, b.entries)
	return out
}

// CompileOptions configures how [CompileAndLoadWithOptions] invokes swiftc.
type CompileOptions struct {
	// CacheDir overrides the compiled dylib cache directory.
	// Defaults to filepath.Join(os.TempDir(), "swiftui-preview-cache").
	CacheDir string
	// Salt is mixed into the cache key (and output filename) so reloading a
	// modified file produces a distinct dylib path for dlopen.
	Salt string
	// ModuleName overrides the Swift module name passed to -module-name.
	ModuleName string
	// DepFiles lists shared Swift source files (such as design tokens or models)
	// whose compiled object files are cached separately from the primary paths.
	// Primary files can reference internal types in DepFiles without extra
	// imports, and editing a primary file reuses the cached DepFiles objects.
	DepFiles []string
	// MetalFiles lists Metal shader source files (.metal) to compile into a
	// companion default.metallib for SwiftUI ShaderLibrary and MTLDevice use.
	// When AutoSPM is true, .metal files in the owning SwiftPM target are also
	// discovered automatically.
	MetalFiles []string
	// IncludeDirs lists additional Swift module search paths passed via -I.
	IncludeDirs []string
	// FrameworkDirs lists additional framework search paths passed via -F.
	FrameworkDirs []string
	// LibDirs lists additional library search paths passed via -L.
	LibDirs []string
	// RPaths lists runtime library search paths passed via -rpath.
	RPaths []string
	// VirtualFiles maps original file paths to unsaved in-memory Swift source
	// contents. Matching primary or dependency paths are materialized into a
	// per-compile temporary directory and hashed into the cache key without
	// modifying files on disk.
	VirtualFiles map[string]string
	// AutoSPM enables zero-config Swift Package Manager discovery via
	// [DiscoverSPM] for each input path, automatically adding sibling target
	// sources to DepFiles and any existing .build artifact directories to
	// IncludeDirs, LibDirs, and RPaths.
	AutoSPM bool
	// Jobs bounds swift-frontend parallelism via -num-threads when > 0.
	// When 0, SWIFTPREVIEW_JOBS is consulted if set.
	Jobs int
	// DisableHotPatch omits the compiler flags used for live hot-patching
	// (-enable-implicit-dynamic, -enable-private-imports, and
	// -enable-experimental-opaque-type-erasure). Disabling hot-patching avoids
	// a SwiftUI SIGTRAP in TableViewListCore_Mac2 when List(selection:) /
	// ForEach applies .tag directly to a custom View or opaque `some View`
	// helper, at the cost of Bundle.CanHotPatch returning false (edits require
	// a full reload instead of @State-preserving in-place patching).
	// Also enabled when SWIFTPREVIEW_DISABLE_HOTPATCH is set to 1/true/yes/on.
	DisableHotPatch bool
	// NoDebug omits -DDEBUG from the Swift compiler invocation. By default
	// -DDEBUG is passed so #Preview and PreviewProvider blocks inside #if DEBUG
	// are discovered and compiled.
	NoDebug bool
	// Optimize compiles with -O instead of -Onone.
	Optimize bool
	// SuppressWarnings passes -suppress-warnings to the Swift compiler.
	SuppressWarnings bool
	// DeploymentTarget overrides the macOS minimum deployment target version
	// (for example "14.0", "15.0", or "26.0"). When empty and AutoSPM is true,
	// the deployment target is read from Package.swift platforms if present;
	// otherwise it defaults to the host SDK major version.
	DeploymentTarget string
	// WholeTarget compiles all SwiftPM target files discovered by AutoSPM
	// together as one module instead of splitting sibling files into cached
	// dependency objects. Even when false, AutoSPM automatically promotes to
	// whole-target compilation when sibling files reference declarations in the
	// primary file(s).
	WholeTarget bool
	// StackSize records an optional stack size in bytes for preview body
	// evaluation (propagated to Entry.StackSize). Entry.View evaluates on the
	// rendering thread (the macOS main thread, 8 MiB default stack, under
	// swiftui.RenderPNG and swiftui.RenderHostingPNG, vs 512 KiB on secondary
	// threads).
	StackSize int
}

// CompileAndLoad compiles one or more unmodified .swift source files with
// swiftc into a cached dynamic library and discovers all SwiftUI #Preview
// blocks inside it.
func CompileAndLoad(paths ...string) (*Bundle, error) {
	return CompileAndLoadWithOptions(CompileOptions{}, paths...)
}

func dedupStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// CompileAndLoadWithOptions compiles the given .swift source files using opts
// and discovers all SwiftUI #Preview blocks.
func CompileAndLoadWithOptions(opts CompileOptions, paths ...string) (*Bundle, error) {
	var swiftPaths []string
	metalFiles := append([]string(nil), opts.MetalFiles...)
	for _, p := range paths {
		if strings.EqualFold(filepath.Ext(p), ".metal") {
			metalFiles = append(metalFiles, p)
			continue
		}
		swiftPaths = append(swiftPaths, p)
	}
	if len(swiftPaths) == 0 {
		return nil, fmt.Errorf("preview: at least one .swift file is required")
	}

	var virtualAbs map[string][]byte
	if len(opts.VirtualFiles) > 0 {
		virtualAbs = make(map[string][]byte, len(opts.VirtualFiles))
		for k, v := range opts.VirtualFiles {
			abs, err := filepath.Abs(k)
			if err != nil {
				return nil, fmt.Errorf("preview: resolve virtual file %q: %w", k, err)
			}
			virtualAbs[abs] = []byte(v)
		}
	}
	readSource := func(abs string) ([]byte, error) {
		if data, ok := virtualAbs[abs]; ok {
			return data, nil
		}
		return os.ReadFile(abs)
	}

	absPaths := make([]string, len(swiftPaths))
	primarySet := make(map[string]struct{}, len(swiftPaths))
	for i, p := range swiftPaths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, fmt.Errorf("preview: resolve %q: %w", p, err)
		}
		absPaths[i] = abs
		primarySet[abs] = struct{}{}
	}

	depFiles := append([]string(nil), opts.DepFiles...)
	includeDirs := append([]string(nil), opts.IncludeDirs...)
	frameworkDirs := append([]string(nil), opts.FrameworkDirs...)
	libDirs := append([]string(nil), opts.LibDirs...)
	rpaths := append([]string(nil), opts.RPaths...)
	deploymentTarget := strings.TrimSpace(opts.DeploymentTarget)
	disableHotPatch := effectiveDisableHotPatch(opts.DisableHotPatch)

	primarySources := make(map[string][]byte, len(absPaths))
	for i, abs := range absPaths {
		data, err := readSource(abs)
		if err != nil {
			return nil, fmt.Errorf("preview: read %q: %w", swiftPaths[i], err)
		}
		primarySources[abs] = data
	}

	if opts.AutoSPM {
		var spmSiblings []string
		for _, abs := range absPaths {
			ctx, err := DiscoverSPM(abs)
			if err != nil {
				return nil, err
			}
			if ctx == nil {
				continue
			}
			spmSiblings = append(spmSiblings, ctx.SiblingSources...)
			metalFiles = append(metalFiles, ctx.MetalFiles...)
			includeDirs = append(includeDirs, ctx.IncludeDirs...)
			libDirs = append(libDirs, ctx.LibDirs...)
			rpaths = append(rpaths, ctx.RPaths...)
			if deploymentTarget == "" && ctx.DeploymentTarget != "" {
				deploymentTarget = ctx.DeploymentTarget
			}
		}
		spmSiblings = dedupStrings(spmSiblings)
		if len(spmSiblings) > 0 {
			promoteWhole := opts.WholeTarget
			if !promoteWhole {
				siblingSources := make(map[string][]byte, len(spmSiblings))
				for _, s := range spmSiblings {
					abs, err := filepath.Abs(s)
					if err != nil {
						continue
					}
					if _, isPrimary := primarySet[abs]; isPrimary {
						continue
					}
					if data, err := readSource(abs); err == nil {
						siblingSources[abs] = data
					}
				}
				promoteWhole = needsWholeTargetCompile(primarySources, siblingSources)
			}
			if promoteWhole {
				for _, s := range spmSiblings {
					abs, err := filepath.Abs(s)
					if err != nil {
						return nil, fmt.Errorf("preview: resolve sibling %q: %w", s, err)
					}
					if _, isPrimary := primarySet[abs]; isPrimary {
						continue
					}
					data, err := readSource(abs)
					if err != nil {
						return nil, fmt.Errorf("preview: read sibling %q: %w", s, err)
					}
					primarySet[abs] = struct{}{}
					absPaths = append(absPaths, abs)
					primarySources[abs] = data
				}
			} else {
				depFiles = append(depFiles, spmSiblings...)
			}
		}
	}
	includeDirs = dedupStrings(includeDirs)
	frameworkDirs = dedupStrings(frameworkDirs)
	libDirs = dedupStrings(libDirs)
	rpaths = dedupStrings(rpaths)

	cacheDir := opts.CacheDir
	if cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), "swiftui-preview-cache")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("preview: create cache dir: %w", err)
	}

	var absMetalPaths []string
	var metalTag string
	var metallibPath string
	if len(metalFiles) > 0 {
		metalSeen := make(map[string]struct{}, len(metalFiles))
		metalH := sha256.New()
		_, _ = metalH.Write([]byte("swiftui-preview-metal-v1\x00"))
		_, _ = metalH.Write([]byte(metalToolchainFingerprint()))
		_, _ = metalH.Write([]byte{0})
		_, _ = metalH.Write([]byte(deploymentTarget))
		_, _ = metalH.Write([]byte{0})
		for _, dir := range includeDirs {
			_, _ = metalH.Write([]byte(dir))
			_, _ = metalH.Write([]byte{0})
		}
		for _, p := range metalFiles {
			if p == "" {
				continue
			}
			abs, err := filepath.Abs(p)
			if err != nil {
				return nil, fmt.Errorf("preview: resolve metal %q: %w", p, err)
			}
			if _, dup := metalSeen[abs]; dup {
				continue
			}
			metalSeen[abs] = struct{}{}
			data, err := readSource(abs)
			if err != nil {
				return nil, fmt.Errorf("preview: read metal %q: %w", p, err)
			}
			absMetalPaths = append(absMetalPaths, abs)
			_, _ = metalH.Write([]byte(abs))
			_, _ = metalH.Write([]byte{0})
			_, _ = metalH.Write(data)
			_, _ = metalH.Write([]byte{0})
		}
		if len(absMetalPaths) > 0 {
			metalTag = hex.EncodeToString(metalH.Sum(nil))[:16]
			metallibPath = filepath.Join(cacheDir, "metal", metalTag, "default.metallib")
			if !nonEmptyFile(metallibPath) {
				if err := compileMetallib(metalCompileConfig{
					outPath:          metallibPath,
					absMetalPaths:    absMetalPaths,
					includeDirs:      includeDirs,
					virtualFiles:     virtualAbs,
					deploymentTarget: deploymentTarget,
				}); err != nil {
					return nil, err
				}
			}
			shimPath := filepath.Join(cacheDir, "metal", metalTag, "_SwiftUIPreviewShaderLibrary.swift")
			shimSrc := []byte(shaderLibraryShimSource(metallibPath))
			if virtualAbs == nil {
				virtualAbs = make(map[string][]byte)
			}
			virtualAbs[shimPath] = shimSrc
			if len(depFiles) > 0 {
				depFiles = append(depFiles, shimPath)
			} else {
				absPaths = append(absPaths, shimPath)
				primarySet[shimPath] = struct{}{}
				primarySources[shimPath] = shimSrc
			}
		}
	}

	// Synthesize in-memory #Preview shims for legacy PreviewProvider types
	// without mutating files on disk.
	shimsByBase := make(map[string][]synthesizedShim)
	shimmedSources := make(map[string][]byte, len(absPaths))
	for _, abs := range absPaths {
		orig := primarySources[abs]
		shimmed, shims := synthesizePreviewProviderShims(string(orig), !opts.NoDebug)
		if len(shims) > 0 {
			if virtualAbs == nil {
				virtualAbs = make(map[string][]byte)
			}
			virtualAbs[abs] = []byte(shimmed)
			shimmedSources[abs] = []byte(shimmed)
			shimsByBase[filepath.Base(abs)] = shims
		} else {
			shimmedSources[abs] = orig
		}
	}

	tcFP := toolchainFingerprint()
	fileSources := make(map[string][]byte, len(absPaths)+len(depFiles))
	h := sha256.New()
	_, _ = h.Write([]byte("swiftui-preview-v5\x00"))
	_, _ = h.Write([]byte(tcFP))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(opts.ModuleName))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(opts.Salt))
	_, _ = h.Write([]byte{0})
	writeCompileFlags := func(w interface{ Write([]byte) (int, error) }) {
		flags := fmt.Sprintf("hp=%t;dbg=%t;opt=%t;sw=%t;dt=%s\x00",
			!disableHotPatch, !opts.NoDebug, opts.Optimize, opts.SuppressWarnings, deploymentTarget)
		_, _ = w.Write([]byte(flags))
	}
	writeCompileFlags(h)
	writeHashList := func(w interface{ Write([]byte) (int, error) }, label string, items []string) {
		if len(items) == 0 {
			return
		}
		_, _ = w.Write([]byte(label))
		_, _ = w.Write([]byte{0})
		for _, item := range items {
			_, _ = w.Write([]byte(item))
			_, _ = w.Write([]byte{0})
		}
	}
	writeHashList(h, "inc", includeDirs)
	writeHashList(h, "fwk", frameworkDirs)
	writeHashList(h, "lib", libDirs)
	writeHashList(h, "rpath", rpaths)
	if metalTag != "" {
		_, _ = h.Write([]byte("metal\x00" + metalTag + "\x00"))
	}

	for _, abs := range absPaths {
		fileSources[filepath.Base(abs)] = primarySources[abs]
		data := shimmedSources[abs]
		_, _ = h.Write([]byte(abs))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(data)
		_, _ = h.Write([]byte{0})
	}

	var absDepPaths []string
	var depTag string
	if len(depFiles) > 0 {
		depSeen := make(map[string]struct{}, len(depFiles))
		depH := sha256.New()
		_, _ = depH.Write([]byte("swiftui-preview-deps-v3\x00"))
		_, _ = depH.Write([]byte(tcFP))
		_, _ = depH.Write([]byte{0})
		writeCompileFlags(depH)
		writeHashList(depH, "inc", includeDirs)
		writeHashList(depH, "fwk", frameworkDirs)
		_, _ = h.Write([]byte("deps\x00"))
		for _, p := range depFiles {
			abs, err := filepath.Abs(p)
			if err != nil {
				return nil, fmt.Errorf("preview: resolve dep %q: %w", p, err)
			}
			if _, isPrimary := primarySet[abs]; isPrimary {
				continue
			}
			if _, dup := depSeen[abs]; dup {
				continue
			}
			depSeen[abs] = struct{}{}
			data, err := readSource(abs)
			if err != nil {
				return nil, fmt.Errorf("preview: read dep %q: %w", p, err)
			}
			absDepPaths = append(absDepPaths, abs)
			fileSources[filepath.Base(abs)] = data
			for _, w := range []interface{ Write([]byte) (int, error) }{h, depH} {
				_, _ = w.Write([]byte(abs))
				_, _ = w.Write([]byte{0})
				_, _ = w.Write(data)
				_, _ = w.Write([]byte{0})
			}
		}
		if len(absDepPaths) > 0 {
			depTag = hex.EncodeToString(depH.Sum(nil))[:16]
		}
	}
	tag := hex.EncodeToString(h.Sum(nil))[:16]

	modName := opts.ModuleName
	var dylibName string
	if modName == "" {
		if depTag != "" {
			modName = "PreviewDeps_" + depTag
			dylibName = "lib" + modName + "_" + tag + ".dylib"
		} else {
			modName = "PreviewMod_" + tag
			dylibName = "lib" + modName + ".dylib"
		}
	} else {
		dylibName = "lib" + modName + "_" + tag + ".dylib"
	}
	dylibPath := filepath.Join(cacheDir, dylibName)

	if _, err := os.Stat(dylibPath); err != nil {
		cfg := compileConfig{
			modName:          modName,
			dylibPath:        dylibPath,
			cacheDir:         cacheDir,
			absPaths:         absPaths,
			absDepPaths:      absDepPaths,
			includeDirs:      includeDirs,
			frameworkDirs:    frameworkDirs,
			libDirs:          libDirs,
			rpaths:           rpaths,
			virtualFiles:     virtualAbs,
			depKey:           depTag,
			jobs:             opts.Jobs,
			disableHotPatch:  disableHotPatch,
			noDebug:          opts.NoDebug,
			optimize:         opts.Optimize,
			suppressWarnings: opts.SuppressWarnings,
			deploymentTarget: deploymentTarget,
		}
		if err := compileDylib(cfg); err != nil {
			return nil, err
		}
	}

	b, err := LoadDylib(dylibPath)
	if err != nil {
		return nil, err
	}
	b.ModuleName = modName
	if metallibPath != "" {
		b.metallibPath = metallibPath
		setProcessEnv("SWIFTPREVIEW_METALLIB", metallibPath)
	}
	enrichEntries(b.entries, fileSources, shimsByBase, opts.StackSize)
	b.previewHashes = computePreviewHashes(b.entries, fileSources)
	return b, nil
}

func enrichEntries(entries []*Entry, fileSources map[string][]byte, shimsByBase map[string][]synthesizedShim, stackSize int) {
	remapped := false
	for _, e := range entries {
		e.StackSize = stackSize
		base := filepath.Base(e.FileID)
		matchedShim := false
		if shims := shimsByBase[base]; len(shims) > 0 {
			for _, s := range shims {
				if e.Line == s.ShimLine {
					e.Line = s.OrigLine
					e.Layout = s.Layout
					e.FixedWidth = s.FixedWidth
					e.FixedHeight = s.FixedHeight
					e.PreferredColorScheme = s.PreferredColorScheme
					matchedShim = true
					remapped = true
					break
				}
			}
		}
		if !matchedShim {
			if src := fileSources[base]; len(src) > 0 && e.Line > 0 {
				block := extractPreviewBlock(src, e.Line)
				meta := parsePreviewMetadata(block)
				e.Layout = meta.Layout
				e.FixedWidth = meta.FixedWidth
				e.FixedHeight = meta.FixedHeight
				e.PreferredColorScheme = meta.PreferredColorScheme
			}
		}
	}
	if remapped {
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].FileID != entries[j].FileID {
				return entries[i].FileID < entries[j].FileID
			}
			if entries[i].Line != entries[j].Line {
				return entries[i].Line < entries[j].Line
			}
			return entries[i].Column < entries[j].Column
		})
	}
}

// LoadDylib opens an already-compiled Swift dynamic library and discovers all
// SwiftUI #Preview entries via its __TEXT,__swift5_proto section.
func LoadDylib(dylibPath string) (*Bundle, error) {
	absPath, err := filepath.Abs(dylibPath)
	if err != nil {
		return nil, fmt.Errorf("preview: resolve dylib %q: %w", dylibPath, err)
	}
	rt, err := loadRuntimeSyms()
	if err != nil {
		return nil, err
	}
	handle, err := swiftgo.Open(absPath)
	if err != nil {
		return nil, fmt.Errorf("preview: open %q: %w", absPath, err)
	}

	hdr, slide, ok := findLoadedImage(rt, absPath)
	if !ok {
		return nil, fmt.Errorf("preview: loaded dyld image not found for %q", absPath)
	}
	txSyms, _ := extractTXSymbols(absPath)
	fieldLayout := extractFieldLayout(hdr, slide)
	records, err := rt.swift.DiscoverConformances(absPath, rt.previewRegistry)
	if err != nil {
		return nil, fmt.Errorf("preview: discover previews in %q: %w", absPath, err)
	}

	var entries []*Entry
	for _, rec := range records {
		typeName := rec.Name
		typeMeta := rec.Type.Pointer()
		wt := rec.WitnessTable

		var args [7]uintptr
		args[0] = typeMeta
		args[1] = wt

		w0, w1, _, _, err := swiftcall.Call(rt.thunkFileID, typeMeta, &args, 2)
		if err != nil {
			return nil, fmt.Errorf("preview: fileID for %s: %w", typeName, err)
		}
		fileID := decodeSwiftString(w0, w1)

		line, _, _, _, err := swiftcall.Call(rt.thunkLine, typeMeta, &args, 2)
		if err != nil {
			return nil, fmt.Errorf("preview: line for %s: %w", typeName, err)
		}
		col, _, _, _, err := swiftcall.Call(rt.thunkCol, typeMeta, &args, 2)
		if err != nil {
			return nil, fmt.Errorf("preview: column for %s: %w", typeName, err)
		}

		bufs := new(struct {
			preview        [72]byte
			srcExistential [5]uintptr
		})
		var pin runtime.Pinner
		pin.Pin(bufs)
		_, _, _, swiftErr, err := swiftcall.CallIndirect(
			rt.thunkMakePreview,
			typeMeta,
			uintptr(unsafe.Pointer(&bufs.preview[0])),
			&args,
			2,
		)
		if err != nil || swiftErr != 0 {
			pin.Unpin()
			return nil, fmt.Errorf("preview: makePreview %s: err=%v swiftErr=%#x", typeName, err, swiftErr)
		}

		var emptyArgs [7]uintptr
		dw0, dw1, _, _, err := swiftcall.Call(
			rt.previewDisplayName,
			uintptr(unsafe.Pointer(&bufs.preview[0])),
			&emptyArgs,
			0,
		)
		if err != nil {
			pin.Unpin()
			return nil, fmt.Errorf("preview: displayName %s: %w", typeName, err)
		}
		displayName := ""
		if dw0 != 0 || dw1 != 0 {
			displayName = decodeSwiftString(dw0, dw1)
		}

		_, _, _, _, err = swiftcall.CallIndirect(
			rt.previewSource,
			uintptr(unsafe.Pointer(&bufs.preview[0])),
			uintptr(unsafe.Pointer(&bufs.srcExistential[0])),
			&emptyArgs,
			0,
		)
		srcMeta := bufs.srcExistential[3]
		pin.Unpin()
		if err != nil {
			return nil, fmt.Errorf("preview: source %s: %w", typeName, err)
		}
		if srcMeta != rt.dpsMeta {
			continue
		}

		if displayName == "" {
			displayName = fmt.Sprintf("Preview (%s:%d)", filepath.Base(fileID), line)
		}
		entries = append(entries, &Entry{
			Name:       displayName,
			StructName: typeName,
			FileID:     fileID,
			Line:       int(line),
			Column:     int(col),
			rt:         rt,
			typeMeta:   typeMeta,
			wt:         wt,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].FileID != entries[j].FileID {
			return entries[i].FileID < entries[j].FileID
		}
		if entries[i].Line != entries[j].Line {
			return entries[i].Line < entries[j].Line
		}
		return entries[i].Column < entries[j].Column
	})

	var metallibPath string
	if cand := filepath.Join(filepath.Dir(absPath), "default.metallib"); nonEmptyFile(cand) {
		metallibPath = cand
		setProcessEnv("SWIFTPREVIEW_METALLIB", metallibPath)
	}

	return &Bundle{
		DylibPath:    absPath,
		metallibPath: metallibPath,
		entries:      entries,
		handle:       handle,
		txSyms:       txSyms,
		fieldLayout:  fieldLayout,
	}, nil
}

type runtimeSyms struct {
	dyldCount                     uintptr
	dyldName                      uintptr
	dyldHeader                    uintptr
	dyldSlide                     uintptr
	setenv                        uintptr
	swift                         *swiftruntime.Runtime
	previewRegistry               swiftruntime.Protocol
	thunkFileID                   uintptr
	thunkLine                     uintptr
	thunkCol                      uintptr
	thunkMakePreview              uintptr
	previewDisplayName            uintptr
	previewSource                 uintptr
	defaultPreviewSourceStructure uintptr
	viewPreviewBodyGetter         uintptr
	anyViewInit                   uintptr
	dpsMeta                       uintptr
}

var (
	rtOnce sync.Once
	rtVal  *runtimeSyms
	rtErr  error
)

func loadRuntimeSyms() (*runtimeSyms, error) {
	rtOnce.Do(func() {
		rtVal, rtErr = initRuntimeSyms()
	})
	return rtVal, rtErr
}

func initRuntimeSyms() (*runtimeSyms, error) {
	libSystem, err := swiftgo.Open("/usr/lib/libSystem.B.dylib")
	if err != nil {
		return nil, fmt.Errorf("preview: open libSystem: %w", err)
	}
	libDTS, err := swiftgo.Open("/System/Library/Frameworks/DeveloperToolsSupport.framework/DeveloperToolsSupport")
	if err != nil {
		return nil, fmt.Errorf("preview: open DeveloperToolsSupport: %w", err)
	}
	libSwiftUI, err := swiftgo.Open("/System/Library/Frameworks/SwiftUI.framework/SwiftUI")
	if err != nil {
		return nil, fmt.Errorf("preview: open SwiftUI: %w", err)
	}

	resolve := func(lib *swiftgo.Library, name string) (uintptr, error) {
		sym, err := lib.Resolve(name)
		if err != nil {
			return 0, fmt.Errorf("preview: resolve %s: %w", name, err)
		}
		return sym, nil
	}

	rt := &runtimeSyms{}
	type symSpec struct {
		lib  *swiftgo.Library
		name string
		dst  *uintptr
	}
	var previewRegistryMp, viewPreviewBodyMa, defaultPreviewSourceMa uintptr
	specs := []symSpec{
		{libSystem, "_dyld_image_count", &rt.dyldCount},
		{libSystem, "_dyld_get_image_name", &rt.dyldName},
		{libSystem, "_dyld_get_image_header", &rt.dyldHeader},
		{libSystem, "_dyld_get_image_vmaddr_slide", &rt.dyldSlide},
		{libSystem, "setenv", &rt.setenv},
		{libDTS, "$s21DeveloperToolsSupport15PreviewRegistryMp", &previewRegistryMp},
		{libDTS, "$s21DeveloperToolsSupport15PreviewRegistryP6fileIDSSvgZTj", &rt.thunkFileID},
		{libDTS, "$s21DeveloperToolsSupport15PreviewRegistryP4lineSivgZTj", &rt.thunkLine},
		{libDTS, "$s21DeveloperToolsSupport15PreviewRegistryP6columnSivgZTj", &rt.thunkCol},
		{libDTS, "$s21DeveloperToolsSupport15PreviewRegistryP04makeD0AA0D0VyKFZTj", &rt.thunkMakePreview},
		{libDTS, "$s21DeveloperToolsSupport7PreviewV11displayNameSSSgvg", &rt.previewDisplayName},
		{libDTS, "$s21DeveloperToolsSupport7PreviewV6sourceAA0D6Source_pvg", &rt.previewSource},
		{libDTS, "$s21DeveloperToolsSupport20DefaultPreviewSourceVMa", &defaultPreviewSourceMa},
		{libDTS, "$s21DeveloperToolsSupport20DefaultPreviewSourceV9structureAC9StructureOyx_Gvg", &rt.defaultPreviewSourceStructure},
		{libSwiftUI, "$s7SwiftUI15ViewPreviewBodyVMa", &viewPreviewBodyMa},
		{libSwiftUI, "$s7SwiftUI15ViewPreviewBodyV4bodyAA0C0_pvg", &rt.viewPreviewBodyGetter},
		{libSwiftUI, "$s7SwiftUI7AnyViewVyACxcAA0D0RzlufC", &rt.anyViewInit},
	}
	for _, s := range specs {
		sym, err := resolve(s.lib, s.name)
		if err != nil {
			return nil, err
		}
		*s.dst = sym
	}

	rt.previewRegistry = swiftruntime.ProtocolFromPointer(previewRegistryMp)
	rt.swift, err = swiftruntime.Open()
	if err != nil {
		return nil, fmt.Errorf("preview: open swift runtime: %w", err)
	}

	vpbMeta, err := callC(viewPreviewBodyMa, 0)
	if err != nil {
		return nil, fmt.Errorf("preview: ViewPreviewBody metadata: %w", err)
	}
	rt.dpsMeta, err = callC(defaultPreviewSourceMa, 0, vpbMeta)
	if err != nil {
		return nil, fmt.Errorf("preview: DefaultPreviewSource metadata: %w", err)
	}
	return rt, nil
}

func findLoadedImage(rt *runtimeSyms, absPath string) (uintptr, int64, bool) {
	nRaw, err := callC(rt.dyldCount)
	if err != nil {
		return 0, 0, false
	}
	nImages := uint32(nRaw)
	base := filepath.Base(absPath)
	realPath, _ := filepath.EvalSymlinks(absPath)

	for i := uint32(0); i < nImages; i++ {
		namePtr, err := callC(rt.dyldName, uintptr(i))
		if err != nil || namePtr == 0 {
			continue
		}
		name := cstrPtr(namePtr)
		if name == absPath || (realPath != "" && name == realPath) || strings.HasSuffix(name, "/"+base) {
			hdr, err1 := callC(rt.dyldHeader, uintptr(i))
			slide, err2 := callC(rt.dyldSlide, uintptr(i))
			if err1 == nil && err2 == nil && hdr != 0 {
				return hdr, int64(slide), true
			}
		}
	}
	return 0, 0, false
}

type machHeader64 struct {
	Magic      uint32
	CPUType    int32
	CPUSubtype int32
	FileType   uint32
	NCmds      uint32
	SizeOfCmds uint32
	Flags      uint32
	Reserved   uint32
}

type loadCommand struct {
	Cmd     uint32
	CmdSize uint32
}

type segmentCommand64 struct {
	Cmd      uint32
	CmdSize  uint32
	SegName  [16]byte
	VMAddr   uint64
	VMSize   uint64
	FileOff  uint64
	FileSize uint64
	MaxProt  int32
	InitProt int32
	NSects   uint32
	Flags    uint32
}

type section64 struct {
	SectName  [16]byte
	SegName   [16]byte
	Addr      uint64
	Size      uint64
	Offset    uint32
	Align     uint32
	RelOff    uint32
	NReloc    uint32
	Flags     uint32
	Reserved1 uint32
	Reserved2 uint32
	Reserved3 uint32
}

// unsafePtr converts a non-Go C/Mach-O/Swift metadata address into an
// unsafe.Pointer. All callers pass addresses inside dyld-mapped Mach-O images
// or Swift runtime metadata that are never managed by the Go GC.
func unsafePtr(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

func findSection(header uintptr, slide int64, segName, sectName string) (uintptr, uint64, bool) {
	hdr := (*machHeader64)(unsafePtr(header))
	if hdr.Magic != 0xfeedfacf {
		return 0, 0, false
	}
	cursor := header + unsafe.Sizeof(machHeader64{})
	for i := uint32(0); i < hdr.NCmds; i++ {
		lc := (*loadCommand)(unsafePtr(cursor))
		if lc.Cmd == 0x19 { // LC_SEGMENT_64
			seg := (*segmentCommand64)(unsafePtr(cursor))
			if cstr16(seg.SegName) == segName {
				sectCursor := cursor + unsafe.Sizeof(segmentCommand64{})
				for j := uint32(0); j < seg.NSects; j++ {
					sect := (*section64)(unsafePtr(sectCursor))
					if cstr16(sect.SectName) == sectName {
						return uintptr(int64(sect.Addr) + slide), sect.Size, true
					}
					sectCursor += unsafe.Sizeof(section64{})
				}
			}
		}
		cursor += uintptr(lc.CmdSize)
	}
	return 0, 0, false
}

func callC(fn uintptr, args ...uintptr) (uintptr, error) {
	var a [7]uintptr
	copy(a[:], args)
	r0, _, _, _, err := swiftcall.Call(fn, 0, &a, len(args))
	return r0, err
}

// setProcessEnv updates both Go's environment map and libc's environ so
// Foundation ProcessInfo.processInfo.environment in loaded Swift dylibs
// observes the updated value without cgo.
func setProcessEnv(key, val string) {
	_ = os.Setenv(key, val)
	rt, err := loadRuntimeSyms()
	if err != nil || rt.setenv == 0 {
		return
	}
	k := append([]byte(key), 0)
	v := append([]byte(val), 0)
	var pin runtime.Pinner
	pin.Pin(&k[0])
	pin.Pin(&v[0])
	defer pin.Unpin()
	_, _ = callC(rt.setenv, uintptr(unsafe.Pointer(&k[0])), uintptr(unsafe.Pointer(&v[0])), 1)
}

func decodeSwiftString(w0, w1 uintptr) string {
	s := swiftstring.String{CountAndFlags: uint64(w0), Object: w1}
	defer func() { _ = s.Release() }()
	out, err := s.UTF8()
	if err != nil {
		return ""
	}
	return out
}

func projectExistential(container *[5]uintptr) unsafe.Pointer {
	meta := container[3]
	vwt := *(*uintptr)(unsafePtr(meta - 8))
	flags := *(*uint32)(unsafePtr(vwt + 80))
	const isNonInline = 0x00020000
	if (flags & isNonInline) == 0 {
		return unsafe.Pointer(&container[0])
	}
	box := container[0]
	alignMask := uintptr(flags & 0xff)
	valOff := (16 + alignMask) &^ alignMask
	return unsafePtr(box + valOff)
}

func cstr16(b [16]byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b[:])
}

func cstrPtr(p uintptr) string {
	if p == 0 {
		return ""
	}
	var out []byte
	for i := uintptr(0); i < 4096; i++ {
		b := *(*byte)(unsafePtr(p + i))
		if b == 0 {
			break
		}
		out = append(out, b)
	}
	return string(out)
}

func relPtr(base uintptr) uintptr {
	off := *(*int32)(unsafePtr(base))
	if off == 0 {
		return 0
	}
	return uintptr(int64(base) + int64(off))
}
