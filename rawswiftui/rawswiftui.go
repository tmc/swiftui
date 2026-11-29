//go:build darwin && arm64

package rawswiftui

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

const anyViewMetadataSym = "$s7SwiftUI7AnyViewVMa"

// Artifact describes a compiled companion dynamic library produced by
// [Compiler.Compile].
type Artifact struct {
	ModuleName  string
	Symbol      string
	DylibPath   string
	DylibBytes  int64
	DiskHit     bool
	CompileTime time.Duration
}

// Compiler compiles inline SwiftUI view bodies into SHA-256-cached companion
// dynamic libraries.
type Compiler struct {
	cacheDir string
	mu       sync.Mutex
}

// NewCompiler returns a Compiler storing compiled .dylib artifacts in cacheDir.
// If cacheDir is empty, a subdirectory under os.TempDir is used.
func NewCompiler(cacheDir string) (*Compiler, error) {
	if cacheDir == "" {
		cacheDir = filepath.Join(os.TempDir(), "swiftui-rawswiftui-cache")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("rawswiftui: create cache dir: %w", err)
	}
	return &Compiler{cacheDir: cacheDir}, nil
}

// Compile compiles swiftBody (with optional additional Swift module imports)
// into a cached dynamic library and returns its [Artifact] metadata.
func (c *Compiler) Compile(imports []string, swiftBody string) (Artifact, error) {
	if c == nil {
		return Artifact{}, errors.New("rawswiftui: nil compiler")
	}
	if strings.TrimSpace(swiftBody) == "" {
		return Artifact{}, errors.New("rawswiftui: empty swiftBody")
	}

	source := wrapSwiftBody(imports, swiftBody)
	sum := sha256.Sum256([]byte(source))
	// Encode 8 hash bytes as 16 lowercase [a-p] letters so the module name has
	// no digit/case word-substitution boundaries, yielding a deterministic
	// mangled symbol that resolves directly via O(1) dlsym without scanning
	// SwiftUI.framework's export trie.
	tag := encodeAlphaTag(sum[:8])
	modName := "rv_" + tag
	mangledSym := fmt.Sprintf("$s%d%s12_makeRawView7SwiftUI03AnyE0VyF", len(modName), modName)
	dylibPath := filepath.Join(c.cacheDir, "lib"+modName+".dylib")

	art := Artifact{
		ModuleName: modName,
		Symbol:     mangledSym,
		DylibPath:  dylibPath,
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	start := time.Now()
	if info, err := os.Stat(dylibPath); err == nil && info.Size() > 0 {
		art.DiskHit = true
		art.DylibBytes = info.Size()
		art.CompileTime = time.Since(start)
		return art, nil
	}

	if err := compileSwiftDylib(c.cacheDir, modName, source, dylibPath); err != nil {
		return art, err
	}
	info, err := os.Stat(dylibPath)
	if err != nil {
		return art, fmt.Errorf("rawswiftui: stat compiled dylib: %w", err)
	}
	art.DylibBytes = info.Size()
	art.CompileTime = time.Since(start)
	return art, nil
}

// View returns a [swiftui.View] backed by the inline SwiftUI view expression
// swiftBody. The snippet is compiled on first materialization into c's cache
// and attached to SwiftUI's shared [swiftgo.Library] via AttachCompanionImage.
func (c *Compiler) View(swiftBody string) swiftui.View {
	return c.ViewWithImports(nil, swiftBody)
}

// ViewWithImports behaves like [Compiler.View] and adds extra Swift module
// imports (for example, "Charts") before "import SwiftUI".
func (c *Compiler) ViewWithImports(imports []string, swiftBody string) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		art, err := c.Compile(imports, swiftBody)
		if err != nil {
			return nil, err
		}
		return materializeDylibView(s, art.DylibPath, art.Symbol, nil)
	})
}

var (
	defaultOnce     sync.Once
	defaultCompiler *Compiler
	defaultErr      error
)

func getDefaultCompiler() (*Compiler, error) {
	defaultOnce.Do(func() {
		defaultCompiler, defaultErr = NewCompiler("")
	})
	return defaultCompiler, defaultErr
}

// View compiles swiftBody using the process-wide default cache and returns a
// [swiftui.View] that composes with any other SwiftUI views.
func View(swiftBody string) swiftui.View {
	return ViewWithImports(nil, swiftBody)
}

