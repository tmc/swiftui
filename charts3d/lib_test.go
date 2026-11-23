//go:build darwin && !swiftui_stock_only

package charts3d

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBridgeLoadsOnUse(t *testing.T) {
	const child = "CHARTS3D_TEST_LAZY_BRIDGE"
	if os.Getenv(child) == "1" {
		if libHandle != 0 || _CHBuildChart3D != nil {
			t.Fatal("import initialized the Charts3D bridge")
		}
		// The builders are pure Go until a caller requests the Swift view.
		mark := PointMark(XFloat("X", 1), YFloat("Y", 2), ZFloat("Z", 3))
		_ = Chart3D(mark).ChartZAxisLabel("Depth")
		if libHandle != 0 || _CHBuildChart3D != nil {
			t.Fatal("building a chart description initialized the bridge")
		}
		// A real loadable override with no Charts3D exports deterministically
		// exercises the existing unavailable-symbol behavior, without Swift.
		t.Setenv("LIBCHARTS3DBRIDGE_PATH", "/usr/lib/libSystem.B.dylib")
		const callers = 12
		start := make(chan struct{})
		results := make(chan any, callers)
		for range callers {
			go func() {
				<-start
				defer func() { results <- recover() }()
				_ = Chart3D(mark).Pointer()
			}()
		}
		close(start)
		var build, callback int
		for range callers {
			message := fmt.Sprint(<-results)
			switch message {
			case "charts3d: CHBuildChart3D: symbol not found in bridge dylib":
				build++
			case "charts3d: CHSetSurfaceCallback: symbol not found in bridge dylib":
				callback++
			default:
				t.Errorf("unexpected first-use result %q", message)
			}
		}
		// Old purego versions cannot lend the callback with a Double
		// result, in which case the builder goes straight to CHBuildChart3D.
		var wantCallback int
		if surfaceCallbackPtr != 0 {
			wantCallback = 1
		}
		if libHandle == 0 || loadErr != nil || build != callers-wantCallback || callback != wantCallback {
			t.Fatalf("load result handle=%#x err=%v build failures=%d callback failures=%d", libHandle, loadErr, build, callback)
		}
		return
	}

	scratch := t.TempDir()
	sentinel := filepath.Join(scratch, "swift-invoked")
	shim := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$CHARTS3D_SWIFT_SENTINEL\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(scratch, "swift"), []byte(shim), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestBridgeLoadsOnUse$", "-test.v")
	cmd.Env = append(os.Environ(),
		child+"=1",
		"LIBCHARTS3DBRIDGE_PATH=",
		"CHARTS3D_SWIFT_SENTINEL="+sentinel,
		"PATH="+scratch+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("lazy bridge subprocess: %v\n%s", err, out)
	}
	data, err := os.ReadFile(sentinel)
	if err == nil {
		t.Fatalf("import or explicit override called the Swift compiler: %s", strings.TrimSpace(string(data)))
	}
	if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestSurfacePlotRegistersLegacyCallback(t *testing.T) {
	surface := SurfacePlot("X", "Y", "Z", func(x, z float64) float64 { return x + z })
	id := uintptr(surface.spec.CallbackID)
	t.Cleanup(func() {
		surfaceFuncMu.Lock()
		delete(surfaceFuncMap, id)
		surfaceFuncMu.Unlock()
	})
	if got := surfaceCallbackTrampoline(id, 2, 3); id == 0 || got != 5 {
		t.Fatalf("legacy surface callback id = %d, result = %g", id, got)
	}
}
