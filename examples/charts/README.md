# Charts Showcase

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/charts
```

The showcase opens on Highlights and renders native Swift Charts across five
tabs (`Highlights`, `Research`, `Ops`, `3D`, and `Gallery`), including composable
`charts.Chart`/`charts.SectorMark` examples, macOS 26+ `charts3d` surface and
mixed-mark plots gated with `ui.Available(ui.FeatureChart3D)`, and a Gallery of
iconic Swift Charts patterns (Apple Weather temperature range, Apple Stocks
intraday trend, Apple Health heart rate range, and iOS Storage donut).

## CLI Flags

Open a specific tab or standalone card:

- `-highlights` — open the showcase tabs starting at `Highlights` (default)
- `-gallery` — open the showcase tabs starting at `Gallery` (Apple Weather, Stocks, Health, and iOS Storage recreations)
- `-3d` — open the showcase tabs starting at `3D` (with interactive Isometric, Top-Down, Side, and Orbit camera pose presets plus Perspective/Orthographic projection)
- `-composable` — open the standalone Composable Sector Marks card
- `-training` — open the standalone Training Loss Rollup card
- `-throughput` — open the standalone Training Throughput And Deploy Gate card
- `-regional` — open the standalone Regional Error Hotspots card

Render a chart directly to a PNG file and exit:

- `-render-gallery <dir>` — render all four Gallery charts (`weather.png`, `stocks.png`, `health.png`, `storage.png`) into `<dir>`
- `-render-sector <path>` — render the Token Share chart
- `-render-training <path>` — render the Training Loss chart
- `-render-throughput <path>` — render the Training Throughput chart
- `-render-regional <path>` — render the Regional Error Hotspots chart
- `-render-composable <path>` — render the Composable Sector Marks chart
- `-render-3d <path>` — render the 3D Loss Surface chart via `ui.RenderPNG`

> **Note on `-render-3d`:** `Chart3D` uses live Metal rendering in an `NSWindow`.
> SwiftUI's offscreen `ImageRenderer` (`ui.RenderPNG`) does not rasterize
> Metal-backed `Chart3D` views and emits a placeholder glyph (`⊘`) at the
> requested dimensions. Use `-3d` to inspect the live 3D surface and mixed-mark
> plots interactively.

Example:

```sh
CGO_ENABLED=0 go run ./examples/charts -render-sector /tmp/token-share.png
CGO_ENABLED=0 go run ./examples/charts -3d
```

## Tests

Run the headless `RenderPNG`, `Host.FittingSize`, and CLI unit tests:

```sh
GOWORK=off CGO_ENABLED=0 go test -v -count=1 -p 1 ./examples/charts
```
