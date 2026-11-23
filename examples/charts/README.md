# Charts Showcase

From the repository root, run the existing Showcase with
`GOWORK=off go run ./examples/charts`. On Apple silicon,
`./examples/charts/build-pure.sh run -highlights` opens the generated Go
subset with the ordinary SwiftGo pin.

The complete stock build runs all 13 plots on Apple silicon. It opens
Highlights when launched without flags, and includes the three Benchstat
plots in Research. The existing `-render-sector` flag retains its original
standalone palette.

## Build with the local SwiftGo revision

The complete build requires Go 1.27 and SwiftGo commit
`f04d304341b7b60dad63d10a6e453b366bea98a5`. While that revision is local,
use a sibling SwiftGo checkout containing the commit. From the SwiftUI
repository root, the following puts that immutable revision in a temporary
file proxy. Other dependencies come from the existing Go module cache.

```sh
swiftgo=$(cd ../swiftgo && pwd)
toolchain=$(GOWORK=off GOTOOLCHAIN=go1.27.0 go env GOROOT)
cached=$(GOWORK=off GOTOOLCHAIN=go1.27.0 go env GOMODCACHE)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
(
    cd "$scratch"
    env GOWORK=off GOTOOLCHAIN=local GOPROXY=direct \
        GONOSUMDB=github.com/tmc/swiftgo GOMODCACHE="$scratch/source" \
        GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0="url.file://$swiftgo.insteadOf" \
        GIT_CONFIG_VALUE_0=https://github.com/tmc/swiftgo \
        "$toolchain/bin/go" mod download \
        github.com/tmc/swiftgo@f04d304341b7b60dad63d10a6e453b366bea98a5
)
env PATH="$toolchain/bin:$PATH" GOSUMDB=off GONOPROXY=none \
    GOMODCACHE="$scratch/build" \
    GOPROXY="file://$scratch/source/cache/download,file://$cached/cache/download" \
    ./examples/charts/build-pure.sh release-build -o "$scratch/showcase"
"$scratch/showcase"
```

The script checks both the module archive and `go.mod` checksums for
`v0.1.1-0.20261123183338-f04d304341b7`. The module archive checksum is
`h1:4emxdlIflg9yj0fgg7whWSzqGbD5xxyiO1ANi1Mb18U=`.