// ViewWithImports compiles swiftBody with additional Swift module imports
// using the process-wide default cache.
func ViewWithImports(imports []string, swiftBody string) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		c, err := getDefaultCompiler()
		if err != nil {
			return nil, err
		}
		art, err := c.Compile(imports, swiftBody)
		if err != nil {
			return nil, err
		}
		return materializeDylibView(s, art.DylibPath, art.Symbol, nil)
	})
}

// Arg represents one or more ABI arguments passed to a Swift companion factory
// function invoked by [Dylib].
type Arg struct {
	encode func(s *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error)
}

// StringArg passes a Swift String argument (bridged via swiftstring.FromUTF8).
func StringArg(v string) Arg {
	return Arg{encode: func(s *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if nextReg+2 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: StringArg exceeds arm64 register limit x0..x7")
		}
		ss, err := swiftstring.FromUTF8(v)
		if err != nil {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: encode StringArg: %w", err)
		}
		s.Track(closerFunc(func() error { return ss.Release() }))
		spec := swiftcall.ArgSpec{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg, Count: 2, Stack: -1}
		arg := swiftgo.RawArg(swiftcall.Arg{Lo: uintptr(ss.CountAndFlags), Hi: ss.Object, Kind: swiftcall.KindInt})
		return []swiftcall.ArgSpec{spec}, []swiftgo.CallArg{arg}, nil, nextReg + 2, nil
	}}
}

// IntArg passes a Swift Int argument.
func IntArg(v int) Arg {
	return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if nextReg+1 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: IntArg exceeds arm64 register limit x0..x7")
		}
		spec := swiftcall.ArgSpec{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg, Count: 1, Stack: -1}
		arg := swiftgo.RawArg(swiftcall.Arg{Lo: uintptr(v), Kind: swiftcall.KindInt})
		return []swiftcall.ArgSpec{spec}, []swiftgo.CallArg{arg}, nil, nextReg + 1, nil
	}}
}

// BoolArg passes a Swift Bool argument.
func BoolArg(v bool) Arg {
	return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if nextReg+1 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BoolArg exceeds arm64 register limit x0..x7")
		}
		var raw uintptr
		if v {
			raw = 1
		}
		spec := swiftcall.ArgSpec{Kind: swiftcall.KindInt, Width: 1, Align: 1, Reg: nextReg, Count: 1, Stack: -1}
		arg := swiftgo.RawArg(swiftcall.Arg{Lo: raw, Kind: swiftcall.KindInt})
		return []swiftcall.ArgSpec{spec}, []swiftgo.CallArg{arg}, nil, nextReg + 1, nil
	}}
}

// BindInt passes a pair of escaping @Sendable Swift closures:
//
//	get: @escaping @Sendable () -> Int
//	set: @escaping @Sendable (Int) -> Void
//
// suitable for constructing SwiftUI.Binding<Int>(get:set:) inside a companion
// Swift view factory.
func BindInt(get func() int, set func(int)) Arg {
	return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if get == nil || set == nil {
			return nil, nil, nil, nextReg, errors.New("rawswiftui: BindInt requires non-nil get and set")
		}
		if nextReg+4 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindInt exceeds arm64 register limit x0..x7")
		}
		getCl, err := swiftclosure.LendEscapingIntFunc(get)
		if err != nil {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindInt getter: %w", err)
		}

		setCl, err := swiftclosure.LendEscapingFrameFunc(func(f *swiftclosure.Frame) error {
			set(int(f.X[0]))
			return nil
		}, nil)
		if err != nil {
			_ = getCl.Close()
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindInt setter: %w", err)
		}

		specs := []swiftcall.ArgSpec{
			{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg, Count: 2, Stack: -1},
			{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg + 2, Count: 2, Stack: -1},
		}
		args := []swiftgo.CallArg{
			swiftgo.RawArg(swiftcall.Arg{Lo: getCl.Function(), Hi: getCl.Context(), Kind: swiftcall.KindInt}),
			swiftgo.RawArg(swiftcall.Arg{Lo: setCl.Function(), Hi: setCl.Context(), Kind: swiftcall.KindInt}),
		}
		return specs, args, []*swiftclosure.Escaping{getCl, setCl}, nextReg + 4, nil
	}}
}

// BindStateInt binds a [swiftui.State] int for two-way SwiftUI Binding<Int>
// bridging via [BindInt].
func BindStateInt(st *swiftui.State[int]) Arg {
	if st == nil {
		return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
			return nil, nil, nil, nextReg, errors.New("rawswiftui: nil State[int]")
		}}
	}
	return BindInt(st.Peek, st.Set)
}

