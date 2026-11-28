# Benchview

Build and run on macOS (`darwin/arm64`) with Go 1.27+:

```sh
CGO_ENABLED=0 go -C examples/benchview build -o /tmp/benchview .
go test -bench=. -count=10 | /tmp/benchview baseline.txt
```

Benchview renders benchmark comparisons with pure-Go SwiftUI and Swift Charts
bindings, including inset point outlines, live streaming, reload, and benchstat
analysis. Options apply edits to the report and switch between the dashboard
and text or CSV previews. The absolute chart shows grouped ranges and points;
the delta chart shows grouped changes from zero with signed range labels and a
dashed zero reference line.

Run tests with:

```sh
CGO_ENABLED=0 go -C examples/benchview test -count=1 .
```
