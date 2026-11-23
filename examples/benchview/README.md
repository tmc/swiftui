# Benchview

Run from this directory on macOS with Go 1.27.

```sh
GOWORK=off go build -o /tmp/benchview .
go test -bench=. -count=10 | /tmp/benchview baseline.txt
```

On Apple silicon, Benchview uses generated SwiftUI and Swift Charts
bindings, including the inset point outline. On Intel it uses the original
Swift bridge. To compare the legacy backend on Apple silicon, use
`GOWORK=off go build -tags benchviewlegacy -o /tmp/benchview-legacy .`.

Both builds use the same command-line inputs, live stream, reload and
benchstat analysis. Options apply edits to the report and switch between
the dashboard and text or CSV previews. The absolute chart shows grouped
ranges and points. The delta chart shows grouped changes from zero with
signed range labels and a dashed zero reference line.

The nested module uses the published SwiftGo pin and relative paths to the
root and pure modules in this checkout. The existing build helper remains
available, including its `release-build` alias.

```sh
./build-pure.sh build -o /tmp/benchview
./build-pure.sh test
```
