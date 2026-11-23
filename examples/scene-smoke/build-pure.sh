#!/bin/sh
# Build or run Scene Smoke with generated arm64 bindings in a temporary module.
set -eu
case ${1:-} in
    build|run) ;;
    *) printf 'usage: %s build|run [go flags and scene-smoke args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
cd "$(dirname "$0")/../.."
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
cp go.mod "$tmp/scene-smoke.mod"
cp go.sum "$tmp/scene-smoke.sum"
go mod edit -modfile="$tmp/scene-smoke.mod" -go=1.27.0 \
    -require=github.com/tmc/swiftui/pure@v0.0.0 \
    -replace="github.com/tmc/swiftui/pure=$root/pure"
if [ "$command" = run ]; then
    go run -modfile="$tmp/scene-smoke.mod" -mod=mod -tags=scenesmokepure ./examples/scene-smoke "$@"
else
    go build -modfile="$tmp/scene-smoke.mod" -mod=mod -tags=scenesmokepure "$@" ./examples/scene-smoke
fi