// BindBool passes a pair of escaping @Sendable Swift closures:
//
//	get: @escaping @Sendable () -> Bool
//	set: @escaping @Sendable (Bool) -> Void
//
// suitable for constructing SwiftUI.Binding<Bool>(get:set:).
func BindBool(get func() bool, set func(bool)) Arg {
	return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if get == nil || set == nil {
			return nil, nil, nil, nextReg, errors.New("rawswiftui: BindBool requires non-nil get and set")
		}
		if nextReg+4 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindBool exceeds arm64 register limit x0..x7")
		}
		getCl, err := swiftclosure.LendEscapingIntFunc(func() int {
			if get() {
				return 1
			}
			return 0
		})
		if err != nil {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindBool getter: %w", err)
		}

		setCl, err := swiftclosure.LendEscapingFrameFunc(func(f *swiftclosure.Frame) error {
			set((f.X[0] & 1) != 0)
			return nil
		}, nil)
		if err != nil {
			_ = getCl.Close()
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: BindBool setter: %w", err)
		}

		specs := []swiftcall.ArgSpec{
			{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg, Count: 2, Stack: -1},
			{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg + 2, Count: 2, Stack: -1},
		}
		args := []swiftgo.CallArg{
			swiftgo.RawArg(swiftcall.Arg{Lo: getCl.Function(), Hi: getCl.Context(), Kind: swiftcall.KindInt}),
			swiftgo.RawArg(swiftcall.Arg{Lo: setCl.Function(), Hi: setCl.Context(), Kind: swiftcall.KindInt}),
		}
		return specs, args, []*swiftclosure.Escaping{getCl, setCl}, nextReg + 4, nil
	}}
}

// BindStateBool binds a [swiftui.State] bool for two-way SwiftUI Binding<Bool>
// bridging via [BindBool].
func BindStateBool(st *swiftui.State[bool]) Arg {
	if st == nil {
		return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
			return nil, nil, nil, nextReg, errors.New("rawswiftui: nil State[bool]")
		}}
	}
	return BindBool(st.Peek, st.Set)
}

// Action passes an escaping @MainActor () -> Void Swift closure argument.
func Action(fn func()) Arg {
	return Arg{encode: func(_ *viewcore.Scope, nextReg int) ([]swiftcall.ArgSpec, []swiftgo.CallArg, []*swiftclosure.Escaping, int, error) {
		if fn == nil {
			return nil, nil, nil, nextReg, errors.New("rawswiftui: nil Action callback")
		}
		if nextReg+2 > 8 {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: Action exceeds arm64 register limit x0..x7")
		}
		cl, err := swiftclosure.LendEscapingFrameFunc(func(_ *swiftclosure.Frame) error {
			fn()
			return nil
		}, nil)
		if err != nil {
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: Action closure: %w", err)
		}
		if err := cl.SetMainActorIsolation(); err != nil {
			_ = cl.Close()
			return nil, nil, nil, nextReg, fmt.Errorf("rawswiftui: Action main-actor isolation: %w", err)
		}

		spec := swiftcall.ArgSpec{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: nextReg, Count: 2, Stack: -1}
		arg := swiftgo.RawArg(swiftcall.Arg{Lo: cl.Function(), Hi: cl.Context(), Kind: swiftcall.KindInt})
		return []swiftcall.ArgSpec{spec}, []swiftgo.CallArg{arg}, []*swiftclosure.Escaping{cl}, nextReg + 2, nil
	}}
}

// Dylib attaches the pre-compiled companion dynamic library at dylibPath to
// SwiftUI's shared [swiftgo.Library] via AttachCompanionImage, invokes symbol
// (which must return SwiftUI.AnyView directly), and returns the resulting
// [swiftui.View].
func Dylib(dylibPath, symbol string, args ...Arg) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		return materializeDylibView(s, dylibPath, symbol, args)
	})
}

