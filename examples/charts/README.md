# Charts Showcase

Run from the repository root on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go run ./examples/charts
```

The showcase opens on Highlights and renders all 13 charts using pure-Go
SwiftUI and Swift Charts bindings.

To render the Token Share chart directly to a PNG file and exit:

```sh
CGO_ENABLED=0 go run ./examples/charts -render-sector /path/to/token-share.png
```
