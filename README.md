# swiftui

[![Go Reference](https://pkg.go.dev/badge/github.com/tmc/swiftui.svg)](https://pkg.go.dev/github.com/tmc/swiftui)

Go bindings for Apple's SwiftUI framework on macOS. The root package exposes
core SwiftUI views, modifiers, and app lifecycle APIs, and subpackages such as
`avkit`, `quicklook`, and `spritekit` expose framework
overlays that return view pointers compatible with `swiftui.ViewFromPointer`.

Auto-generated from Apple developer documentation via an internal tool called applegen.

## Requirements

- macOS 26 or later with the Swift toolchain available in `PATH`
- Xcode or Command Line Tools if the vendored bridge needs to be built

The vendored Swift bridge is loaded at runtime. If no prebuilt dylib is
available, the package runs `swift build` in `internal/swift/` automatically.

The embedded `internal/embeddedbridge/libSwiftUIBridge.dylib` is a universal
binary. A plain `swift build` emits a single architecture, so rebuilding it
needs `--arch arm64 --arch x86_64` and the result from
`.build/apple/Products/Release/`. Run `go generate ./...` with
`SWIFTUI_GENERATE_DYLIBS=1` to do this: the generated step builds both
architectures, asks `swift build --show-bin-path` where the output landed, and
asserts with `lipo -info` that both are present before installing it.

When replacing the dylib by hand, check its exported symbols against the old
one with `nm -gU`. A dropped symbol does not fail the load: the dylib still
loads, `swiftui.Err()` stays nil, and the missing name is replaced by a stub
that panics when it is called. `swiftui.MissingSymbols()` reports the names
that were not found, so check it after loading rather than trusting a load
that succeeded.

Build with `-tags swiftui_lazy_bridge` to defer loading the root bridge until
the first legacy view, state, or diagnostic call. Root file panels, system
sound, and a bare menu-bar item with no hosted content can run before the
bridge loads. The default build still loads the bridge during import. In a
lazy build, preset `Font` variables describe their fonts before the bridge is
available. Use `Err()` to check availability instead of comparing a preset
with the zero `Font` value.

On macOS, build with `-tags swiftui_stock_only` to omit the root SwiftUI
bridge payload. The root package still offers `OpenPanel`, `SavePanel`,
`ClipboardWriteString`, `CopyText`, `PlaySystemSound`, and menu-bar items
without hosted content. Legacy SwiftUI views and state require an ordinary
build. In stock-only builds `Err()` reports that the legacy bridge is
disabled, and a legacy constructor such as `Text` panics with that error
and the symbol name. The tag also omits the Quick Look, AVKit, SceneKit,
SpriteKit, LocalAuthentication, WorkoutKit, and Translation overlays and
disables the legacy Charts and Charts3D loaders. Their raw SwiftUI entry
points require an ordinary build. For AppKit previews and media playback, use
`quicklook/native` and `avkit/native`. The `pure` module provides typed
SceneKit, SpriteKit, LocalAuthentication, WorkoutKit, Translation, and
Charts3D views on Apple silicon. Other overlay packages keep their
current loaders.

## Quick start

```go
package main

import (
	"log"
	"runtime"

	"github.com/tmc/swiftui"
)

func init() { runtime.LockOSThread() }

func main() {
	if err := swiftui.Run(swiftui.App{Windows: []swiftui.WindowConfig{{
		Title:  "Hello World",
		Width:  400,
		Height: 300,
		Root:   swiftui.Text("Hello from Go!").Padding(20).AsView(),
	}}}); err != nil {
		log.Fatal(err)
	}
}
```

Run the bundled example from its Go 1.27 module. On Apple silicon it uses
generated SwiftUI bindings. Intel Macs use the existing bridge-backed example.

```sh
cd examples/hello-world
go run .
```

## Scenes & multiple windows

A single `swiftui.App` describes every surface an app presents, so the same
`Run` call covers single-window, multi-window, menu-bar, and Settings apps.
Give each window a stable `ID` (required once there is more than one), and open
or focus one at runtime with `swiftui.OpenWindow`:

```go
app := swiftui.App{
	Windows: []swiftui.WindowConfig{
		{ID: "main", Title: "Main", Width: 520, Height: 360, Root: mainView},
		{ID: "inspector", Title: "Inspector", Width: 320, Height: 320, Root: inspectorView},
	},
	Settings: &swiftui.SettingsConfig{Title: "Settings", Root: settingsView},
}
swiftui.Run(app)

// Later, from a button callback, open or focus the inspector by id:
if err := swiftui.OpenWindow("inspector"); err != nil {
	log.Printf("open inspector: %v", err)
}
```

A menu-bar (status-bar) app sets `App.MenuBar` instead of (or alongside)
`Windows`; `swiftui.RunMenuBar` and `swiftui.RunWithMenuBar` are conveniences
for the common cases.

```sh
cd examples/multi-window
go run .
```

## Disclaimer

This is not an official Apple product. Apple, macOS, and all related
frameworks are trademarks of Apple Inc. This project is an independent,
community-driven effort and is not affiliated with, endorsed by, or sponsored
by Apple Inc.

## License

[MIT](LICENSE)
