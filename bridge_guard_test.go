package swiftui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestRootBridgeCallGuards(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	// These functions own initialization or run only after a registered
	// native callback or retained handle has been published.
	owners := map[string]bool{
		"lib.go:loadBridge": true, "lib.go:setUnavailableStubs": true,
		"lib.go:release": true,
		"callback.go:viewBuilderCallbackTrampoline":      true,
		"callback.go:viewBuilderCallbackTrampolineFloat": true,
		"callback.go:geometryBuilderTrampoline":          true,
	}
	var uses int
	for _, entry := range files {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var bridge, guard token.Pos
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if id, ok := x.Fun.(*ast.Ident); ok && guard == token.NoPos {
						switch id.Name {
						case "ensureBridge", "requireBridge", "Err", "ensureCanvasFuncs":
							guard = x.Pos()
						}
					}
					if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "_SUIViewFont" {
						call, ok := x.Args[1].(*ast.CallExpr)
						if !ok {
							t.Errorf("%s %s passes an unresolved font to Swift", fset.Position(x.Pos()), fn.Name.Name)
						} else if sel, ok := call.Fun.(*ast.SelectorExpr); !ok || sel.Sel.Name != "nativePointer" {
							t.Errorf("%s %s bypasses font materialization", fset.Position(x.Pos()), fn.Name.Name)
						}
					}
				case *ast.Ident:
					if strings.HasPrefix(x.Name, "_SUI") || strings.HasPrefix(x.Name, "_sui") ||
						x.Name == "libHandle" || x.Name == "loadErr" {
						uses++
						if bridge == token.NoPos {
							bridge = x.Pos()
						}
					}
				}
				return true
			})
			if bridge != token.NoPos && (guard == token.NoPos || guard > bridge) &&
				!owners[name+":"+fn.Name.Name] {
				t.Errorf("%s %s uses the Swift bridge before a load guard", fset.Position(bridge), fn.Name.Name)
			}
		}
	}
	if uses == 0 {
		t.Fatal("bridge guard test scanned no bridge uses")
	}
	t.Logf("checked %d bridge references", uses)
}
