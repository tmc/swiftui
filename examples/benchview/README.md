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

## Complete stock build

The complete stock build adds the legacy inset point outline to the
generated arm64 renderer. It uses the same pinned local SwiftGo module
and file proxy as the Charts Showcase. Follow the setup in
[Charts Showcase](../charts/README.md#build-with-the-local-swiftgo-revision)
and substitute this build command, with the same environment.

```sh
./examples/benchview/build-pure.sh release-build -o "$scratch/benchview"
"$scratch/benchview" baseline.txt current.txt
```

The ordinary tagged build uses the published SwiftGo pin. It includes
labels-only categorical Y axes, rounded delta ranges, fixed whisker
colors, and per-mark accessibility labels and values. The exact inset
point outline is available only in the complete stock build, which
checks the local SwiftGo module archive and go.mod checksums.
