//go:build darwin && arm64

package native

import (
	"runtime"
	"slices"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/swiftui/arkit/native/internal/unwindtest"
)

func TestHostTrampolineUnwind(t *testing.T) {
	trace, err := purego.Dlsym(purego.RTLD_DEFAULT, "backtrace")
	if err != nil {
		t.Fatal(err)
	}
	buffer := struct {
		trace uintptr
		pcs   [16]uintptr
	}{trace: trace}
	var pin runtime.Pinner
	pin.Pin(&buffer)
	defer pin.Unpin()

	n, _, _ := purego.SyscallN(unwindtest.CallerPC, hostInitTrampolinePC, unwindtest.TargetPC, uintptr(unsafe.Pointer(&buffer)))
	switch int(n) {
	case -1:
		t.Fatal("trampoline did not preserve the native caller's x20")
	case -2:
		t.Fatal("trampoline did not forward swiftself in x20")
	}
	if n > uintptr(len(buffer.pcs)) {
		t.Fatalf("invalid native backtrace length %d", n)
	}
	var frames []string
	for _, pc := range buffer.pcs[:n] {
		if fn := runtime.FuncForPC(pc - 1); fn != nil {
			frames = append(frames, fn.Name())
		}
	}
	t.Logf("native backtrace: %v", frames)
	want := []string{
		"github.com/tmc/swiftui/arkit/native/internal/unwindtest.target",
		"github.com/tmc/swiftui/arkit/native.hostInitTrampoline",
		"github.com/tmc/swiftui/arkit/native/internal/unwindtest.caller",
	}
	if len(frames) < len(want) || !slices.Equal(frames[:len(want)], want) {
		t.Fatalf("native backtrace lost the Swift trampoline caller: %v", frames)
	}
}
