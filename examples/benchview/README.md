# Benchview

Build the default macOS backend from the repository root.

```sh
go build -o /tmp/benchview ./examples/benchview
```

On arm64 macOS, the experimental backend uses generated SwiftUI and
Swift Charts bindings. Build it with Go 1.27 and CGO disabled using the
script below. The script leaves the root Go 1.25 module files untouched.

```sh
examples/benchview/build-pure.sh build -o /tmp/benchview-pure
go test -bench=. -count=10 | /tmp/benchview-pure baseline.txt
examples/benchview/build-pure.sh test
```

Both builds use the same command-line input, live stream, reload and
benchstat analysis. The generated backend includes the report table,
options and text/CSV previews. The absolute chart shows grouped ranges
and points, with formatted point labels in the single-input case.
The delta chart shows grouped changes from zero with signed range labels.
Both use the report's explicit scale domains, and the delta chart has
a dashed zero reference line. The X axes use the legacy compact and percent formatters, with
monospaced labels and native grid lines. Some legacy styling remains pending.
