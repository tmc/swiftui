#!/bin/sh
# Build or run Hello World with generated arm64 bindings in a temporary module.
set -eu
case ${1:-} in
    build|run|test) ;;
    *) printf 'usage: %s build|run|test [go flags and hello-world args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
cd "$(dirname "$0")/../.."
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
cp go.mod "$tmp/hello-world.mod"
cp go.sum "$tmp/hello-world.sum"
go mod edit -modfile="$tmp/hello-world.mod" -go=1.27.0 \
    -require=github.com/tmc/swiftui/pure@v0.0.0 \
    -replace="github.com/tmc/swiftui/pure=$root/pure"
if [ "$command" = test ]; then
    go test -modfile="$tmp/hello-world.mod" -mod=mod -tags=hellopure ./examples/hello-world "$@"
elif [ "$command" = run ]; then
    go run -modfile="$tmp/hello-world.mod" -mod=mod -tags=hellopure ./examples/hello-world "$@"
else
    go build -modfile="$tmp/hello-world.mod" -mod=mod -tags=hellopure "$@" ./examples/hello-world
fi
