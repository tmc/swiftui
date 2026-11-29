//go:build darwin && arm64

package rawswiftui_test

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftmainloop"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/rawswiftui"
)

func init() { runtime.LockOSThread() }

var mainQueue = make(chan func())

func TestMain(m *testing.M) {
	codeCh := make(chan int, 1)
	go func() {
		code := m.Run()
		close(mainQueue)
		codeCh <- code
	}()
	for fn := range mainQueue {
		fn()
	}
	os.Exit(<-codeCh)
}

func onMain(fn func()) {
	done := make(chan struct{})
	mainQueue <- func() {
		defer close(done)
		fn()
	}
	<-done
}

func TestInlineViewMultiSnippetRenderAndCache(t *testing.T) {
	c, err := rawswiftui.NewCompiler(t.TempDir())
	if err != nil {
		t.Fatalf("NewCompiler: %v", err)
	}

	const snippetA = `
		VStack(spacing: 6) {
			Image(systemName: "sparkles").foregroundStyle(.yellow)
			Text("Raw A").font(.headline).foregroundStyle(.white)
		}
		.padding(14)
		.background(Color.indigo, in: RoundedRectangle(cornerRadius: 12))
	`
	const snippetB = `
		HStack(spacing: 6) {
			Circle().fill(.green).frame(width: 12, height: 12)
			Text("Raw B").font(.headline).foregroundStyle(.white)
		}
		.padding(14)
		.background(Color.teal, in: RoundedRectangle(cornerRadius: 12))
	`

	art1, err := c.Compile(nil, snippetA)
	if err != nil {
		t.Fatalf("Compile(snippetA) cold: %v", err)
	}
	if art1.DiskHit {
		t.Fatal("expected DiskHit=false on cold compile")
	}
	art1Warm, err := c.Compile(nil, snippetA)
	if err != nil {
		t.Fatalf("Compile(snippetA) warm: %v", err)
	}
	if !art1Warm.DiskHit {
		t.Fatal("expected DiskHit=true on warm compile")
	}
	t.Logf("snippetA: cold=%s warm=%s size=%dB", art1.CompileTime, art1Warm.CompileTime, art1.DylibBytes)

	// Compose TWO distinct rawswiftui.View snippets inside one swiftui.HStack.
	// Both companion dylibs attach to SwiftUI's shared Library via AttachCompanionImage
	// with zero ErrForeignLibrary.
	composed := swiftui.HStack(
		c.View(snippetA),
		c.View(snippetB),
	).Spacing(12).Padding(16).ColorScheme(swiftui.ColorSchemeDark)

	pngPath := filepath.Join(t.TempDir(), "composed.png")
	var renderErr error
	onMain(func() {
		renderErr = swiftui.RenderPNG(pngPath, composed, 320, 120, 2)
	})
	if renderErr != nil {
		t.Fatalf("RenderPNG(composed): %v", renderErr)
	}
	f, err := os.Open(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	b := img.Bounds()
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
		t.Fatalf("composed rawswiftui PNG looks empty: %d non-transparent pixels", nonEmpty)
	}
}

func TestDylibTwoWayBindingAndAction(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "CounterShim.swift")
	dylibPath := filepath.Join(dir, "libCounterShim.dylib")

	const shimSwift = `import SwiftUI

public var lastCardBinding: Binding<Int>?
public var lastCardOnTap: (@MainActor () -> Void)?
public var lastCardTitle: String = ""

public struct CounterCard: View {
    public let title: String
    @Binding public var count: Int
    public let onTap: @MainActor () -> Void

    public var body: some View {
        VStack(spacing: 8) {
            Text(title).font(.headline)
            Text("Count: \(count)").font(.title2.bold())
        }
        .padding(16)
        .background(Color.blue.opacity(0.25), in: RoundedRectangle(cornerRadius: 12))
    }
}

@MainActor
public func makeCounterCard(
    title: String,
    getCount: @escaping @Sendable () -> Int,
    setCount: @escaping @Sendable (Int) -> Void,
    onTap: @escaping @MainActor () -> Void
) -> AnyView {
    let binding = Binding<Int>(get: getCount, set: setCount)
    lastCardTitle = title
    lastCardBinding = binding
    lastCardOnTap = onTap
    return AnyView(CounterCard(title: title, count: binding, onTap: onTap))
}

@MainActor
public func triggerLastCard(_ delta: Int) -> Int {
    guard let b = lastCardBinding else { return -1 }
    let next = b.wrappedValue + delta
    b.wrappedValue = next
    lastCardOnTap?()
    return b.wrappedValue
}
`
	if err := os.WriteFile(srcPath, []byte(shimSwift), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("swiftc", "-Onone", "-emit-library", "-module-name", "CounterShim", "-o", dylibPath, srcPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile CounterShim: %v\n%s", err, string(out))
	}

	var goCount atomic.Int64
	goCount.Store(10)
	var tapCalls atomic.Int64
	var tapOnMain atomic.Bool

	v := rawswiftui.Dylib(
		dylibPath,
		"CounterShim.makeCounterCard(title:getCount:setCount:onTap:)",
		rawswiftui.StringArg("SwiftUI Counter Card from Go"),
		rawswiftui.BindInt(
			func() int { return int(goCount.Load()) },
			func(n int) { goCount.Store(int64(n)) },
		),
		rawswiftui.Action(func() {
			tapCalls.Add(1)
			tapOnMain.Store(swiftmainloop.OnMainThread())
		}),
	)

	// Host the view on the macOS main thread so SwiftUI evaluates body and holds
	// the live AnyView while we trigger the Swift Binding<Int> setter and
	// @MainActor onTap closure.
	var testErr error
	onMain(func() {
		host, err := swiftui.NewHost(func() swiftui.Viewable { return v })
		if err != nil {
			testErr = err
			return
		}
		defer func() { _ = host.Close() }()
		if err := host.Render(); err != nil {
			testErr = err
			return
		}

		shimLib, err := swiftgo.Open(dylibPath)
		if err != nil {
			testErr = err
			return
		}
		defer func() { _ = shimLib.Close() }()

		triggerPlan := swiftcall.Plan{
			Symbol: "CounterShim.triggerLastCard(_:)",
			Args: []swiftcall.ArgSpec{
				{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Count: 1, Stack: -1},
			},
			Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Reg: 0, Count: 1},
		}

		res1, err := shimLib.CallScalar(triggerPlan, nil, false, swiftgo.RawArg(swiftcall.Arg{Lo: 5, Kind: swiftcall.KindInt}))
		if err != nil {
			testErr = err
			return
		}
		got1 := int(res1.R1)
		if got1 != 15 || goCount.Load() != 15 {
			t.Errorf("after +5: swift=%d go=%d, want 15", got1, goCount.Load())
			return
		}

		// Mutate Go state directly and trigger again to verify two-way sync.
		goCount.Store(100)
		res2, err := shimLib.CallScalar(triggerPlan, nil, false, swiftgo.RawArg(swiftcall.Arg{Lo: 7, Kind: swiftcall.KindInt}))
		if err != nil {
			testErr = err
			return
		}
		got2 := int(res2.R1)
		if got2 != 107 || goCount.Load() != 107 {
			t.Errorf("after 100+7: swift=%d go=%d, want 107", got2, goCount.Load())
			return
		}
	})
	if testErr != nil {
		t.Fatal(testErr)
	}
	if tapCalls.Load() != 2 {
		t.Fatalf("tapCalls = %d, want 2", tapCalls.Load())
	}
	if !tapOnMain.Load() {
		t.Fatal("expected @MainActor Action closure to run on the OS main thread")
	}
}
