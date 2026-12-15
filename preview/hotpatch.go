//go:build darwin && arm64

package preview

import (
	"crypto/sha256"
	"debug/macho"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/internal/viewcore"
)

type fieldSig struct {
	name  string
	flags uint32
	typ   string
}

// CanHotPatch reports whether next can be hot-patched in place onto b without
// recreating SwiftUI's view identity (preserving @State across reloads).
//
// Hot patching is safe when both bundles share the same Swift module name,
// declare identical stored-property layouts across all non-macro types, and
// expose the same set of #Preview blocks in the same order.
func (b *Bundle) CanHotPatch(next *Bundle) bool {
	if b == nil || next == nil {
		return false
	}
	if b.ModuleName == "" || b.ModuleName != next.ModuleName {
		return false
	}
	if b.metallibPath != next.metallibPath {
		return false
	}
	if b.handle == nil || next.handle == nil || len(b.txSyms) == 0 {
		return false
	}
	if len(b.entries) != len(next.entries) {
		return false
	}
	for i := range b.entries {
		if b.entries[i].Name != next.entries[i].Name || b.entries[i].FileID != next.entries[i].FileID {
			return false
		}
	}
	if len(b.previewHashes) != len(next.previewHashes) {
		return false
	}
	for i := range b.previewHashes {
		if b.previewHashes[i] == "" || b.previewHashes[i] != next.previewHashes[i] {
			return false
		}
	}
	return fieldLayoutsEqual(b.fieldLayout, next.fieldLayout)
}

// ApplyHotPatch updates b's implicit-dynamic TX function pointer slots in place
// to point at the newly compiled implementations in next, keeping next mapped
// for the lifetime of b. Call [InvalidateAllGraphs] afterward so SwiftUI
// re-evaluates patched View.body implementations while preserving @State.
func (b *Bundle) ApplyHotPatch(next *Bundle) (int, error) {
	if !b.CanHotPatch(next) {
		return 0, fmt.Errorf("preview: bundles are not compatible for hot patch")
	}
	patched := 0
	for _, txSym := range b.txSyms {
		fnSym := strings.TrimSuffix(txSym, "TX")
		baseTX, err := b.handle.Resolve(txSym)
		if err != nil || baseTX == 0 {
			continue
		}
		patchFn, err := next.handle.Resolve(fnSym)
		if err != nil || patchFn == 0 {
			continue
		}
		*(*uintptr)(unsafePtr(baseTX)) = patchFn
		patched++
	}
	if patched > 0 {
		b.patches = append(b.patches, next.handle)
		// Keep sidebar source locations fresh when edits above a #Preview
		// shifted its line/column without changing the #Preview closure itself.
		for i := range b.entries {
			b.entries[i].Line = next.entries[i].Line
			b.entries[i].Column = next.entries[i].Column
		}
	}
	return patched, nil
}

// computePreviewHashes hashes the brace-balanced source slice of each #Preview
// block so edits inside a #Preview closure (which TX patching intentionally
// skips) force a clean full reload while edits inside View structs still
// hot-patch in place.
func computePreviewHashes(entries []*Entry, fileSources map[string][]byte) []string {
	if len(entries) == 0 {
		return nil
	}
	hashes := make([]string, len(entries))
	for i, e := range entries {
		src := fileSources[filepath.Base(e.FileID)]
		if len(src) == 0 || e.Line <= 0 {
			continue
		}
		block := extractPreviewBlock(src, e.Line)
		if block == "" {
			continue
		}
		sum := sha256.Sum256([]byte(block))
		hashes[i] = hex.EncodeToString(sum[:16])
	}
	return hashes
}

