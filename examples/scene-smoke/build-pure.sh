#!/bin/sh
# Build or run Scene Smoke with generated SwiftUI bindings on Apple silicon.
set -eu
case ${1:-} in
    build|run) command=$1 ;;
    *) printf 'usage: %s build|run [go flags and scene-smoke args]\n' "$0" >&2; exit 2 ;;
esac
shift
cd "$(dirname "$0")"
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
case $command in
    build) go build -mod=readonly "$@" . ;;
    run) go run -mod=readonly . "$@" ;;
esac
