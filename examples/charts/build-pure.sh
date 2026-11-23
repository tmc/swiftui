#!/bin/sh
# Build or run the generated arm64 Charts Showcase in a temporary module.
set -eu
case ${1:-} in
    build|run|release-build) ;;
    *) printf 'usage: %s build|run|release-build [go flags and charts args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
if [ "$command" = release-build ]; then
    for arg in "$@"; do
        case $arg in
            -tags|--tags|-tags=*|--tags=*)
                printf '%s\n' 'release-build selects its own build tags' >&2
                exit 2
                ;;
        esac
    done
fi
cd "$(dirname "$0")/../.."
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
cp go.mod "$tmp/charts.mod"
cp go.sum "$tmp/charts.sum"
go mod edit -modfile="$tmp/charts.mod" -go=1.27.0 \
    -require=github.com/tmc/swiftui/pure@v0.0.0 \
    -replace="github.com/tmc/swiftui/pure=$root/pure"
if [ "$command" = release-build ]; then
    swiftgo=github.com/tmc/swiftgo@v0.1.1-0.20261123183338-f04d304341b7
    go mod edit -modfile="$tmp/charts.mod" "-require=$swiftgo"
    if ! go mod download -modfile="$tmp/charts.mod" -json "$swiftgo" > "$tmp/swiftgo.json"; then
        cat "$tmp/swiftgo.json" >&2
        exit 1
    fi
    if ! grep -Fq '"Sum": "h1:4emxdlIflg9yj0fgg7whWSzqGbD5xxyiO1ANi1Mb18U="' "$tmp/swiftgo.json" ||
        ! grep -Fq '"GoModSum": "h1:zSIH8oi2Z0PpCRLcM5JNaT09HX0hbkzCMKCggd7GgpI="' "$tmp/swiftgo.json"; then
        printf 'unexpected SwiftGo module checksum for %s\n' "$swiftgo" >&2
        exit 1
    fi
    go build "$@" -modfile="$tmp/charts.mod" -mod=mod -tags=chartssectorpure,chartsfullstock ./examples/charts
elif [ "$command" = run ]; then
    go run -modfile="$tmp/charts.mod" -mod=mod -tags=chartssectorpure ./examples/charts "$@"
else
    go build -modfile="$tmp/charts.mod" -mod=mod -tags=chartssectorpure "$@" ./examples/charts
fi
