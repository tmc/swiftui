# Examples

All 32 examples run on Apple silicon macOS (`darwin/arm64`) with Go 1.27+ and
`CGO_ENABLED=0`.

Run any root-module example from the repository root:

```sh
CGO_ENABLED=0 go run ./examples/<name>
```

Run tests across root-module examples:

```sh
CGO_ENABLED=0 go test -p 1 ./examples/...
```

> **Note:** `examples/benchview` is a separate Go module (`examples/benchview/go.mod`)
> and is skipped by `go test ./examples/...`. Run and test it with `go -C`:
>
> ```sh
> CGO_ENABLED=0 go -C examples/benchview run . [files...]
> CGO_ENABLED=0 go -C examples/benchview test ./...
> ```
>
> **macOS 26+ features:** Examples using Liquid Glass (`glass`), 3D charts
> (`charts`), or macOS 26 WebKit APIs (`web-browser`) gate those features at
> runtime via `swiftui.Available` / `View.WhenAvailable` and fall back cleanly
> on macOS 15.

## Getting Started

| Example | Description | Command |
| --- | --- | --- |
| [`hello-world`](hello-world) | Minimal SwiftUI window with a `RenderPNG` smoke test | `CGO_ENABLED=0 go run ./examples/hello-world` |
| [`counter`](counter) | Reactive counter with animated spring halo and state transitions | `CGO_ENABLED=0 go run ./examples/counter` |
| [`multi-window`](multi-window) | Multiple `WindowConfig` scenes sharing state plus a Settings scene | `CGO_ENABLED=0 go run ./examples/multi-window` |

## Controls, Forms & Modals

| Example | Description | Command |
| --- | --- | --- |
| [`form`](form) | Profile form with text, secure, toggle, slider, color, and date controls | `CGO_ENABLED=0 go run ./examples/form` |
| [`pure-controls`](pure-controls) | Native AppKit/SwiftUI control bindings and live host interaction test | `CGO_ENABLED=0 go run ./examples/pure-controls` |
| [`dynamic-list`](dynamic-list) | Dynamic todo list with add/clear state updates | `CGO_ENABLED=0 go run ./examples/dynamic-list` |
| [`modals`](modals) | Sheet, alert, confirmation dialog, popover, full-screen cover, and context menu | `CGO_ENABLED=0 go run ./examples/modals` |
| [`settings`](settings) | Multi-tab macOS settings panel with live theme, typography, and diff tracking | `CGO_ENABLED=0 go run ./examples/settings` |
| [`accessibility`](accessibility) | VoiceOver labels, hints, values, identifiers, and hidden decorative views | `CGO_ENABLED=0 go run ./examples/accessibility` |

## Layout, Styling & Motion

| Example | Description | Command |
| --- | --- | --- |
| [`layout`](layout) | Operations dashboard composed from stacks, cards, progress rows, and panels | `CGO_ENABLED=0 go run ./examples/layout` |
| [`tabs`](tabs) | Tabbed workspace whose theme, type scale, and density controls reshape the UI | `CGO_ENABLED=0 go run ./examples/tabs` |
| [`dark-light`](dark-light) | Live light/dark `ColorScheme` switching with semantic foregrounds and materials | `CGO_ENABLED=0 go run ./examples/dark-light` |
| [`animation`](animation) | Transitions, animation curves, transform presets, layered cards, and banners | `CGO_ENABLED=0 go run ./examples/animation` |
| [`glass`](glass) | Liquid Glass showcase (macOS 26+ `GlassEffect*` with macOS 15 material fallback) | `CGO_ENABLED=0 go run ./examples/glass` |

## Charts & Benchmarks

| Example | Description | Command |
| --- | --- | --- |
| [`charts`](charts) | Swift Charts gallery (line, bar, area, sector, and macOS 26+ `charts3d` views; see [`charts/README.md`](charts/README.md) for CLI flags) | `CGO_ENABLED=0 go run ./examples/charts` |
| [`benchview`](benchview) | Interactive Go benchmark comparison viewer (nested module; requires `go -C`) | `CGO_ENABLED=0 go -C examples/benchview run .` |

## Framework Overlays

| Example | Description | Command |
| --- | --- | --- |
| [`web-browser`](web-browser) | WebKit browser (`webkit.WebView` on macOS 15+, `WebPage` and modifiers on macOS 26+) | `CGO_ENABLED=0 go run ./examples/web-browser [url]` |
| [`video-player`](video-player) | AVKit video player (`avkit`) | `CGO_ENABLED=0 go run ./examples/video-player [url]` |
| [`quicklook-preview`](quicklook-preview) | Quick Look document previewer (`quicklook`) | `CGO_ENABLED=0 go run ./examples/quicklook-preview [file]` |
| [`arkit-placeholder`](arkit-placeholder) | ARKit overlay availability and placeholder example (`arkit`) | `CGO_ENABLED=0 go run ./examples/arkit-placeholder` |

## Full Applications

| Example | Description | Command |
| --- | --- | --- |
| [`calculator`](calculator) | 4x5 arithmetic calculator backed by a pure-Go state machine | `CGO_ENABLED=0 go run ./examples/calculator` |
| [`color-lab`](color-lab) | Interactive RGB/HSL color mixer, WCAG contrast checker, and swatch palette | `CGO_ENABLED=0 go run ./examples/color-lab` |
| [`dashboard`](dashboard) | Live Go runtime telemetry dashboard with charts and sampler controls | `CGO_ENABLED=0 go run ./examples/dashboard` |
| [`kanban`](kanban) | Multi-column Kanban board with card creation, movement, and filtering | `CGO_ENABLED=0 go run ./examples/kanban` |
| [`markdown-editor`](markdown-editor) | Split-pane Markdown editor with live reactive preview | `CGO_ENABLED=0 go run ./examples/markdown-editor` |
| [`music-player`](music-player) | Audio player UI with queue popover, transport sheet, and visualizer | `CGO_ENABLED=0 go run ./examples/music-player` |
| [`password-generator`](password-generator) | Cryptographic password generator with entropy meter and clipboard copy | `CGO_ENABLED=0 go run ./examples/password-generator` |
| [`pomodoro`](pomodoro) | Pomodoro focus timer with session switching and live progress | `CGO_ENABLED=0 go run ./examples/pomodoro` |
| [`quiz`](quiz) | Interactive multi-question quiz with live scoring and summary view | `CGO_ENABLED=0 go run ./examples/quiz` |
| [`system-monitor`](system-monitor) | Real-time Go memory and goroutine monitor with GC trigger | `CGO_ENABLED=0 go run ./examples/system-monitor` |
| [`timer`](timer) | Stopwatch/timer with start, pause, reset, and `RenderPNG` tests | `CGO_ENABLED=0 go run ./examples/timer` |

## Diagnostics

| Example | Description | Command |
| --- | --- | --- |
| [`scene-smoke`](scene-smoke) | Automated scene, window, settings, and menu-bar smoke harness (`-auto`) | `CGO_ENABLED=0 go run ./examples/scene-smoke` |
