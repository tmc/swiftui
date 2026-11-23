#!/bin/sh
# Build or run supported Charts Showcase cards with generated arm64 bindings in a temporary module.
set -eu
case ${1:-} in
    build|run) ;;
    *) printf 'usage: %s build|run [go flags and charts args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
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
if [ "$command" = run ]; then
    go run -modfile="$tmp/charts.mod" -mod=mod -tags=chartssectorpure ./examples/charts "$@"
else
    go build -modfile="$tmp/charts.mod" -mod=mod -tags=chartssectorpure "$@" ./examples/charts
fi
