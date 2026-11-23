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
options and text/CSV previews. Its absolute chart uses the generated
grouped marks and series styling with automatic numeric axes. The
delta section shows values in text while grouped delta chart styling
and annotations are being ported.
