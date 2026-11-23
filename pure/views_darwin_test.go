//go:build darwin && arm64

package pure_test

import (
	"context"
	"fmt"
	"iter"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftcall"
	ui "github.com/tmc/swiftui/pure"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

var (
	mainWork        = make(chan func())
	importOpenCount int64
)

func TestMain(m *testing.M) {
	importOpenCount = swiftcall.OpenCount()
	// Pin goroutine 1 to the macOS main OS thread for @MainActor AppKit/SwiftUI calls.
	runtime.LockOSThread()
	done := make(chan int, 1)
	go func() {
		done <- m.Run()
	}()
	for {
		select {
		case fn := <-mainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func onMainThread(fn func()) {
	done := make(chan struct{})
	mainWork <- func() {
		defer close(done)
		fn()
	}
	<-done
}

// runOnMain executes fn on goroutine 1 (the macOS main thread) and reports any
// returned error on the calling test goroutine so t.Fatalf never terminates the
// main-thread dispatch loop.
func runOnMain(t *testing.T, fn func() error) {
	t.Helper()
	errCh := make(chan error, 1)
	mainWork <- func() {
		errCh <- fn()
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestZeroImportTimeOpensAndIdempotentClose(t *testing.T) {
	if importOpenCount != 0 {
		t.Fatalf("import opened %d Swift images; want 0", importOpenCount)
	}
	runOnMain(t, func() error {
		host, err := ui.NewHost(nil, func() ui.Viewable {
			return ui.Text("Hello")
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		if err := host.Close(); err != nil {
			return fmt.Errorf("first Close: %w", err)
		}
		if err := host.Close(); err != nil {
			return fmt.Errorf("second Close (idempotent): %w", err)
		}
		if err := host.Render(); err != swiftgo.ErrClosed {
			return fmt.Errorf("Render after Close = %v, want ErrClosed", err)
		}
		return nil
	})
}

func TestFluentModifierChainAndConcreteMetadata(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open(swiftgo.WithAutoClose())
		if err != nil {
			return fmt.Errorf("swiftui.Open: %w", err)
		}
		defer func() { _ = lib.Close() }()

		// Verify concrete Swift metadata is preserved (no inner AnyView erasure)
		// across fluent modifier chaining and multi-child VStack/TupleView.
		scope := ui.NewScope(lib)
		tree := ui.VStack(
			ui.Text("Press and hold").
				Opacity(0.8).
				Padding(8).
				Font(ui.FontHeadline).
				ForegroundColor(ui.ColorBlue),
			ui.Button("Tap", func() {}),
		).Alignment(ui.HorizontalLeading).Spacing(10)

		concrete, err := tree.Materialize(scope)
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("Materialize: %w", err)
		}
		typ, err := concrete.SwiftType()
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("SwiftType: %w", err)
		}
		typeName := typ.UnqualifiedName()
		t.Logf("concrete tree type = %s", typeName)
		if strings.Contains(typeName, "AnyView") {
			_ = scope.Close()
			return fmt.Errorf("expected concrete Swift metadata without AnyView, got %q", typeName)
		}
		if !strings.HasPrefix(typeName, "VStack<TupleView<") {
			_ = scope.Close()
			return fmt.Errorf("expected VStack<TupleView<...>>, got %q", typeName)
		}
		if err := scope.Close(); err != nil {
			return fmt.Errorf("scope.Close: %w", err)
		}

		// Measure unpadded vs padded text via Host with zero defers in view code.
		padded := ui.NewState(false)
		cardStyle := ui.Modifier(func(v ui.View) ui.View {
			return v.
				Opacity(0.8).
				PaddingEdges(swiftui.EdgeSetHorizontal|swiftui.EdgeSetVertical, 8).
				PaddingInsets(swiftui.EdgeInsets{Top: 4, Leading: 4, Bottom: 4, Trailing: 4})
		})

		host, err := ui.NewHost(lib, func() ui.Viewable {
			base := ui.Text("Press and hold").
				Font(ui.FontBody).
				ForegroundColor(ui.ColorPrimary).
				AnimationValue(ui.Spring(0.35, 0.25), padded.Get()).
				ID("press-label").
				OnAppear(func() {}).
				OnLongPressGesture(0.5, 10, func(bool) {}, func() {})
			if padded.Get() {
				return base.Apply(cardStyle)
			}
			return base
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		szBase, err := host.FittingSize()
		if err != nil {
			return fmt.Errorf("FittingSize(base): %w", err)
		}
		if szBase.Width <= 0 || szBase.Height <= 0 {
			return fmt.Errorf("base FittingSize = %+v, want positive", szBase)
		}

		padded.Set(true)
		if !host.Dirty() {
			return fmt.Errorf("expected host.Dirty() == true after State.Set")
		}
		rendered, err := host.RenderIfDirty()
		if err != nil || !rendered {
			return fmt.Errorf("RenderIfDirty = (%v, %v), want (true, nil)", rendered, err)
		}

		szPadded, err := host.FittingSize()
		if err != nil {
			return fmt.Errorf("FittingSize(padded): %w", err)
		}
		t.Logf("base=%.1fx%.1f padded=%.1fx%.1f", szBase.Width, szBase.Height, szPadded.Width, szPadded.Height)
		// 8pt each side + 4pt each side = +24pt in both dimensions.
		if math.Abs((szPadded.Width-szBase.Width)-24) > 2 || math.Abs((szPadded.Height-szBase.Height)-24) > 2 {
			return fmt.Errorf("padded delta = (%.1f, %.1f), want ~(24, 24)", szPadded.Width-szBase.Width, szPadded.Height-szBase.Height)
		}
		return nil
	})
}

func TestStacksForEachStateLiveRerender(t *testing.T) {
	runOnMain(t, func() error {
		count := ui.NewState(0)
		showExtra := ui.NewState(false)
		items := ui.NewStateFunc([]string{"alpha", "beta"}, slices.Equal)

		seqOf := func(xs []string) iter.Seq[string] {
			return func(yield func(string) bool) {
				for _, x := range xs {
					if !yield(x) {
						return
					}
				}
			}
		}

		host, err := ui.NewHost(nil, func() ui.Viewable {
			n := count.Get()
			return ui.VStack(
				ui.HStack(
					ui.Textf("Count: %d", n).Font(ui.FontHeadline),
					ui.Spacer(),
					ui.Button("Increment", func() {
						count.Update(func(v int) int { return v + 1 })
					}),
				).Alignment(ui.VerticalCenter).Spacing(8),
				ui.Divider(),
				ui.ForEachSeq(seqOf(items.Get()), func(item string) ui.Viewable {
					return ui.Text(item).Padding(2)
				}),
				ui.If(showExtra.Get(),
					ui.ZStack(
						ui.Text("An expanded detail row with much longer descriptive text"),
					).Alignment(ui.AlignLeading),
					ui.Empty(),
				),
			).Alignment(ui.HorizontalLeading).Spacing(6).Padding(12)
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		sz1, err := host.FittingSize()
		if err != nil {
			return fmt.Errorf("FittingSize(initial): %w", err)
		}
		if sz1.Width <= 0 || sz1.Height <= 0 {
			return fmt.Errorf("initial FittingSize = %+v, want positive", sz1)
		}

		// Update state: bigger counter, extra list items, and reveal conditional row.
		count.Set(123456789)
		items.Set([]string{"alpha", "beta", "gamma", "delta"})
		showExtra.Set(true)

		if err := host.Render(); err != nil {
			return fmt.Errorf("Render(updated): %w", err)
		}
		sz2, err := host.FittingSize()
		if err != nil {
			return fmt.Errorf("FittingSize(updated): %w", err)
		}
		t.Logf("initial=%.1fx%.1f updated=%.1fx%.1f", sz1.Width, sz1.Height, sz2.Width, sz2.Height)
		if sz2.Width <= sz1.Width || sz2.Height <= sz1.Height {
			return fmt.Errorf("expected updated size %+v > initial size %+v in both dimensions", sz2, sz1)
		}
		return nil
	})
}

func TestRepeatedRerendersAndAsyncBindings(t *testing.T) {
	runOnMain(t, func() error {
		frame := ui.NewState(0)
		label := ui.NewState("init")

		var dirtyNotifications atomic.Int64
		host, err := ui.NewHost(nil, func() ui.Viewable {
			f := frame.Get()
			return ui.VStack(
				ui.Textf("Frame %d (%s)", f, label.Get()),
				ui.Button("Action", func() {}),
			).OnAppear(func() {})
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		host.SetOnDirty(func() {
			dirtyNotifications.Add(1)
		})

		// Coalescing check: 10 rapid state writes before Render should emit 1 dirty transition.
		for i := 1; i <= 10; i++ {
			frame.Set(i)
		}
		if got := dirtyNotifications.Load(); got != 1 {
			return fmt.Errorf("dirtyNotifications = %d, want 1 (coalesced)", got)
		}

		// 30 consecutive re-renders exercising Scope LIFO teardown and detached Button closures.
		for i := 1; i <= 30; i++ {
			frame.Set(i)
			if err := host.Render(); err != nil {
				return fmt.Errorf("Render(%d): %w", i, err)
			}
		}
		sz, err := host.FittingSize()
		if err != nil || sz.Width <= 0 || sz.Height <= 0 {
			return fmt.Errorf("FittingSize after 30 renders = (%+v, %v)", sz, err)
		}

		// BindChan: feed updates from a background goroutine.
		ch := make(chan int, 4)
		host.BindChan(ch, frame)
		ch <- 99
		close(ch)

		deadline := time.Now().Add(2 * time.Second)
		for frame.Get() != 99 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if got := frame.Get(); got != 99 {
			return fmt.Errorf("frame after BindChan = %d, want 99", got)
		}

		// BindStream: feed updates from a swiftasync.Stream[string].
		msgs := []string{"one", "two", "done"}
		idx := 0
		stream := swiftasync.NewStream(func(ctx context.Context) (string, bool, error) {
			if idx >= len(msgs) {
				return "", false, nil
			}
			v := msgs[idx]
			idx++
			return v, true, nil
		}, nil, nil)

		host.BindStream(stream, func(v string) {
			label.Set(v)
		}, func(err error) {
			t.Errorf("unexpected stream error: %v", err)
		})

		deadline = time.Now().Add(2 * time.Second)
		for label.Get() != "done" && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if got := label.Get(); got != "done" {
			return fmt.Errorf("label after BindStream = %q, want %q", got, "done")
		}
		if err := host.Render(); err != nil {
			return fmt.Errorf("final Render: %w", err)
		}
		return nil
	})
}

func TestHostPanicRecoveryAndConcurrentBindClose(t *testing.T) {
	runOnMain(t, func() error {
		shouldPanic := ui.NewState(false)
		other := ui.NewState(0)

		host, err := ui.NewHost(nil, func() ui.Viewable {
			if shouldPanic.Get() {
				panic("boom in render")
			}
			return ui.Text("ok")
		})
		if err != nil {
			return fmt.Errorf("NewHost: %w", err)
		}
		defer func() { _ = host.Close() }()

		// Trigger a panic inside renderFn and recover.
		shouldPanic.Set(true)
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = host.Render()
		}()
		if recovered != "boom in render" {
			return fmt.Errorf("recovered = %v, want %q", recovered, "boom in render")
		}

		// Verify activeTrackers was popped: reading other outside render must NOT
		// subscribe host, so mutating other must not mark host dirty.
		shouldPanic.Set(false)
		if err := host.Render(); err != nil {
			return fmt.Errorf("recovery Render: %w", err)
		}
		_ = other.Get()
		other.Set(42)
		if host.Dirty() {
			return fmt.Errorf("host marked dirty after unrelated State.Get post-panic; renderTracker leaked")
		}
		return nil
	})

	// Concurrent BindChan + Close stress test: must never race or panic.
	for iter := 0; iter < 15; iter++ {
		runOnMain(t, func() error {
			s := ui.NewState(0)
			host, err := ui.NewHost(nil, func() ui.Viewable {
				return ui.Textf("%d", s.Get())
			})
			if err != nil {
				return fmt.Errorf("NewHost(%d): %w", iter, err)
			}

			var wg sync.WaitGroup
			start := make(chan struct{})
			for g := 0; g < 6; g++ {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()
					ch := make(chan int, 1)
					ch <- id
					<-start
					host.BindChan(ch, s)
				}(g)
			}
			close(start)
			if err := host.Close(); err != nil {
				return fmt.Errorf("Close(%d): %w", iter, err)
			}
			wg.Wait()
			return nil
		})
	}
}

func TestBindingControlsContainersAndModifiersLive(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftui.Open(swiftgo.WithAutoClose())
		if err != nil {
			return fmt.Errorf("swiftui.Open: %w", err)
		}
		defer func() { _ = lib.Close() }()

		// 1. State[T].Binding() and ConstantBinding round-trip + SwiftConstant materialization.
		name := ui.NewState("alpha")
		b := name.Binding()
		if got := b.Get(); got != "alpha" {
			return fmt.Errorf("Binding.Get = %q, want %q", got, "alpha")
		}
		b.Set("beta")
		if got := name.Get(); got != "beta" {
			return fmt.Errorf("State.Get after Binding.Set = %q, want %q", got, "beta")
		}
		cb := ui.ConstantBinding(true)
		cb.Set(false)
		if !cb.Get() {
			return fmt.Errorf("ConstantBinding mutated on Set")
		}
		customVal := 10
		customB := ui.NewBinding(func() int { return customVal }, func(v int) { customVal = v })
		customB.Set(25)
		if customB.Get() != 25 {
			return fmt.Errorf("NewBinding round-trip = %d, want 25", customB.Get())
		}

		scope := ui.NewScope(lib)
		sb, err := b.SwiftConstant(scope)
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("Binding.SwiftConstant: %w", err)
		}
		wrapped, err := sb.WrappedValue()
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("SwiftConstant.WrappedValue: %w", err)
		}
		scope.Track(wrapped)
		if got := wrapped.String(); got != "beta" {
			_ = scope.Close()
			return fmt.Errorf("SwiftConstant.WrappedValue.String() = %q, want %q", got, "beta")
		}

		// 2. Concrete metadata preservation inside ScrollView and Group.
		scrollTree := ui.ScrollView(
			ui.Text("Row 1"),
			ui.ImageSystem("star.fill").Resizable().Antialiased(true),
			ui.Group(
				ui.Label("Favorites", "heart.fill"),
				ui.ProgressView(),
			).Disabled(false),
		).Axes(swiftui.AxisSetVertical).ShowsIndicators(true)

		concrete, err := scrollTree.Materialize(scope)
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("ScrollView.Materialize: %w", err)
		}
		typ, err := concrete.SwiftType()
		if err != nil {
			_ = scope.Close()
			return fmt.Errorf("ScrollView.SwiftType: %w", err)
		}
		typeName := typ.UnqualifiedName()
		t.Logf("concrete ScrollView type = %s", typeName)
		if strings.Contains(typeName, "AnyView") {
			_ = scope.Close()
			return fmt.Errorf("ScrollView unexpectedly erased to AnyView: %q", typeName)
		}
		if !strings.HasPrefix(typeName, "ScrollView<TupleView<") {
			_ = scope.Close()
			return fmt.Errorf("expected ScrollView<TupleView<...>>, got %q", typeName)
		}
		if err := scope.Close(); err != nil {
			return fmt.Errorf("scope.Close: %w", err)
		}

		// 3. Live Host.FittingSize / SizeThatFits for every new control, container, and modifier.
		cases := []struct {
			name string
			view func() ui.Viewable
		}{
			{
				name: "ProgressView",
				view: func() ui.Viewable { return ui.ProgressView() },
			},
			{
				name: "ProgressViewTitle",
				view: func() ui.Viewable { return ui.ProgressViewTitle("Loading...") },
			},
			{
				name: "ImageSystem",
				view: func() ui.Viewable {
					return ui.ImageSystem("star.fill").
						VariableValue(0.75).
						Resizable().
						Antialiased(true).
						Interpolation(swiftui.ImageInterpolationHigh).
						FrameSize(24, 24)
				},
			},
			{
				name: "Label",
				view: func() ui.Viewable { return ui.Label("Settings", "gear") },
			},
			{
				name: "LabelView",
				view: func() ui.Viewable {
					return ui.LabelView(ui.Text("Custom").Bold(true), ui.ImageSystem("bolt.fill"))
				},
			},
			{
				name: "ScrollView",
				view: func() ui.Viewable {
					return ui.ScrollView(
						ui.Text("Item 1"),
						ui.Text("Item 2"),
						ui.Text("Item 3"),
					).Axes(swiftui.AxisSetVertical).ShowsIndicators(false).FrameSize(120, 60)
				},
			},
			{
				name: "GroupAndModifiers",
				view: func() ui.Viewable {
					return ui.VStack(
						ui.Group(
							ui.Text("Styled").Bold(true).Italic(true).Monospaced(true).LineLimit(2),
							ui.Text("Badge").
								Padding(4).
								BackgroundColor(ui.ColorRGB(0.2, 0.4, 0.8)).
								CornerRadius(6).
								Border(ui.ColorWhite, 1).
								Clipped().
								Shadow(ui.ColorBlack, 2, 0, 1).
								Help("Badge tooltip").
								Disabled(false).
								AllowsHitTesting(true).
								FixedSize(true, true).
								Offset(1, 1).
								ScaleEffect(1.0).
								RotationEffect(0).
								Blur(0).
								ZIndex(1).
								ColorScheme(swiftui.ColorSchemeLight),
						),
						ui.ColorRGBA(0.1, 0.6, 0.3, 0.9).View().
							FrameSize(40, 12).
							Background(ui.ColorHSB(0.5, 0.5, 0.9).View()).
							Overlay(ui.Text("OK").Font(ui.FontCaption)).
							LabelsHidden(),
						ui.Text("Invisible").Hidden(),
					).Spacing(6).Padding(8)
				},
			},
		}

		for _, tc := range cases {
			host, err := ui.NewHost(lib, tc.view)
			if err != nil {
				return fmt.Errorf("%s NewHost: %w", tc.name, err)
			}
			sz, err := host.FittingSize()
			if err != nil {
				_ = host.Close()
				return fmt.Errorf("%s FittingSize: %w", tc.name, err)
			}
			stf, err := host.SizeThatFits(swiftui.CGSize{Width: 300, Height: 200})
			if err != nil {
				_ = host.Close()
				return fmt.Errorf("%s SizeThatFits: %w", tc.name, err)
			}
			if closeErr := host.Close(); closeErr != nil {
				return fmt.Errorf("%s Close: %w", tc.name, closeErr)
			}
			t.Logf("%s: fitting=%.1fx%.1f sizeThatFits=%.1fx%.1f", tc.name, sz.Width, sz.Height, stf.Width, stf.Height)
			if sz.Width <= 0 || sz.Height <= 0 {
				return fmt.Errorf("%s FittingSize = %+v, want positive dimensions", tc.name, sz)
			}
			if stf.Width <= 0 || stf.Height <= 0 {
				return fmt.Errorf("%s SizeThatFits = %+v, want positive dimensions", tc.name, stf)
			}
		}
		return nil
	})
}
