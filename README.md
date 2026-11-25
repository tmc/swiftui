# swiftui

[![Go Reference](https://pkg.go.dev/badge/github.com/tmc/swiftui.svg)](https://pkg.go.dev/github.com/tmc/swiftui)

Pure-Go bindings and declarative DSL for Apple's SwiftUI framework on macOS,
powered by [github.com/tmc/swiftgo](https://github.com/tmc/swiftgo) and
[purego](https://github.com/ebitengine/purego). No cgo, no Swift toolchain,
and no embedded bridge dylibs are required.

## Requirements

- Go 1.27 or later
- macOS 26 or later on Apple silicon (`darwin/arm64`)
- `CGO_ENABLED=0`

SwiftUI and Apple system frameworks are loaded directly from macOS at runtime.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/tmc/swiftui"
)

func main() {
	swiftui.Main(func() {
		count := swiftui.NewState(0)
		app := swiftui.App{
			Windows: []swiftui.WindowConfig{{
				Title:  "Counter",
				Width:  360,
				Height: 220,
				Render: func() swiftui.Viewable {
					return swiftui.VStack(
						swiftui.Text(fmt.Sprintf("Count: %d", count.Get())),
						swiftui.Button("Increment", func() {
							count.Set(count.Get() + 1)
						}),
					).Spacing(12).Padding(24)
				},
			}},
		}
		if err := swiftui.Run(app); err != nil {
			log.Fatal(err)
		}
	})
}
```

## Scenes and multiple windows

A single `swiftui.App` describes every surface an app presents, so `swiftui.Run`
covers single-window, multi-window, menu-bar, and Settings apps. Give each
window a unique `ID` and open or focus one at runtime with `swiftui.OpenWindow`:

```go
app := swiftui.App{
	Windows: []swiftui.WindowConfig{
		{ID: "main", Title: "Main", Width: 520, Height: 360, Root: mainView},
		{ID: "inspector", Title: "Inspector", Width: 320, Height: 320, Root: inspectorView},
	},
	Settings: &swiftui.SettingsConfig{Title: "Settings", Root: settingsView},
}
if err := swiftui.Run(app); err != nil {
	log.Fatal(err)
}

// Later, from a button callback on the main thread:
if err := swiftui.OpenWindow("inspector"); err != nil {
	log.Printf("open inspector: %v", err)
}
```

A menu-bar (status-bar) app sets `App.MenuBar` instead of or alongside
`Windows`; `swiftui.RunMenuBar` and `swiftui.RunWithMenuBar` cover the common
cases.

## Framework overlay subpackages

In addition to the root `swiftui` package, ten bridge-free framework overlay
subpackages provide SwiftUI views and modifiers backed directly by macOS
frameworks:

| Package | Apple Framework |
| --- | --- |
| `github.com/tmc/swiftui/arkit` | ARKit |
| `github.com/tmc/swiftui/avkit` | AVKit |
| `github.com/tmc/swiftui/charts` | Swift Charts |
| `github.com/tmc/swiftui/charts3d` | Swift Charts 3D |
| `github.com/tmc/swiftui/localauth` | LocalAuthentication |
| `github.com/tmc/swiftui/quicklook` | Quick Look |
| `github.com/tmc/swiftui/scenekit` | SceneKit |
| `github.com/tmc/swiftui/spritekit` | SpriteKit |
| `github.com/tmc/swiftui/translation` | Translation |
| `github.com/tmc/swiftui/workoutkit` | WorkoutKit |

## Examples

Run any example from the repository root with `CGO_ENABLED=0`:

```sh
CGO_ENABLED=0 go run ./examples/hello-world
CGO_ENABLED=0 go run ./examples/pure-controls
CGO_ENABLED=0 go run ./examples/counter
CGO_ENABLED=0 go run ./examples/charts
CGO_ENABLED=0 go run ./examples/multi-window
```

## Packaging check

See [PACKAGING.md](PACKAGING.md) for verifying that release archives contain
pure Go sources and resources with no compiled binaries or SwiftPM manifests.

## Disclaimer

This is not an official Apple product. Apple, macOS, and all related
frameworks are trademarks of Apple Inc. This project is an independent,
community-driven effort and is not affiliated with, endorsed by, or sponsored
by Apple Inc.

## License

[MIT](LICENSE)
