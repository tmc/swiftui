# Charts Showcase

Run from this directory with Go 1.27.

```sh
GOWORK=off CGO_ENABLED=0 go run .
```

On Apple silicon the Showcase opens Highlights and uses generated bindings
for all 13 charts. Intel and Apple silicon builds with `-tags legacy` use
the original Showcase backend. The root SwiftUI module still supports Go 1.25.

The stock build uses the published SwiftGo revision in this module's
`go.mod`. The two relative module paths point to the root and pure modules
in the same checkout.

The existing arm64 helper also builds the complete Showcase.

```sh
./build-pure.sh build -o /path/to/charts
./build-pure.sh run -render-sector /path/to/token-share.png
```

The standalone `-render-sector` flag retains its original color palette.