// extractPreviewBlock returns the brace-balanced source text starting at 1-based
// startLine through the matching closing '}' of the #Preview closure.
func extractPreviewBlock(src []byte, startLine int) string {
	// Find byte offset of startLine.
	line := 1
	off := 0
	for off < len(src) && line < startLine {
		if src[off] == '\n' {
			line++
		}
		off++
	}
	if line != startLine || off >= len(src) {
		return ""
	}
	depth := 0
	seenOpen := false
	inStr := false
	inLineComment := false
	inBlockComment := false
	for i := off; i < len(src); i++ {
		c := src[i]
		if inLineComment {
			if c == '\n' {
				inLineComment = false
			}
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if inStr {
			if c == '\\' && i+1 < len(src) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLineComment = true
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		if c == '"' {
			inStr = true
			continue
		}
		if c == '{' {
			depth++
			seenOpen = true
		} else if c == '}' && seenOpen {
			depth--
			if depth == 0 {
				return string(src[off : i+1])
			}
		}
	}
	return string(src[off:])
}

// InvalidateAllGraphs invalidates SwiftUI's AttributeGraph values on all open
// application windows so hot-patched View.body implementations re-evaluate
// without resetting @State storage.
func InvalidateAllGraphs() error {
	gs, err := loadGraphSyms()
	if err != nil {
		return err
	}
	selNeedsLayout := objc.RegisterName("setNeedsLayout:")
	selLayoutNow := objc.RegisterName("layoutSubtreeIfNeeded")
	viewcore.ForEachHostingView(func(hv uintptr) {
		var empty [7]uintptr
		viewGraph, _, _, _, err := swiftcall.Call(gs.hostingViewGraph, hv, &empty, 0)
		if err != nil || viewGraph == 0 {
			return
		}
		agGraph, _, _, _, err := swiftcall.Call(gs.graphHostGraph, viewGraph, &empty, 0)
		if err != nil || agGraph == 0 {
			return
		}
		_, _ = callC(gs.agInvalidateAll, agGraph)
		_, _ = callC(gs.agSetNeedsUpdate, agGraph)
		objc.ID(hv).Send(selNeedsLayout, true)
		objc.ID(hv).Send(selLayoutNow)
	})
	return nil
}

type graphSyms struct {
	hostingViewGraph uintptr
	graphHostGraph   uintptr
	agInvalidateAll  uintptr
	agSetNeedsUpdate uintptr
}

var (
	gsOnce sync.Once
	gsVal  *graphSyms
	gsErr  error
)

func loadGraphSyms() (*graphSyms, error) {
	gsOnce.Do(func() {
		gsVal, gsErr = initGraphSyms()
	})
	return gsVal, gsErr
}

func initGraphSyms() (*graphSyms, error) {
	libSwiftUI, err := swiftgo.Open("/System/Library/Frameworks/SwiftUI.framework/SwiftUI")
	if err != nil {
		return nil, fmt.Errorf("preview: open SwiftUI: %w", err)
	}
	libSwiftUICore, err := swiftgo.Open("/System/Library/Frameworks/SwiftUICore.framework/SwiftUICore")
	if err != nil {
		return nil, fmt.Errorf("preview: open SwiftUICore: %w", err)
	}
	libAG, err := swiftgo.Open("/System/Library/PrivateFrameworks/AttributeGraph.framework/AttributeGraph")
	if err != nil {
		return nil, fmt.Errorf("preview: open AttributeGraph: %w", err)
	}
	gs := &graphSyms{}
	specs := []struct {
		lib  *swiftgo.Library
		name string
		dst  *uintptr
	}{
		{libSwiftUI, "$s7SwiftUI13NSHostingViewC9viewGraphAA0dF0Cvg", &gs.hostingViewGraph},
		{libSwiftUICore, "$s7SwiftUI9GraphHostC5graphSo10AGGraphRefavg", &gs.graphHostGraph},
		{libAG, "AGGraphInvalidateAllValues", &gs.agInvalidateAll},
		{libAG, "AGGraphSetNeedsUpdate", &gs.agSetNeedsUpdate},
	}
	for _, s := range specs {
		sym, err := s.lib.Resolve(s.name)
		if err != nil {
			return nil, fmt.Errorf("preview: resolve %s: %w", s.name, err)
		}
		*s.dst = sym
	}
	return gs, nil
}

func extractTXSymbols(dylibPath string) ([]string, error) {
	f, err := macho.Open(dylibPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if f.Symtab == nil {
		return nil, nil
	}
	var out []string
	for _, sym := range f.Symtab.Syms {
		// Defined external symbols have N_EXT (0x01) set and Sect != 0.
		if (sym.Type&0x01) == 0 || sym.Sect == 0 {
			continue
		}
		name := strings.TrimPrefix(sym.Name, "_")
		if !strings.HasSuffix(name, "TX") {
			continue
		}
		if isPreviewMacroSymbol(name) {
			continue
		}
		out = append(out, name)
	}
	return out, nil
}

func isPreviewMacroSymbol(name string) bool {
	return strings.Contains(name, "fMf_") || strings.Contains(name, "PreviewRegistry")
}

// extractFieldLayout parses __TEXT,__swift5_fieldmd to capture every non-macro
// type's stored-property layout for hot-patch safety checks.
func extractFieldLayout(hdr uintptr, slide int64) map[string][]fieldSig {
	addr, size, ok := findSection(hdr, slide, "__TEXT", "__swift5_fieldmd")
	if !ok || size == 0 {
		return nil
	}
	out := make(map[string][]fieldSig)
	end := addr + uintptr(size)
	cur := addr
	for cur+16 <= end {
		typeNamePtr := relPtr(cur)
		// +4 is superclass relptr, +8 is kind (uint16)
		recSize := uintptr(*(*uint16)(unsafePtr(cur + 10)))
		numFields := uintptr(*(*uint32)(unsafePtr(cur + 12)))
		if recSize == 0 {
			recSize = 12
		}
		nextCur := cur + 16 + numFields*recSize
		if nextCur > end || nextCur <= cur {
			break
		}
		typeKey := decodeSymbolicName(typeNamePtr)
		if typeKey != "" && !isPreviewMacroSymbol(typeKey) {
			fields := make([]fieldSig, 0, numFields)
			for i := uintptr(0); i < numFields; i++ {
				rec := cur + 16 + i*recSize
				flags := *(*uint32)(unsafePtr(rec))
				fTypePtr := relPtr(rec + 4)
				fNamePtr := relPtr(rec + 8)
				fields = append(fields, fieldSig{
					name:  cstrPtr(fNamePtr),
					flags: flags,
					typ:   decodeSymbolicName(fTypePtr),
				})
			}
			out[typeKey] = fields
		}
		cur = nextCur
	}
	return out
}

// decodeSymbolicName converts a Swift symbolic mangled type name in
// __swift5_fieldmd into a normalized string that is stable across dylib loads
// (resolving relative/indirect symbolic references to nominal type names).
func decodeSymbolicName(p uintptr) string {
	if p == 0 {
		return ""
	}
	var b strings.Builder
	for i := uintptr(0); i < 512; {
		ch := *(*byte)(unsafePtr(p + i))
		if ch == 0 {
			break
		}
		switch {
		case ch >= 0x01 && ch <= 0x17:
			// 4-byte relative symbolic reference.
			refAddr := p + i + 1
			off := *(*int32)(unsafePtr(refAddr))
			target := uintptr(int64(refAddr) + int64(off))
			switch ch {
			case 1: // Direct context descriptor.
				// Only nominal types and protocols have a name at offset 8.
				switch *(*uint32)(unsafePtr(target)) & 0x1f {
				case 3, 16, 17, 18:
					if name := relPtr(target + 8); name != 0 {
						fmt.Fprintf(&b, "{1:%s}", cstrPtr(name))
						break
					}
					fallthrough
				default:
					fmt.Fprintf(&b, "{context:%x}", target)
				}
			case 2: // Imported context. Compare its identity across loads.
				fmt.Fprintf(&b, "{2:%x}", *(*uintptr)(unsafePtr(target)))
			default:
				// Accessors, ObjC protocols and other symbolic references
				// are not nominal descriptors. A bundle-local identity
				// conservatively forces a reload instead of a hot patch.
				fmt.Fprintf(&b, "{ref:%x:%x}", ch, refAddr)
			}
			i += 5
		case ch >= 0x18 && ch <= 0x1f:
			// 8-byte absolute symbolic reference.
			fmt.Fprintf(&b, "{abs:%x}", p+i)
			i += 9
		default:
			b.WriteByte(ch)
			i++
		}
	}
	return b.String()
}

func fieldLayoutsEqual(a, b map[string][]fieldSig) bool {
	if len(a) != len(b) {
		return false
	}
	for k, fa := range a {
		fb, ok := b[k]
		if !ok || len(fa) != len(fb) {
			return false
		}
		for i := range fa {
			if fa[i] != fb[i] {
				return false
			}
		}
	}
	return true
}
