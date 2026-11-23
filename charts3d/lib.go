//go:build !darwin || !swiftui_stock_only

package charts3d

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/bridgeutil"

	"github.com/ebitengine/purego"
)

var libHandle uintptr
var loadErr error

func swiftBridgeDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "internal/swift")
}

func discoverBuiltDylib() (string, error) {
	path, err := bridgeutil.DiscoverBuiltDylib(swiftBridgeDir(), "libCharts3DBridge.dylib")
	if err != nil {
		return "", fmt.Errorf("charts3d: %w", err)
	}
	return path, nil
}

func buildSwiftBridge() (string, error) {
	return bridgeutil.BuildSwiftBridge(swiftBridgeDir(), "libCharts3DBridge.dylib", "charts3d")
}

func tryRegisterLibFunc(fptr any, handle uintptr, name string) bool {
	defer func() { recover() }()
	purego.RegisterLibFunc(fptr, handle, name)
	return true
}

var (
	_CHBuildChart3D       func(*byte, int32) uintptr
	_CHRetain             func(uintptr) uintptr
	_CHRelease            func(uintptr)
	_CHSetSurfaceCallback func(uintptr)
)

var ensureBridge = sync.OnceFunc(loadBridge)

func loadBridge() {
	envKey := "LIB" + strings.ToUpper("Charts3DBridge") + "_PATH"
	var lastErr error

	if path := os.Getenv(envKey); path != "" {
		var err error
		libHandle, err = purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			lastErr = err
		}
	}

	if libHandle == 0 {
		if path, err := discoverBuiltDylib(); err == nil {
			libHandle, err = purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err != nil {
				lastErr = err
			}
		} else {
			lastErr = err
		}
	}

	if libHandle == 0 {
		if path, err := buildSwiftBridge(); err == nil {
			libHandle, err = purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err != nil {
				lastErr = err
			}
		} else {
			lastErr = err
		}
	}

	if libHandle == 0 {
		for _, path := range []string{
			"libCharts3DBridge.dylib",
			"/usr/local/lib/libCharts3DBridge.dylib",
		} {
			var err error
			libHandle, err = purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err == nil {
				break
			}
			lastErr = err
		}
	}

	if libHandle == 0 {
		if _, err := exec.LookPath("swift"); err != nil {
			loadErr = fmt.Errorf("charts3d: swift toolchain not found; install Xcode or Command Line Tools")
		} else if lastErr != nil {
			loadErr = fmt.Errorf("charts3d: failed to load bridge dylib: %w", lastErr)
		} else {
			loadErr = fmt.Errorf("charts3d: bridge dylib not loaded")
		}
		setUnavailableStubs()
		return
	}

	tryRegisterLibFunc(&_CHBuildChart3D, libHandle, "CHBuildChart3D")
	tryRegisterLibFunc(&_CHRetain, libHandle, "CHRetain")
	tryRegisterLibFunc(&_CHRelease, libHandle, "CHRelease")
	tryRegisterLibFunc(&_CHSetSurfaceCallback, libHandle, "CHSetSurfaceCallback")
	setUnavailableStubs()
}

func setUnavailableStubs() {
	stub := func(name string) {
		if loadErr != nil {
			panic("charts3d: " + name + ": " + loadErr.Error())
		}
		panic("charts3d: " + name + ": symbol not found in bridge dylib")
	}
	if _CHBuildChart3D == nil {
		_CHBuildChart3D = func(*byte, int32) uintptr { stub("CHBuildChart3D"); return 0 }
	}
	if _CHRetain == nil {
		_CHRetain = func(uintptr) uintptr { stub("CHRetain"); return 0 }
	}
	if _CHRelease == nil {
		_CHRelease = func(uintptr) { stub("CHRelease") }
	}
	if _CHSetSurfaceCallback == nil {
		_CHSetSurfaceCallback = func(uintptr) { stub("CHSetSurfaceCallback") }
	}
}

var (
	surfaceFuncMu   sync.Mutex
	surfaceFuncMap  = map[uintptr]func(float64, float64) float64{}
	surfaceFuncNext uintptr
)

func registerSurfaceFunc(fn func(float64, float64) float64) uintptr {
	surfaceFuncMu.Lock()
	defer surfaceFuncMu.Unlock()
	surfaceFuncNext++
	surfaceFuncMap[surfaceFuncNext] = fn
	return surfaceFuncNext
}

func surfaceCallbackTrampoline(id uintptr, x, z float64) float64 {
	surfaceFuncMu.Lock()
	fn := surfaceFuncMap[id]
	surfaceFuncMu.Unlock()
	if fn == nil {
		return 0
	}
	return fn(x, z)
}

var (
	surfaceCallbackOnce sync.Once
	surfaceCallbackPtr  uintptr
	surfaceSetOnce      sync.Once
)

func ensureSurfaceCallbackPtr() uintptr {
	surfaceCallbackOnce.Do(func() {
		defer func() {
			if recover() != nil {
				surfaceCallbackPtr = 0
			}
		}()
		surfaceCallbackPtr = purego.NewCallback(surfaceCallbackTrampoline)
	})
	return surfaceCallbackPtr
}

func ensureSurfaceCallback() {
	surfaceSetOnce.Do(func() {
		ptr := ensureSurfaceCallbackPtr()
		if ptr != 0 {
			_CHSetSurfaceCallback(ptr)
		}
	})
}

func (c Chart3DView) build() swiftui.View {
	if c.builder == nil {
		return swiftui.ViewFromPointer(0)
	}
	c.builder.once.Do(func() {
		ensureBridge()
		ensureSurfaceCallback()
		data, err := json.Marshal(c.builder.toSpec())
		if err != nil || len(data) == 0 {
			return
		}
		ptr := _CHBuildChart3D((*byte)(&data[0]), int32(len(data)))
		c.builder.view = swiftui.ViewFromPointer(ptr)
	})
	return c.builder.view
}