func materializeDylibView(s *viewcore.Scope, dylibPath, symbol string, args []Arg) (swiftuibind.View, error) {
	if s == nil || s.SwiftLibrary() == nil {
		return nil, errors.New("rawswiftui: nil SwiftUI library scope")
	}
	if strings.TrimSpace(dylibPath) == "" {
		return nil, errors.New("rawswiftui: empty dylibPath")
	}
	if strings.TrimSpace(symbol) == "" {
		return nil, errors.New("rawswiftui: empty symbol")
	}

	absPath, err := filepath.Abs(dylibPath)
	if err != nil {
		return nil, fmt.Errorf("rawswiftui: resolve %q: %w", dylibPath, err)
	}
	lib := s.SwiftLibrary()
	if err := lib.AttachCompanionImage(absPath); err != nil {
		return nil, fmt.Errorf("rawswiftui: attach companion %q: %w", absPath, err)
	}

	var argSpecs []swiftcall.ArgSpec
	var callArgs []swiftgo.CallArg
	var closures []*swiftclosure.Escaping
	closeClosures := func() {
		for _, cl := range closures {
			_ = cl.Close()
		}
	}
	nextReg := 0
	for i, a := range args {
		if a.encode == nil {
			closeClosures()
			return nil, fmt.Errorf("rawswiftui: arg %d is zero-valued", i)
		}
		specs, cargs, cls, reg, err := a.encode(s, nextReg)
		if err != nil {
			closeClosures()
			return nil, err
		}
		argSpecs = append(argSpecs, specs...)
		callArgs = append(callArgs, cargs...)
		closures = append(closures, cls...)
		nextReg = reg
	}

	plan := swiftcall.Plan{
		Symbol: symbol,
		Args:   argSpecs,
		Result: swiftcall.ResultSpec{
			Kind:  swiftcall.ResultInt,
			Reg:   0,
			Count: 1,
		},
	}
	val, err := lib.CallDirectValue(plan, anyViewMetadataSym, 8, callArgs...)
	if err != nil {
		closeClosures()
		return nil, fmt.Errorf("rawswiftui: call %s: %w", symbol, err)
	}
	// Hand ownership of escaping closures to Swift ARC so Binding/Action
	// callbacks remain live after Scope.Close() and are reclaimed automatically
	// when SwiftUI releases the view.
	for _, cl := range closures {
		cl.Detach()
	}
	anyView, err := s.Lib().AnyView().AdoptSwiftValue(val)
	if err != nil {
		_ = val.Close()
		return nil, fmt.Errorf("rawswiftui: adopt AnyView: %w", err)
	}
	s.Track(anyView)
	return anyView, nil
}

type closerFunc func() error

func (f closerFunc) Close() error { return f() }

func encodeAlphaTag(b []byte) string {
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = 'a' + (v >> 4)
		out[i*2+1] = 'a' + (v & 0x0f)
	}
	return string(out)
}

func wrapSwiftBody(imports []string, body string) string {
	var b strings.Builder
	seenSwiftUI := false
	for _, imp := range imports {
		imp = strings.TrimSpace(imp)
		if imp == "" {
			continue
		}
		if imp == "SwiftUI" {
			seenSwiftUI = true
		}
		b.WriteString("import ")
		b.WriteString(imp)
		b.WriteByte('\n')
	}
	if !seenSwiftUI {
		b.WriteString("import SwiftUI\n")
	}
	b.WriteString("\n@MainActor\npublic func _makeRawView() -> AnyView {\n    AnyView(\n")
	b.WriteString(body)
	b.WriteString("\n    )\n}\n")
	return b.String()
}

func compileSwiftDylib(cacheDir, modName, source, dylibPath string) error {
	srcFile, err := os.CreateTemp(cacheDir, modName+"-*.swift")
	if err != nil {
		return fmt.Errorf("rawswiftui: create temp source: %w", err)
	}
	srcPath := srcFile.Name()
	defer func() { _ = os.Remove(srcPath) }()

	if _, err := srcFile.WriteString(source); err != nil {
		_ = srcFile.Close()
		return fmt.Errorf("rawswiftui: write temp source: %w", err)
	}
	if err := srcFile.Close(); err != nil {
		return fmt.Errorf("rawswiftui: close temp source: %w", err)
	}

	tmpDylib := dylibPath + fmt.Sprintf(".tmp-%d", os.Getpid())
	defer func() { _ = os.Remove(tmpDylib) }()

	cmd := exec.Command(
		"swiftc",
		"-Onone",
		"-emit-library",
		"-module-name", modName,
		"-o", tmpDylib,
		srcPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return fmt.Errorf("rawswiftui: swiftc %s failed: %w", modName, err)
		}
		return fmt.Errorf("rawswiftui: swiftc %s failed: %w\n%s", modName, err, msg)
	}
	if err := os.Rename(tmpDylib, dylibPath); err != nil {
		return fmt.Errorf("rawswiftui: install dylib: %w", err)
	}
	return nil
}
