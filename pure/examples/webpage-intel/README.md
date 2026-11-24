# Stock WebPage navigation on Darwin amd64

This example uses generated Go bindings to create a stock WebKit WebPage, load
a loopback document, reload after a parser marker, and confirm an invalid
URL leaves the page alone. It uses Foundation's URL and URLRequest
constructors with the same URLRequest defaults and reload behavior as
the Swift bridge. It discards each owned navigation sequence. It opens
no window and loads only system frameworks.

The example is a nested Go 1.25 module. The main SwiftUI modules continue
to use their own runtime pins and browser routing. The example needs
macOS 26 or later and the local SwiftGo revision
`e6167840485b2411265a3dac13abf507dd80de88`. Set `SWIFTGO_DIR` to a clean
checkout of that revision. Use a temporary module file for the local
replacement.

```sh
export GOWORK=off GOOS=darwin GOARCH=amd64 CGO_ENABLED=0
temp=$(mktemp -d)
cp go.mod "$temp/webpage.mod"
go mod edit -modfile "$temp/webpage.mod" \
    -replace "github.com/tmc/swiftgo=$SWIFTGO_DIR"
go build -mod=mod -modfile "$temp/webpage.mod" -o "$temp/webpage-intel" .
go vet -mod=mod -modfile "$temp/webpage.mod" ./...
go test -mod=mod -modfile "$temp/webpage.mod" -c -o "$temp/webpage-intel.test" .
arch -x86_64 "$temp/webpage-intel"
arch -x86_64 "$temp/webpage-intel.test" -test.v
rm -rf -- "$temp"
```

Run `SWIFTGEN_DIR=/path/to/swiftgen SWIFTGO_DIR=/path/to/swiftgo ./generate.sh`
with the macOS 26.5 SDK to regenerate the catalogs. A Swift compiler
is required during regeneration. Building and running the example
requires only Go and the stock frameworks.
